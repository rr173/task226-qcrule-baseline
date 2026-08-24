package service_test

import (
	"errors"
	"path/filepath"
	"testing"

	"task226-qcrule/internal/controlbatch"
	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

func TestTask226Bug10BatchTerminalState(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	projects := store.NewProjectStore(db)
	project := &model.TestProject{Code: "BUG10", Name: "批次终态", Unit: "U/L"}
	if err := projects.Create(project); err != nil { t.Fatal(err) }
	batches := controlbatch.New(store.NewControlBatchStore(db))
	batch, _, err := batches.Register(project.ID, "LOT-10", "CTRL-10", 10, 1)
	if err != nil { t.Fatal(err) }
	if err := batches.MarkValid(batch.ID); err != nil { t.Fatal(err) }
	if err := batches.Replace(batch.ID); err != nil { t.Fatal(err) }
	if err := batches.MarkValid(batch.ID); !errors.Is(err, model.ErrInvalidState) { t.Fatalf("reopened replaced batch: %v", err) }
	got, err := batches.Get(batch.ID)
	if err != nil { t.Fatal(err) }
	if got.State != model.BatchReplaced { t.Fatalf("terminal batch state changed to %s", got.State) }
}
