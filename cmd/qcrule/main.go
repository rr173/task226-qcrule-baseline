// Command qcrule 医学检验室质控规则漂移服务入口。
//
// 用法：
//   qcrule --addr :8080 --db ./qcrule.db          # 长驻 HTTP 服务
//   qcrule --smoke-test                            # 一次性自检：创建实体、跑漂移、关闭重开验证持久化与重启恢复
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"task226-qcrule/internal/httpapi"
	"task226-qcrule/internal/model"
	"task226-qcrule/internal/service"
	"task226-qcrule/internal/stats"
	"task226-qcrule/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	dbPath := flag.String("db", "qcrule.db", "SQLite 数据库路径")
	smoke := flag.Bool("smoke-test", false, "运行一次性自检后退出（不启动长驻服务）")
	flag.Parse()

	if *smoke {
		if err := runSmokeTest(*dbPath); err != nil {
			log.Fatalf("smoke-test failed: %v", err)
		}
		fmt.Println("smoke-test OK")
		os.Exit(0)
	}

	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	svc := service.New(db)
	srv := httpapi.New(svc)
	s := &http.Server{
		Addr:    *addr,
		Handler: srv.Router(),
	}
	log.Printf("qcrule listening on %s (db=%s)", *addr, *dbPath)
	if err := s.ListenAndServe(); err != nil {
		log.Fatalf("server exit: %v", err)
	}
}

// runSmokeTest 真实执行端到端闭环，并验证数据库关闭重开后的持久化与重启恢复。
func runSmokeTest(dbPath string) error {
	// 使用独立临时库，避免污染运行库。
	tmp := dbPath + ".smoke"
	_ = os.Remove(tmp)
	_ = os.Remove(tmp + "-wal")
	_ = os.Remove(tmp + "-shm")

	db, err := store.Open(tmp)
	if err != nil {
		return fmt.Errorf("open smoke db: %w", err)
	}
	svc := service.New(db)

	// 1) 登记项目。
	proj, err := svc.RegisterProject("GLU", "葡萄糖质控", "mmol/L")
	if err != nil {
		return fmt.Errorf("register project: %w", err)
	}

	// 2) 登记控制批（幂等）。
	batch, created, err := svc.RegisterBatch(proj.ID, "LOT-2026-A", "CTRL-001", 5.0, 0.2)
	if err != nil {
		return fmt.Errorf("register batch: %w", err)
	}
	if !created {
		return fmt.Errorf("expected batch created")
	}
	// 重复登记应幂等返回既有。
	if _, created2, err := svc.RegisterBatch(proj.ID, "LOT-2026-A", "CTRL-001", 5.0, 0.2); err != nil || created2 {
		return fmt.Errorf("idempotent batch failed")
	}

	// 3) 草稿并发布规则。
	rv, err := svc.DraftRule(proj.ID, "westgard-1", 3.0, 0.1, time.Now().Add(-time.Hour))
	if err != nil {
		return fmt.Errorf("draft rule: %w", err)
	}
	if err := svc.PublishRule(rv.ID, time.Now().Add(-time.Hour)); err != nil {
		return fmt.Errorf("publish rule: %w", err)
	}

	// 4) 试剂更换事件（应在窗口前 72h 内以影响原因推断）。
	reagentTime := time.Now().Add(-time.Hour)
	if _, err := svc.AddInstrumentEvent(proj.ID, "INST-1", "reagent_change", reagentTime, "试剂批切换"); err != nil {
		return fmt.Errorf("instrument event: %w", err)
	}

	// 5) 写入质控结果（含一次重复去重）。
	base := time.Now().Add(-30 * time.Minute)
	for i := 0; i < 5; i++ {
		t := base.Add(time.Duration(i) * time.Minute)
		res := &model.QCResult{ProjectID: proj.ID, BatchID: batch.ID, SerialNo: "CTRL-001", Value: 5.6 + float64(i)*0.05, Unit: "mmol/L", MeasuredAt: t, Instrument: "INST-1", State: model.ResultNew}
		if _, _, err := svc.IngestResult(res); err != nil {
			return fmt.Errorf("ingest result: %w", err)
		}
	}
	// 重复写入同序号同时刻应幂等。
	dup := &model.QCResult{ProjectID: proj.ID, BatchID: batch.ID, SerialNo: "CTRL-001", Value: 5.6, Unit: "mmol/L", MeasuredAt: base, Instrument: "INST-1", State: model.ResultNew}
	if _, createdDup, err := svc.IngestResult(dup); err != nil || createdDup {
		return fmt.Errorf("idempotent result failed")
	}

	// 6) 漂移分析。
	win := stats.Window{Start: base.Add(-time.Hour), End: base.Add(time.Hour)}
	d, _, err := svc.AnalyzeDrift(proj.ID, batch.ID, win)
	if err != nil {
		return fmt.Errorf("analyze drift: %w", err)
	}
	if d == nil {
		return fmt.Errorf("expected drift metric")
	}
	if d.Reason != "试剂更换" {
		return fmt.Errorf("expected reason 试剂更换, got %s", d.Reason)
	}

	// 7) 复核确认。
	if _, err := svc.ConfirmReview(proj.ID, d.ID, d.Reason, "qc-eng", "confirmed", "试剂批次切换导致偏高"); err != nil {
		return fmt.Errorf("confirm review: %w", err)
	}

	// 8) 冻结审计快照。
	snap, err := svc.FreezeSnapshot(proj.ID, batch.ID, rv.ID, "试剂切换审计", map[string]interface{}{"drift_id": d.ID, "mean_shift": d.MeanShift})
	if err != nil {
		return fmt.Errorf("freeze snapshot: %w", err)
	}
	if snap.ID == 0 {
		return fmt.Errorf("snapshot not saved")
	}

	// 9) 关闭数据库，重开验证持久化与重启恢复。
	if err := db.Close(); err != nil {
		return fmt.Errorf("close db: %w", err)
	}
	db2, err := store.Open(tmp)
	if err != nil {
		return fmt.Errorf("reopen db: %w", err)
	}
	defer db2.Close()
	svc2 := service.New(db2)

	proj2, err := svc2.GetProject(proj.ID)
	if err != nil || proj2.Code != "GLU" {
		return fmt.Errorf("project not recovered")
	}
	batches, err := svc2.ListBatches(proj.ID)
	if err != nil || len(batches) != 1 {
		return fmt.Errorf("batch not recovered")
	}
	drifts, err := svc2.ListDrift(proj.ID)
	if err != nil || len(drifts) != 1 {
		return fmt.Errorf("drift not recovered")
	}
	snaps, err := svc2.ListSnapshots(proj.ID)
	if err != nil || len(snaps) != 1 {
		return fmt.Errorf("snapshot not recovered")
	}

	// 10) 封存后禁止修改（验证封存约束）。
	if err := svc2.SealProject(proj.ID); err != nil {
		return fmt.Errorf("seal: %w", err)
	}
	if _, _, err := svc2.RegisterBatch(proj.ID, "LOT-X", "CTRL-002", 5.0, 0.2); err == nil {
		return fmt.Errorf("sealed project should reject batch register")
	}

	_ = os.Remove(tmp)
	_ = os.Remove(tmp + "-wal")
	_ = os.Remove(tmp + "-shm")
	return nil
}
