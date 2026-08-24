// Package result 业务包：质控结果写入与去重、仪器事件登记。
package result

import (
	"fmt"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

// Service 质控结果业务服务。
type Service struct {
	results *store.ResultStore
}

// New 构造。
func New(results *store.ResultStore) *Service { return &Service{results: results} }

// Ingest 写入一条质控结果。去重键为 (project_id, serial_no, measured_at) —— 同一控制序号同一时刻重复上报只接纳一次。
// unit 必须与项目单位一致，否则返回 ErrInvalidUnit。
func (s *Service) Ingest(r *model.QCResult, expectUnit string) (*model.QCResult, bool, error) {
	if r.Unit != expectUnit {
		return nil, false, model.ErrInvalidUnit
	}
	if r.Instrument == "" {
		return nil, false, model.ErrUnknownInstrument
	}
	// 幂等：检查同一 serial_no + measured_at 是否已存在。
	start := r.MeasuredAt.Add(-time.Millisecond)
	end := r.MeasuredAt.Add(time.Millisecond)
	existing, err := s.results.ListByProjectWindow(r.ProjectID, start, end)
	if err != nil {
		return nil, false, err
	}
	for _, e := range existing {
		if e.SerialNo == r.SerialNo {
			return e, false, nil // 幂等重复
		}
	}
	if err := s.results.Create(r); err != nil {
		return nil, false, err
	}
	return r, true, nil
}

// ListWindow 列出时间窗结果。
func (s *Service) ListWindow(projectID int64, start, end time.Time) ([]*model.QCResult, error) {
	return s.results.ListByProjectWindow(projectID, start, end)
}

// AddInstrumentEvent 登记仪器事件（校准/维护/试剂更换）。
func (s *Service) AddInstrumentEvent(projectID int64, instrument, kind string, occurredAt time.Time, note string) (*model.InstrumentEvent, error) {
	if instrument == "" || kind == "" {
		return nil, model.ErrBadRequest
	}
	e := &model.InstrumentEvent{ProjectID: projectID, Instrument: instrument, Kind: kind, OccurredAt: occurredAt, Note: note}
	if err := s.results.AddInstrumentEvent(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListInstrumentEvents 列出仪器事件。
func (s *Service) ListInstrumentEvents(projectID int64) ([]*model.InstrumentEvent, error) {
	return s.results.ListInstrumentEvents(projectID)
}

// SetJudged 标记判定结果。
func (s *Service) SetJudged(id int64, st model.ResultState, z float64, ruleVersionID int64) error {
	return s.results.SetJudged(id, st, z, ruleVersionID)
}

// ErrDupResult 重复结果错误（仅在需要显式区分时返回）。
func ErrDupResult(serial string) error {
	return fmt.Errorf("duplicate result for serial %s: %w", serial, model.ErrConflict)
}
