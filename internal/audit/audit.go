// Package audit 业务包：审计快照冻结（将一段质控结论冻结为不可变快照）。
package audit

import (
	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

// Service 审计快照业务服务。
type Service struct {
	drift *store.DriftStore
}

// New 构造。
func New(drift *store.DriftStore) *Service { return &Service{drift: drift} }

// Freeze 冻结审计快照。payload 为冻结时的 JSON 结论，此后不可被后到结果静默改写。
func (s *Service) Freeze(projectID, batchID, ruleVersionID int64, title, payload string) (*model.AuditSnapshot, error) {
	if title == "" || payload == "" {
		return nil, model.ErrBadRequest
	}
	a := &model.AuditSnapshot{
		ProjectID:    projectID,
		BatchID:      batchID,
		RuleVersionID: ruleVersionID,
		Title:        title,
		Payload:      payload,
	}
	if err := s.drift.SaveSnapshot(a); err != nil {
		return nil, err
	}
	return a, nil
}

// List 列出快照。
func (s *Service) List(projectID int64) ([]*model.AuditSnapshot, error) {
	return s.drift.ListSnapshots(projectID)
}
