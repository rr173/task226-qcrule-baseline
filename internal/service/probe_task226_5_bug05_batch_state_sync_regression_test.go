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

func TestTask226Bug05BatchStateSync(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	project, err := svc.RegisterProject("BUG05", "批次状态", "U/L")
	if err != nil { t.Fatal(err) }
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-05", "CTRL-05", 10, 1)
	if err != nil { t.Fatal(err) }
	rule, err := svc.DraftRule(project.ID, "规则", 3, 0.1, time.Now().Add(-time.Hour))
	if err != nil { t.Fatal(err) }
	if err := svc.PublishRule(rule.ID, time.Now().Add(-time.Hour)); err != nil { t.Fatal(err) }
	base := time.Now().Add(-30 * time.Minute)
	for i, value := range []float64{15, 15.5, 16} {
		_, _, err := svc.IngestResult(&model.QCResult{ProjectID: project.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: value, Unit: project.Unit, MeasuredAt: base.Add(time.Duration(i) * time.Minute), Instrument: "INST-05"})
		if err != nil { t.Fatal(err) }
	}
	if _, _, err := svc.AnalyzeDrift(project.ID, batch.ID, stats.Window{Start: base.Add(-time.Minute), End: base.Add(time.Hour)}); err != nil { t.Fatal(err) }
	got, err := svc.GetBatch(batch.ID)
	if err != nil { t.Fatal(err) }
	if got.State != model.BatchOutOfCtrl {
		t.Fatalf("analysis did not persist batch out-of-control state: %s", got.State)
	}
}
