// Package controlbatch 业务包：控制品批次管理（幂等登记、状态流转）。
package controlbatch

import (
	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
)

// Service 控制批业务服务。
type Service struct {
	batches *store.ControlBatchStore
}

// New 构造。
func New(batches *store.ControlBatchStore) *Service { return &Service{batches: batches} }

// Register 幂等登记控制批。同 (project_id, serial_no) 已存在时返回既有批次而非报错，实现幂等。
func (s *Service) Register(projectID int64, lotNo, serialNo string, targetMean, targetSD float64) (*model.ControlBatch, bool, error) {
	if serialNo == "" {
		return nil, false, model.ErrBadRequest
	}
	if existing, err := s.batches.GetBySerial(projectID, serialNo); err == nil {
		return existing, false, nil // 幂等：返回既有
	}
	b := &model.ControlBatch{
		ProjectID:  projectID,
		LotNo:      lotNo,
		SerialNo:   serialNo,
		TargetMean: targetMean,
		TargetSD:   targetSD,
		State:      model.BatchPending,
	}
	if err := s.batches.Create(b); err != nil {
		return nil, false, err
	}
	return b, true, nil
}

// MarkValid 标记有效（接收完成）。
func (s *Service) MarkValid(id int64) error {
	return s.batches.UpdateState(id, model.BatchValid)
}

// MarkOutOfControl 标记失控。
func (s *Service) MarkOutOfControl(id int64) error {
	return s.batches.UpdateState(id, model.BatchOutOfCtrl)
}

// Replace 替换为新批次（旧批次标记替换）。
func (s *Service) Replace(id int64) error {
	return s.batches.UpdateState(id, model.BatchReplaced)
}

// Get 获取。
func (s *Service) Get(id int64) (*model.ControlBatch, error) {
	return s.batches.Get(id)
}

// ListByProject 列出。
func (s *Service) ListByProject(projectID int64) ([]*model.ControlBatch, error) {
	return s.batches.ListByProject(projectID)
}
