package service_test

import (
	"errors"
	"path/filepath"
	"testing"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/service"
	"task226-qcrule/internal/store"
)

func TestTask226Bug07SnapshotReference(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	project, err := svc.RegisterProject("BUG07", "快照引用", "U/L")
	if err != nil { t.Fatal(err) }
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-07", "CTRL-07", 10, 1)
	if err != nil { t.Fatal(err) }
	_, err = svc.FreezeSnapshot(project.ID, batch.ID, 999999, "不存在规则", map[string]any{"value": 10})
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("phantom snapshot reference was accepted: %v", err)
	}
}
