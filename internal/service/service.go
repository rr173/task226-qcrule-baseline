// Package service 编排层：串接各业务包，提供端到端用例（登记→写入→漂移分析→复核→冻结）。
package service

import (
	"encoding/json"
	"sync"
	"time"

	"task226-qcrule/internal/audit"
	"task226-qcrule/internal/controlbatch"
	"task226-qcrule/internal/model"
	"task226-qcrule/internal/project"
	"task226-qcrule/internal/result"
	"task226-qcrule/internal/review"
	"task226-qcrule/internal/rule"
	"task226-qcrule/internal/stats"
	"task226-qcrule/internal/store"
	"task226-qcrule/internal/validation"
)

// Service 顶层编排服务。
type Service struct {
	projects   *project.Service
	batches    *controlbatch.Service
	results    *result.Service
	rules      *rule.Service
	analyzer   *stats.Analyzer
	analysisMu sync.Mutex
	reviews    *review.Service
	audits     *audit.Service
	db         *store.DB
}

// New 用 store.DB 构造全部子服务。
func New(db *store.DB) *Service {
	return &Service{
		projects: project.New(store.NewProjectStore(db)),
		batches:  controlbatch.New(store.NewControlBatchStore(db)),
		results:  result.New(store.NewResultStore(db)),
		rules:    rule.New(store.NewRuleStore(db)),
		analyzer: stats.New(store.NewResultStore(db)),
		reviews:  review.New(store.NewDriftStore(db)),
		audits:   audit.New(store.NewDriftStore(db)),
		db:       db,
	}
}

// ---- 项目 ----

// RegisterProject 登记项目。
func (s *Service) RegisterProject(code, name, unit string) (*model.TestProject, error) {
	return s.projects.Register(code, name, unit)
}

// GetProject 获取项目。
func (s *Service) GetProject(id int64) (*model.TestProject, error) { return s.projects.Get(id) }

// GetProjectByCode 按项目编码查询项目。
func (s *Service) GetProjectByCode(code string) (*model.TestProject, error) {
	return store.NewProjectStore(s.db).GetByCode(code)
}

// ListProjects 列出项目。
func (s *Service) ListProjects() ([]*model.TestProject, error) { return s.projects.List() }

// SealProject 封存项目。
func (s *Service) SealProject(id int64) error { return s.projects.Seal(id) }

// PauseProject 将未封存项目置为暂停状态。
func (s *Service) PauseProject(id int64) error { return s.projects.Pause(id) }

// ---- 控制批 ----

// RegisterBatch 幂等登记控制批。
func (s *Service) RegisterBatch(projectID int64, lotNo, serialNo string, targetMean, targetSD float64) (*model.ControlBatch, bool, error) {
	if err := s.projects.EnsureNotSealed(projectID); err != nil {
		return nil, false, err
	}
	return s.batches.Register(projectID, lotNo, serialNo, targetMean, targetSD)
}

// GetBatch 获取控制批。
func (s *Service) GetBatch(id int64) (*model.ControlBatch, error) { return s.batches.Get(id) }

// GetBatchBySerial 按项目和控制序号查询批次。
func (s *Service) GetBatchBySerial(projectID int64, serialNo string) (*model.ControlBatch, error) {
	return store.NewControlBatchStore(s.db).GetBySerial(projectID, serialNo)
}

// ListBatches 列出项目控制批。
func (s *Service) ListBatches(projectID int64) ([]*model.ControlBatch, error) {
	return s.batches.ListByProject(projectID)
}

// ---- 结果 ----

// IngestResult 写入质控结果（含单位校验、幂等去重、封存约束）。
func (s *Service) IngestResult(r *model.QCResult) (*model.QCResult, bool, error) {
	if err := s.projects.EnsureNotSealed(r.ProjectID); err != nil {
		return nil, false, err
	}
	p, err := s.projects.Get(r.ProjectID)
	if err != nil {
		return nil, false, err
	}
	b, err := s.batches.Get(r.BatchID)
	if err != nil {
		return nil, false, err
	}
	if b.ProjectID != r.ProjectID || b.SerialNo != r.SerialNo {
		return nil, false, model.ErrSerialNumberConfict
	}
	// 录入校验：单位一致、序号格式、测量值合理、仪器已知。
	if err := validation.CheckUnit(p.Unit, r.Unit); err != nil {
		return nil, false, err
	}
	if err := validation.CheckSerial(r.SerialNo); err != nil {
		return nil, false, err
	}
	if err := validation.CheckValue(r.Value); err != nil {
		return nil, false, err
	}
	if err := validation.CheckInstrument(r.Instrument); err != nil {
		return nil, false, err
	}
	return s.results.Ingest(r, p.Unit)
}

// AddInstrumentEvent 登记仪器事件。
func (s *Service) AddInstrumentEvent(projectID int64, instrument, kind string, occurredAt time.Time, note string) (*model.InstrumentEvent, error) {
	if err := s.projects.EnsureNotSealed(projectID); err != nil {
		return nil, err
	}
	return s.results.AddInstrumentEvent(projectID, instrument, kind, occurredAt, note)
}

// ---- 规则 ----

// DraftRule 创建规则草稿。
func (s *Service) DraftRule(projectID int64, name string, nSigma, minSigma float64, eff time.Time) (*model.RuleVersion, error) {
	return s.rules.Draft(projectID, name, nSigma, minSigma, eff)
}

// PublishRule 发布规则（切换生效）。
func (s *Service) PublishRule(id int64, eff time.Time) error { return s.rules.Publish(id, eff) }

// ActiveRule 查询某时刻生效规则。
func (s *Service) ActiveRule(projectID int64, t time.Time) (*model.RuleVersion, error) {
	return s.rules.ActiveAt(projectID, t)
}

// ListRules 列出项目规则。
func (s *Service) ListRules(projectID int64) ([]*model.RuleVersion, error) {
	return s.rules.List(projectID)
}

// GetRule 按 ID 查询规则版本。
func (s *Service) GetRule(id int64) (*model.RuleVersion, error) {
	return store.NewRuleStore(s.db).Get(id)
}

// ListInstrumentEvents 列出项目仪器事件。
func (s *Service) ListInstrumentEvents(projectID int64) ([]*model.InstrumentEvent, error) {
	return s.results.ListInstrumentEvents(projectID)
}

// ListResults 列出项目全部质控结果。
func (s *Service) ListResults(projectID int64) ([]*model.QCResult, error) {
	return store.NewResultStore(s.db).ListByProject(projectID)
}

// ---- 漂移分析 ----

// AnalyzeDrift 对指定项目/控制批在时间窗内执行漂移分析，保存指标并返回结论状态。
// 串行判定：同一项目内一次只跑一个分析（调用方加锁），避免并发改写同一批结论。
func (s *Service) AnalyzeDrift(projectID, batchID int64, win stats.Window) (*model.DriftMetric, model.ResultState, error) {
	s.analysisMu.Lock()
	defer s.analysisMu.Unlock()
	b, err := s.batches.Get(batchID)
	if err != nil {
		return nil, "", err
	}
	rule, err := s.rules.ActiveAt(projectID, win.End)
	if err != nil {
		return nil, "", err // 无生效规则
	}
	events, err := s.results.ListInstrumentEvents(projectID)
	if err != nil {
		return nil, "", err
	}
	d, state, err := s.analyzer.Compute(projectID, batchID, b, rule, win, events)
	if err != nil {
		return nil, "", err
	}
	if d == nil {
		return nil, model.ResultNew, nil
	}
	if err := store.NewDriftStore(s.db).SaveDrift(d); err != nil {
		return nil, "", err
	}
	// 将窗口内结果标记为已判定，并写入 Z 分数。
	rs, err := s.results.ListWindow(projectID, win.Start, win.End)
	if err != nil {
		return nil, "", err
	}
	for _, r := range rs {
		if r.BatchID != batchID {
			continue
		}
		z := stats.ZScore(r.Value, b.TargetMean, b.TargetSD)
		_ = s.results.SetJudged(r.ID, state, z, rule.ID)
	}
	return d, state, nil
}

// ListDrift 列出项目漂移指标。
func (s *Service) ListDrift(projectID int64) ([]*model.DriftMetric, error) {
	return store.NewDriftStore(s.db).ListDriftByProject(projectID)
}

// GetDrift 按 ID 查询漂移指标。
func (s *Service) GetDrift(id int64) (*model.DriftMetric, error) {
	return store.NewDriftStore(s.db).GetDrift(id)
}

// ---- 复核 ----

// ConfirmReview 确认复核。
func (s *Service) ConfirmReview(projectID, driftID int64, reason model.DriftReason, operator, conclusion, note string) (*model.ReviewDecision, error) {
	return s.reviews.Confirm(projectID, driftID, reason, operator, conclusion, note)
}

// ListReviews 列出复核。
func (s *Service) ListReviews(projectID int64) ([]*model.ReviewDecision, error) {
	return s.reviews.List(projectID)
}

// ---- 审计快照 ----

// FreezeSnapshot 冻结审计快照。
func (s *Service) FreezeSnapshot(projectID, batchID, ruleVersionID int64, title string, payload interface{}) (*model.AuditSnapshot, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, model.WrapErr("Service.FreezeSnapshot marshal", err)
	}
	return s.audits.Freeze(projectID, batchID, ruleVersionID, title, string(data))
}

// ListSnapshots 列出快照。
func (s *Service) ListSnapshots(projectID int64) ([]*model.AuditSnapshot, error) {
	return s.audits.List(projectID)
}
