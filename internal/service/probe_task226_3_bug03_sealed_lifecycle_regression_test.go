package service_test

import (
	"testing"
	"time"

	"task226-qcrule/internal/model"
)

func TestTask226Bug03SealedLifecycle(t *testing.T) {
	svc, cleanup := newSvc(t)
	defer cleanup()
	project, err := svc.RegisterProject("BUG03", "封存终态", "U/L")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SealProject(project.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.PauseProject(project.ID); err != model.ErrSealed {
		t.Fatalf("sealed project was allowed to change lifecycle: %v", err)
	}
	if _, err := svc.AddInstrumentEvent(project.ID, "INST-03", "maintenance", time.Now(), "late event"); err != model.ErrSealed {
		t.Fatalf("sealed project accepted a late event: %v", err)
	}
	if _, _, err := svc.RegisterBatch(project.ID, "LOT-03", "CTRL-03", 10, 1); err != model.ErrSealed {
		t.Fatalf("sealed project accepted a new batch: %v", err)
	}
}
