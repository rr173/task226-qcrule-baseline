package store

import (
	"database/sql"
	"time"

	"task226-qcrule/internal/model"
)

// ControlBatchStore 控制批持久化（serial_no 为同一项目内幂等键）。
type ControlBatchStore struct {
	db *DB
}

// NewControlBatchStore 构造。
func NewControlBatchStore(db *DB) *ControlBatchStore { return &ControlBatchStore{db: db} }

// Create 登记控制批。同一项目内 (project_id, serial_no) 唯一，冲突返回 ErrConflict。
func (s *ControlBatchStore) Create(b *model.ControlBatch) error {
	now := time.Now()
	b.CreatedAt = now
	b.ReceivedAt = now
	if b.State == "" {
		b.State = model.BatchPending
	}
	const q = `INSERT INTO control_batches(project_id,lot_no,serial_no,target_mean,target_sd,state,received_at,created_at)
		VALUES(?,?,?,?,?,?,?,?)`
	res, err := s.db.Exec(q, b.ProjectID, b.LotNo, b.SerialNo, b.TargetMean, b.TargetSD, string(b.State), iso(now), iso(now))
	if err != nil {
		if isUniqueErr(err) {
			return model.ErrConflict
		}
		return model.WrapErr("ControlBatchStore.Create", err)
	}
	id, _ := res.LastInsertId()
	b.ID = id
	return nil
}

// Get 按 ID 获取。
func (s *ControlBatchStore) Get(id int64) (*model.ControlBatch, error) {
	const q = `SELECT id,project_id,lot_no,serial_no,target_mean,target_sd,state,received_at,created_at FROM control_batches WHERE id=?`
	row := s.db.QueryRow(q, id)
	return scanBatch(row)
}

// GetBySerial 按项目+控制序号获取（幂等查询）。
func (s *ControlBatchStore) GetBySerial(projectID int64, serial string) (*model.ControlBatch, error) {
	const q = `SELECT id,project_id,lot_no,serial_no,target_mean,target_sd,state,received_at,created_at FROM control_batches WHERE project_id=? AND serial_no=?`
	row := s.db.QueryRow(q, projectID, serial)
	return scanBatch(row)
}

// ListByProject 列出某项目的控制批。
func (s *ControlBatchStore) ListByProject(projectID int64) ([]*model.ControlBatch, error) {
	const q = `SELECT id,project_id,lot_no,serial_no,target_mean,target_sd,state,received_at,created_at FROM control_batches WHERE project_id=? ORDER BY id ASC`
	rows, err := s.db.Query(q, projectID)
	if err != nil {
		return nil, model.WrapErr("ControlBatchStore.ListByProject", err)
	}
	defer rows.Close()
	var out []*model.ControlBatch
	for rows.Next() {
		b, err := scanBatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// UpdateState 更新控制批状态。
func (s *ControlBatchStore) UpdateState(id int64, st model.ControlBatchState) error {
	const q = `UPDATE control_batches SET state=? WHERE id=?`
	if _, err := s.db.Exec(q, string(st), id); err != nil {
		return model.WrapErr("ControlBatchStore.UpdateState", err)
	}
	return nil
}

func scanBatch(scanner interface {
	Scan(dest ...interface{}) error
}) (*model.ControlBatch, error) {
	var (
		b                      model.ControlBatch
		received, created      string
	)
	if err := scanner.Scan(&b.ID, &b.ProjectID, &b.LotNo, &b.SerialNo, &b.TargetMean, &b.TargetSD, &b.State, &received, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, model.WrapErr("ControlBatchStore.scan", err)
	}
	b.ReceivedAt = parseISO(received)
	b.CreatedAt = parseISO(created)
	return &b, nil
}
