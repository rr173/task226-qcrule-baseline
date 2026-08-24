// Package rule 业务包：质控规则版本管理（草稿→生效→废止，显式生效时刻）。
package rule

import (
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

// Service 规则版本业务服务。
type Service struct {
	rules *store.RuleStore
}

// New 构造。
func New(rules *store.RuleStore) *Service { return &Service{rules: rules} }

// Draft 创建草稿规则版本。
func (s *Service) Draft(projectID int64, name string, nSigma, minSigma float64, effectiveAt time.Time) (*model.RuleVersion, error) {
	if name == "" || nSigma <= 0 || minSigma <= 0 {
		return nil, model.ErrBadRequest
	}
	r := &model.RuleVersion{
		ProjectID:   projectID,
		Name:        name,
		NSigma:      nSigma,
		MinSigma:    minSigma,
		State:       model.RuleDraft,
		EffectiveAt: effectiveAt,
	}
	if err := s.rules.Create(r); err != nil {
		return nil, err
	}
	return r, nil
}

// Publish 发布规则版本：将本项目其他生效版本废止，本版本置为生效，并显式标记生效时刻。
func (s *Service) Publish(id int64, effectiveAt time.Time) error {
	r, err := s.rules.Get(id)
	if err != nil {
		return err
	}
	all, err := s.rules.ListByProject(r.ProjectID)
	if err != nil {
		return err
	}
	if effectiveAt.IsZero() {
		effectiveAt = time.Now()
	}
	for _, other := range all {
		if other.ID != id && other.State == model.RuleActive && !effectiveAt.After(time.Now()) {
			if err := s.rules.SetState(other.ID, model.RuleObsolete); err != nil {
				return err
			}
		}
	}
	r.EffectiveAt = effectiveAt
	if err := s.rules.UpdateEffectiveAt(id, effectiveAt); err != nil {
		return err
	}
	if err := s.rules.SetState(id, model.RuleActive); err != nil {
		return err
	}
	return nil
}

// Obsolete 废止。
func (s *Service) Obsolete(id int64) error {
	return s.rules.SetState(id, model.RuleObsolete)
}

// ActiveAt 查询某时刻生效版本。
func (s *Service) ActiveAt(projectID int64, t time.Time) (*model.RuleVersion, error) {
	return s.rules.ActiveAt(projectID, t)
}

// List 列出项目规则。
func (s *Service) List(projectID int64) ([]*model.RuleVersion, error) {
	return s.rules.ListByProject(projectID)
}
