package service_test

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/service"
	"task226-qcrule/internal/stats"
	"task226-qcrule/internal/store"
)

func TestTask226Bug02AnalysisWriteAtomicity(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)

	project, err := svc.RegisterProject("BUG02A", "分析原子性", "U/L")
	if err != nil {
		t.Fatal(err)
	}
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-02A", "CTRL-02A", 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Microsecond)
	rule, err := svc.DraftRule(project.ID, "rule-02a", 3, 0.1, base)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishRule(rule.ID, base); err != nil {
		t.Fatal(err)
	}
	for i, value := range []float64{14, 14} {
		_, _, err := svc.IngestResult(&model.QCResult{
			ProjectID:  project.ID,
			BatchID:    batch.ID,
			SerialNo:   batch.SerialNo,
			Value:      value,
			Unit:       project.Unit,
			MeasuredAt: base.Add(time.Duration(i+1) * time.Minute),
			Instrument: "INST-02A",
			State:      model.ResultNew,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	results, err := svc.ListResults(project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("expected two results, got %d", len(results))
	}
	_, err = db.Exec(fmt.Sprintf(`CREATE TRIGGER fail_second_result_judging
BEFORE UPDATE OF state ON qc_results
WHEN OLD.id = %d
BEGIN SELECT RAISE(FAIL, 'forced result state write failure'); END;`, results[1].ID))
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = svc.AnalyzeDrift(project.ID, batch.ID, stats.Window{Start: base, End: base.Add(time.Hour)})
	if err == nil {
		t.Fatal("analysis reported success after a result state write failed")
	}
	drifts, err := svc.ListDrift(project.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(drifts) != 0 {
		t.Fatalf("failed analysis left %d persisted drift metrics", len(drifts))
	}
	results, err = svc.ListResults(project.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range results {
		if result.State != model.ResultNew || result.RuleVersionID != 0 || result.ZScore != 0 {
			t.Fatalf("failed analysis partially changed result %d: %+v", result.ID, result)
		}
	}
}
