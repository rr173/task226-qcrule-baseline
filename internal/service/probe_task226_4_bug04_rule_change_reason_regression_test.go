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

func TestTask226Bug04RuleChangeReason(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	project, err := svc.RegisterProject("BUG04", "规则归因", "U/L")
	if err != nil { t.Fatal(err) }
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-04", "CTRL-04", 10, 1)
	if err != nil { t.Fatal(err) }
	base := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
	old, err := svc.DraftRule(project.ID, "旧规则", 3, 0.1, base)
	if err != nil { t.Fatal(err) }
	if err := svc.PublishRule(old.ID, base); err != nil { t.Fatal(err) }
	newRule, err := svc.DraftRule(project.ID, "新规则", 4, 0.1, base.Add(30*time.Minute))
	if err != nil { t.Fatal(err) }
	if err := svc.PublishRule(newRule.ID, base.Add(30*time.Minute)); err != nil { t.Fatal(err) }
	for i, value := range []float64{10.1, 10.2, 10.3} {
		_, _, err := svc.IngestResult(&model.QCResult{ProjectID: project.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: value, Unit: project.Unit, MeasuredAt: base.Add(time.Duration(40+i) * time.Minute), Instrument: "INST-04"})
		if err != nil { t.Fatal(err) }
	}
	metric, _, err := svc.AnalyzeDrift(project.ID, batch.ID, stats.Window{Start: base.Add(20 * time.Minute), End: base.Add(time.Hour)})
	if err != nil { t.Fatal(err) }
	if metric == nil || metric.Reason != model.ReasonRuleVersion {
		t.Fatalf("expected rule-version reason, got metric=%+v", metric)
	}
}
