package stats_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/stats"
	"task226-qcrule/internal/store"
)

func TestComputePersistsExpectedReasonInputs(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rs := store.NewResultStore(db)
	base := time.Now().Add(-time.Hour)
	for i, value := range []float64{5.8, 5.9, 6.0} {
		r := &model.QCResult{ProjectID: 1, BatchID: 2, SerialNo: "CTRL-1", Value: value, Unit: "mmol/L", MeasuredAt: base.Add(time.Duration(i) * time.Minute), Instrument: "INST-1", State: model.ResultNew}
		if err := rs.Create(r); err != nil {
			t.Fatal(err)
		}
	}
	analyzer := stats.New(rs)
	rule := &model.RuleVersion{ID: 3, NSigma: 3, MinSigma: 0.1}
	batch := &model.ControlBatch{ID: 2, TargetMean: 5, TargetSD: 0.2}
	metric, state, err := analyzer.Compute(1, 2, batch, rule, stats.Window{Start: base.Add(-time.Minute), End: base.Add(time.Hour)}, []*model.InstrumentEvent{{Kind: "reagent_change", OccurredAt: base}})
	if err != nil {
		t.Fatal(err)
	}
	if metric == nil || metric.Reason != model.ReasonReagentChange || state != model.ResultReview {
		t.Fatalf("unexpected analysis: metric=%+v state=%s", metric, state)
	}
}

func TestComputeRejectsReverseWindow(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	analyzer := stats.New(store.NewResultStore(db))
	_, _, err = analyzer.Compute(1, 1, &model.ControlBatch{TargetMean: 1, TargetSD: 1}, &model.RuleVersion{NSigma: 3}, stats.Window{Start: time.Unix(2, 0), End: time.Unix(1, 0)}, nil)
	if !errors.Is(err, model.ErrBadRequest) {
		t.Fatalf("expected bad window error, got %v", err)
	}
}
