package store_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

func TestProjectAndBatchLookups(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	projects := store.NewProjectStore(db)
	p := &model.TestProject{Code: "GLU", Name: "葡萄糖", Unit: "mmol/L"}
	if err := projects.Create(p); err != nil {
		t.Fatal(err)
	}
	got, err := projects.GetByCode("GLU")
	if err != nil || got.ID != p.ID {
		t.Fatalf("project lookup failed: %+v %v", got, err)
	}
	batches := store.NewControlBatchStore(db)
	b := &model.ControlBatch{ProjectID: p.ID, LotNo: "LOT-1", SerialNo: "CTRL-1", TargetMean: 5, TargetSD: 0.2}
	if err := batches.Create(b); err != nil {
		t.Fatal(err)
	}
	if got, err := batches.GetBySerial(p.ID, "CTRL-1"); err != nil || got.ID != b.ID {
		t.Fatalf("batch lookup failed: %+v %v", got, err)
	}
	if err := batches.Create(&model.ControlBatch{ProjectID: p.ID, SerialNo: "CTRL-1"}); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("duplicate batch should conflict, got %v", err)
	}
}

func TestResultListingKeepsMeasurementOrder(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	results := store.NewResultStore(db)
	for i, offset := range []time.Duration{2 * time.Minute, time.Minute} {
		if err := results.Create(&model.QCResult{ProjectID: 7, BatchID: 8, SerialNo: "CTRL-1", Value: float64(i), MeasuredAt: time.Unix(1000, 0).Add(offset), Unit: "U/L", Instrument: "INST-1"}); err != nil {
			t.Fatal(err)
		}
	}
	list, err := results.ListByProject(7)
	if err != nil || len(list) != 2 || !list[0].MeasuredAt.Before(list[1].MeasuredAt) {
		t.Fatalf("unexpected result list: %+v %v", list, err)
	}
}
