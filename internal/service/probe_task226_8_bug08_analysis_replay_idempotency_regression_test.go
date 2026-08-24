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

func TestTask226Bug08AnalysisReplayIdempotency(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	project, err := svc.RegisterProject("BUG08", "重放分析", "U/L")
	if err != nil { t.Fatal(err) }
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-08", "CTRL-08", 10, 1)
	if err != nil { t.Fatal(err) }
	rule, err := svc.DraftRule(project.ID, "规则", 3, 0.1, time.Now().Add(-time.Hour))
	if err != nil { t.Fatal(err) }
	if err := svc.PublishRule(rule.ID, time.Now().Add(-time.Hour)); err != nil { t.Fatal(err) }
	base := time.Now().Add(-20 * time.Minute)
	for i, value := range []float64{10.1, 10.2, 10.3} {
		_, _, err := svc.IngestResult(&model.QCResult{ProjectID: project.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: value, Unit: project.Unit, MeasuredAt: base.Add(time.Duration(i) * time.Minute), Instrument: "INST-08"})
		if err != nil { t.Fatal(err) }
	}
	win := stats.Window{Start: base.Add(-time.Minute), End: base.Add(time.Hour)}
	if _, _, err := svc.AnalyzeDrift(project.ID, batch.ID, win); err != nil { t.Fatal(err) }
	if _, _, err := svc.AnalyzeDrift(project.ID, batch.ID, win); err != nil { t.Fatal(err) }
	drifts, err := svc.ListDrift(project.ID)
	if err != nil { t.Fatal(err) }
	if len(drifts) != 1 { t.Fatalf("replaying one analysis created %d metrics", len(drifts)) }
}
