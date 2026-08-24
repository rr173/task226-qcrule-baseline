package service_test

import (
	"testing"
	"time"

	"task226-qcrule/internal/model"
)

func TestTask226Bug02ExactResultIdentity(t *testing.T) {
	svc, cleanup := newSvc(t)
	defer cleanup()
	project, err := svc.RegisterProject("BUG02", "精确结果键", "U/L")
	if err != nil {
		t.Fatal(err)
	}
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-02", "CTRL-02", 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	for i, value := range []float64{10, 11} {
		_, created, err := svc.IngestResult(&model.QCResult{
			ProjectID: project.ID, BatchID: batch.ID, SerialNo: batch.SerialNo,
			Value: value, Unit: project.Unit, MeasuredAt: base.Add(time.Duration(i) * 500 * time.Millisecond),
			Instrument: "INST-02", State: model.ResultNew,
		})
		if err != nil || !created {
			t.Fatalf("measurement %d was not accepted: created=%v err=%v", i, created, err)
		}
	}
	results, err := svc.ListResults(project.ID)
	if err != nil || len(results) != 2 {
		t.Fatalf("nearby measurements were collapsed into one identity: count=%d err=%v", len(results), err)
	}
}
