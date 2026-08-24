package store

import (
	"database/sql"
	"time"

	"task226-qcrule/internal/model"
)

// DriftStore 漂移指标、原因复核与审计快照持久化。
type DriftStore struct {
	db *DB
}

// NewDriftStore 构造。
func NewDriftStore(db *DB) *DriftStore { return &DriftStore{db: db} }

// SaveDrift 保存一次漂移指标计算。
func (s *DriftStore) SaveDrift(d *model.DriftMetric) error {
	now := time.Now()
	d.ComputedAt = now
	const q = `INSERT INTO drift_metrics(project_id,batch_id,rule_version_id,window_start,window_end,mean,std_dev,target_mean,target_sd,mean_shift,var_ratio,reason,computed_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`
	res, err := s.db.Exec(q, d.ProjectID, d.BatchID, d.RuleVersionID, iso(d.WindowStart), iso(d.WindowEnd), d.Mean, d.StdDev, d.TargetMean, d.TargetSD, d.MeanShift, d.VarRatio, string(d.Reason), iso(now))
	if err != nil {
		return model.WrapErr("DriftStore.SaveDrift", err)
	}
	id, _ := res.LastInsertId()
	d.ID = id
	return nil
}

// ListDriftByProject 列出某项目漂移指标（按计算时间降序）。
func (s *DriftStore) ListDriftByProject(projectID int64) ([]*model.DriftMetric, error) {
	const q = `SELECT id,project_id,batch_id,rule_version_id,window_start,window_end,mean,std_dev,target_mean,target_sd,mean_shift,var_ratio,reason,computed_at FROM drift_metrics WHERE project_id=? ORDER BY computed_at DESC`
	rows, err := s.db.Query(q, projectID)
	if err != nil {
		return nil, model.WrapErr("DriftStore.ListDriftByProject", err)
	}
	defer rows.Close()
	var out []*model.DriftMetric
	for rows.Next() {
		d, err := scanDrift(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// GetDrift 按 ID 获取。
func (s *DriftStore) GetDrift(id int64) (*model.DriftMetric, error) {
	const q = `SELECT id,project_id,batch_id,rule_version_id,window_start,window_end,mean,std_dev,target_mean,target_sd,mean_shift,var_ratio,reason,computed_at FROM drift_metrics WHERE id=?`
	row := s.db.QueryRow(q, id)
	return scanDrift(row)
}

// SaveReview 保存原因复核决定。
func (s *DriftStore) SaveReview(r *model.ReviewDecision) error {
	now := time.Now()
	r.CreatedAt = now
	const q = `INSERT INTO review_decisions(project_id,drift_id,reason,operator,conclusion,note,created_at) VALUES(?,?,?,?,?,?,?)`
	res, err := s.db.Exec(q, r.ProjectID, r.DriftID, string(r.Reason), r.Operator, r.Conclusion, r.Note, iso(now))
	if err != nil {
		return model.WrapErr("DriftStore.SaveReview", err)
	}
	id, _ := res.LastInsertId()
	r.ID = id
	return nil
}

// ListReviews 列出某项目复核决定。
func (s *DriftStore) ListReviews(projectID int64) ([]*model.ReviewDecision, error) {
	const q = `SELECT id,project_id,drift_id,reason,operator,conclusion,note,created_at FROM review_decisions WHERE project_id=? ORDER BY created_at DESC`
	rows, err := s.db.Query(q, projectID)
	if err != nil {
		return nil, model.WrapErr("DriftStore.ListReviews", err)
	}
	defer rows.Close()
	var out []*model.ReviewDecision
	for rows.Next() {
		var r model.ReviewDecision
		var created string
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.DriftID, &r.Reason, &r.Operator, &r.Conclusion, &r.Note, &created); err != nil {
			return nil, model.WrapErr("DriftStore.scanReview", err)
		}
		r.CreatedAt = parseISO(created)
		out = append(out, &r)
	}
	return out, rows.Err()
}

// SaveSnapshot 冻结审计快照。
func (s *DriftStore) SaveSnapshot(a *model.AuditSnapshot) error {
	now := time.Now()
	a.CreatedAt = now
	a.FrozenAt = now
	const q = `INSERT INTO audit_snapshots(project_id,batch_id,rule_version_id,title,payload,frozen_at,created_at) VALUES(?,?,?,?,?,?,?)`
	res, err := s.db.Exec(q, a.ProjectID, a.BatchID, a.RuleVersionID, a.Title, a.Payload, iso(now), iso(now))
	if err != nil {
		return model.WrapErr("DriftStore.SaveSnapshot", err)
	}
	id, _ := res.LastInsertId()
	a.ID = id
	return nil
}

// ListSnapshots 列出某项目审计快照。
func (s *DriftStore) ListSnapshots(projectID int64) ([]*model.AuditSnapshot, error) {
	const q = `SELECT id,project_id,batch_id,rule_version_id,title,payload,frozen_at,created_at FROM audit_snapshots WHERE project_id=? ORDER BY frozen_at DESC`
	rows, err := s.db.Query(q, projectID)
	if err != nil {
		return nil, model.WrapErr("DriftStore.ListSnapshots", err)
	}
	defer rows.Close()
	var out []*model.AuditSnapshot
	for rows.Next() {
		var a model.AuditSnapshot
		var frozen, created string
		if err := rows.Scan(&a.ID, &a.ProjectID, &a.BatchID, &a.RuleVersionID, &a.Title, &a.Payload, &frozen, &created); err != nil {
			return nil, model.WrapErr("DriftStore.scanSnapshot", err)
		}
		a.FrozenAt = parseISO(frozen)
		a.CreatedAt = parseISO(created)
		out = append(out, &a)
	}
	return out, rows.Err()
}

func scanDrift(scanner interface {
	Scan(dest ...interface{}) error
}) (*model.DriftMetric, error) {
	var (
		d                                              model.DriftMetric
		ws, we, computed                               string
	)
	if err := scanner.Scan(&d.ID, &d.ProjectID, &d.BatchID, &d.RuleVersionID, &ws, &we, &d.Mean, &d.StdDev, &d.TargetMean, &d.TargetSD, &d.MeanShift, &d.VarRatio, &d.Reason, &computed); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, model.WrapErr("DriftStore.scanDrift", err)
	}
	d.WindowStart = parseISO(ws)
	d.WindowEnd = parseISO(we)
	d.ComputedAt = parseISO(computed)
	return &d, nil
}
