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

func TestTask226Bug09ReviewConfirmsResults(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	project, err := svc.RegisterProject("BUG09", "复核闭环", "U/L")
	if err != nil { t.Fatal(err) }
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-09", "CTRL-09", 10, 1)
	if err != nil { t.Fatal(err) }
	rule, err := svc.DraftRule(project.ID, "规则", 3, 0.1, time.Now().Add(-time.Hour))
	if err != nil { t.Fatal(err) }
	if err := svc.PublishRule(rule.ID, time.Now().Add(-time.Hour)); err != nil { t.Fatal(err) }
	base := time.Now().Add(-20 * time.Minute)
	for i, value := range []float64{15, 15.5, 16} {
		_, _, err := svc.IngestResult(&model.QCResult{ProjectID: project.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: value, Unit: project.Unit, MeasuredAt: base.Add(time.Duration(i) * time.Minute), Instrument: "INST-09"})
		if err != nil { t.Fatal(err) }
	}
	drift, _, err := svc.AnalyzeDrift(project.ID, batch.ID, stats.Window{Start: base.Add(-time.Minute), End: base.Add(time.Hour)})
	if err != nil { t.Fatal(err) }
	if _, err := svc.ConfirmReview(project.ID, drift.ID, model.ReasonStable, "qa", "confirmed", "人工确认"); err != nil { t.Fatal(err) }
	results, err := svc.ListResults(project.ID)
	if err != nil { t.Fatal(err) }
	for _, result := range results {
		if result.State != model.ResultConfirmed { t.Fatalf("review did not confirm result %d: %s", result.ID, result.State) }
	}
}
