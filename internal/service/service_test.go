package service_test

import (
	"path/filepath"
	"testing"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/service"
	"task226-qcrule/internal/stats"
	"task226-qcrule/internal/store"
)

func newSvc(t *testing.T) (*service.Service, func()) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "qcrule_test.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return service.New(db), func() { _ = db.Close() }
}

func TestEndToEndDrift(t *testing.T) {
	svc, cleanup := newSvc(t)
	defer cleanup()

	proj, err := svc.RegisterProject("ALT", "谷草转氨酶", "U/L")
	if err != nil {
		t.Fatalf("register project: %v", err)
	}
	batch, created, err := svc.RegisterBatch(proj.ID, "LOT-1", "CTRL-A1", 40.0, 2.0)
	if err != nil || !created {
		t.Fatalf("register batch: %v created=%v", err, created)
	}
	rv, err := svc.DraftRule(proj.ID, "rule-1", 3.0, 0.5, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("draft rule: %v", err)
	}
	if err := svc.PublishRule(rv.ID, time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("publish rule: %v", err)
	}
	if _, err := svc.AddInstrumentEvent(proj.ID, "INST-9", "reagent_change", time.Now().Add(-time.Hour), "试剂切换"); err != nil {
		t.Fatalf("event: %v", err)
	}
	base := time.Now().Add(-30 * time.Minute)
	for i := 0; i < 5; i++ {
		r := &model.QCResult{
			ProjectID: proj.ID, BatchID: batch.ID, SerialNo: "CTRL-A1",
			Value: 46.0 + float64(i)*0.8, Unit: "U/L",
			MeasuredAt: base.Add(time.Duration(i) * time.Minute), Instrument: "INST-9",
			State: model.ResultNew,
		}
		if _, _, err := svc.IngestResult(r); err != nil {
			t.Fatalf("ingest: %v", err)
		}
	}
	d, _, err := svc.AnalyzeDrift(proj.ID, batch.ID, stats.Window{Start: base.Add(-time.Hour), End: base.Add(time.Hour)})
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if d == nil {
		t.Fatal("expected drift metric")
	}
	if d.Reason != model.ReasonReagentChange {
		t.Fatalf("expected reagent change reason, got %s", d.Reason)
	}
	drifts, err := svc.ListDrift(proj.ID)
	if err != nil || len(drifts) != 1 {
		t.Fatalf("expected 1 drift, got %d err=%v", len(drifts), err)
	}
}

func TestSealedRejectsWrite(t *testing.T) {
	svc, cleanup := newSvc(t)
	defer cleanup()
	proj, _ := svc.RegisterProject("BUN", "尿素氮", "mmol/L")
	if err := svc.SealProject(proj.ID); err != nil {
		t.Fatalf("seal: %v", err)
	}
	if _, _, err := svc.RegisterBatch(proj.ID, "LOT-2", "CTRL-B2", 5.0, 0.2); err == nil {
		t.Fatal("sealed project should reject batch register")
	}
	if _, err := svc.AddInstrumentEvent(proj.ID, "INST-2", "maintenance", time.Now(), "sealed"); err != model.ErrSealed {
		t.Fatalf("sealed project should reject event: %v", err)
	}
}

func TestResultIdentityKeepsNearbyMeasurementsDistinct(t *testing.T) {
	svc, cleanup := newSvc(t)
	defer cleanup()
	proj, err := svc.RegisterProject("CAL", "钙", "mmol/L")
	if err != nil {
		t.Fatal(err)
	}
	batch, _, err := svc.RegisterBatch(proj.ID, "LOT-CAL", "CTRL-C1", 2.2, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-time.Minute)
	for i, value := range []float64{2.1, 2.3} {
		_, created, err := svc.IngestResult(&model.QCResult{ProjectID: proj.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: value, Unit: proj.Unit, MeasuredAt: base.Add(time.Duration(i) * 500 * time.Millisecond), Instrument: "INST-C", State: model.ResultNew})
		if err != nil || !created {
			t.Fatalf("nearby result %d rejected: created=%v err=%v", i, created, err)
		}
	}
	results, err := svc.ListResults(proj.ID)
	if err != nil || len(results) != 2 {
		t.Fatalf("nearby results were merged: len=%d err=%v", len(results), err)
	}
}

func TestResultRejectsBatchFromAnotherProject(t *testing.T) {
	svc, cleanup := newSvc(t)
	defer cleanup()
	first, _ := svc.RegisterProject("P1", "项目一", "U/L")
	second, _ := svc.RegisterProject("P2", "项目二", "U/L")
	batch, _, err := svc.RegisterBatch(first.ID, "LOT-P1", "CTRL-P1", 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.IngestResult(&model.QCResult{ProjectID: second.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: 10, Unit: second.Unit, MeasuredAt: time.Now(), Instrument: "INST-P", State: model.ResultNew})
	if err != model.ErrSerialNumberConfict {
		t.Fatalf("cross-project batch should be rejected, got %v", err)
	}
}

func TestFutureRuleDoesNotHideCurrentRule(t *testing.T) {
	svc, cleanup := newSvc(t)
	defer cleanup()
	proj, err := svc.RegisterProject("RULE", "规则测试", "U/L")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	old, err := svc.DraftRule(proj.ID, "old", 3, 0.1, now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishRule(old.ID, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	future, err := svc.DraftRule(proj.ID, "future", 4, 0.1, now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishRule(future.ID, now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	active, err := svc.ActiveRule(proj.ID, now)
	if err != nil || active.ID != old.ID {
		t.Fatalf("future rule hid current rule: active=%+v err=%v", active, err)
	}
}
