// Package review 业务包：漂移原因复核（工程师确认规则例外、登记结论）。
package review

import (
	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

// Service 复核业务服务。
type Service struct {
	drift *store.DriftStore
}

// New 构造。
func New(drift *store.DriftStore) *Service { return &Service{drift: drift} }

// Confirm 工程师确认某漂移指标的原因（结论 confirmed/rejected）。
func (s *Service) Confirm(projectID, driftID int64, reason model.DriftReason, operator, conclusion, note string) (*model.ReviewDecision, error) {
	if operator == "" {
		return nil, model.ErrBadRequest
	}
	if conclusion != "confirmed" && conclusion != "rejected" {
		return nil, model.ErrBadRequest
	}
	d, err := s.drift.GetDrift(driftID)
	if err != nil {
		return nil, err
	}
	if d.ProjectID != projectID {
		return nil, model.ErrNotFound
	}
	dec := &model.ReviewDecision{
		ProjectID:  projectID,
		DriftID:    driftID,
		Reason:     reason,
		Operator:   operator,
		Conclusion: conclusion,
		Note:       note,
	}
	if err := s.drift.SaveReview(dec); err != nil {
		return nil, err
	}
	return dec, nil
}

// List 列出复核决定。
func (s *Service) List(projectID int64) ([]*model.ReviewDecision, error) {
	return s.drift.ListReviews(projectID)
}
