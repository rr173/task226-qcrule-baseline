// Package project 业务包：检验项目管理（规则归属、封存约束）。
package project

import (
	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

// Service 检验项目业务服务。
type Service struct {
	projects *store.ProjectStore
}

// New 构造。
func New(projects *store.ProjectStore) *Service { return &Service{projects: projects} }

// Register 登记检验项目。code 唯一，单位非空。
func (s *Service) Register(code, name, unit string) (*model.TestProject, error) {
	if code == "" || name == "" || unit == "" {
		return nil, model.ErrBadRequest
	}
	p := &model.TestProject{Code: code, Name: name, Unit: unit, State: model.ProjectActive}
	if err := s.projects.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

// Get 获取项目。
func (s *Service) Get(id int64) (*model.TestProject, error) {
	return s.projects.Get(id)
}

// List 列出全部项目。
func (s *Service) List() ([]*model.TestProject, error) {
	return s.projects.List()
}

// Seal 封存项目（封存后禁止修改质控结果）。
func (s *Service) Seal(id int64) error {
	p, err := s.projects.Get(id)
	if err != nil {
		return err
	}
	if p.State == model.ProjectSealed {
		return nil
	}
	return s.projects.UpdateState(id, model.ProjectSealed)
}

// Pause 暂停项目。
func (s *Service) Pause(id int64) error {
	if err := s.ensureMutable(id); err != nil {
		return err
	}
	return s.projects.UpdateState(id, model.ProjectPaused)
}

// Calibrate 置为校准中。
func (s *Service) Calibrate(id int64) error {
	if err := s.ensureMutable(id); err != nil {
		return err
	}
	return s.projects.UpdateState(id, model.ProjectCalibrating)
}

// Activate 重新启用。
func (s *Service) Activate(id int64) error {
	if err := s.ensureMutable(id); err != nil {
		return err
	}
	return s.projects.UpdateState(id, model.ProjectActive)
}

func (s *Service) ensureMutable(id int64) error {
	p, err := s.projects.Get(id)
	if err != nil {
		return err
	}
	if p.State == model.ProjectSealed {
		return model.ErrSealed
	}
	return nil
}

// EnsureNotSealed 校验项目未封存（封存后禁止写入/修改）。
func (s *Service) EnsureNotSealed(id int64) error {
	p, err := s.projects.Get(id)
	if err != nil {
		return err
	}
	if p.State == model.ProjectSealed {
		return model.ErrSealed
	}
	return nil
}
