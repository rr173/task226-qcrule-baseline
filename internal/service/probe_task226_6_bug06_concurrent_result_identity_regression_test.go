package service_test

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/service"
	"task226-qcrule/internal/store"
)

func TestTask226Bug06ConcurrentResultIdentity(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "qcrule.db"))
	if err != nil { t.Fatal(err) }
	defer db.Close()
	svc := service.New(db)
	project, err := svc.RegisterProject("BUG06", "并发幂等", "U/L")
	if err != nil { t.Fatal(err) }
	batch, _, err := svc.RegisterBatch(project.ID, "LOT-06", "CTRL-06", 10, 1)
	if err != nil { t.Fatal(err) }
	measuredAt := time.Now().UTC().Add(-time.Minute).Truncate(time.Microsecond)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _, _ = svc.IngestResult(&model.QCResult{ProjectID: project.ID, BatchID: batch.ID, SerialNo: batch.SerialNo, Value: 10, Unit: project.Unit, MeasuredAt: measuredAt, Instrument: "INST-06"})
		}()
	}
	close(start)
	wg.Wait()
	results, err := svc.ListResults(project.ID)
	if err != nil { t.Fatal(err) }
	if len(results) != 1 {
		t.Fatalf("concurrent exact-key ingestion created %d rows", len(results))
	}
}
