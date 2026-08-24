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

func TestTask226Bug01FutureRuleVisibility(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "future-rule.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	project, err := svc.RegisterProject("BUG01", "规则时间窗", "U/L")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	old, err := svc.DraftRule(project.ID, "old", 3, 0.1, now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishRule(old.ID, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	future, err := svc.DraftRule(project.ID, "future", 4, 0.1, now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishRule(future.ID, now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	before, err := svc.ActiveRule(project.ID, now)
	if err != nil || before.ID != old.ID {
		t.Fatalf("current rule was hidden before scheduled activation: rule=%+v err=%v", before, err)
	}
	after, err := svc.ActiveRule(project.ID, now.Add(3*time.Hour))
	if err != nil || after.ID != future.ID {
		t.Fatalf("scheduled rule was not selected after activation: rule=%+v err=%v", after, err)
	}
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-01", "CTRL-01", 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.IngestResult(&model.QCResult{ProjectID: project.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: 10, Unit: project.Unit, MeasuredAt: now, Instrument: "INST-01", State: model.ResultNew}); err != nil {
		t.Fatal(err)
	}
	drift, _, err := svc.AnalyzeDrift(project.ID, batch.ID, stats.Window{Start: now.Add(-time.Minute), End: now.Add(time.Minute)})
	if err != nil || drift.RuleVersionID != old.ID {
		t.Fatalf("analysis before activation used the wrong rule: drift=%+v err=%v", drift, err)
	}
}
