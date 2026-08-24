package store

import (
	"database/sql"
	"time"

	"task226-qcrule/internal/model"
)

// RuleStore 规则版本持久化。同一项目仅允许一个生效版本（切换需显式标记生效时刻）。
type RuleStore struct {
	db *DB
}

// NewRuleStore 构造。
func NewRuleStore(db *DB) *RuleStore { return &RuleStore{db: db} }

// Create 创建规则版本（草稿）。
func (s *RuleStore) Create(r *model.RuleVersion) error {
	now := time.Now()
	r.CreatedAt = now
	if r.State == "" {
		r.State = model.RuleDraft
	}
	if r.EffectiveAt.IsZero() {
		r.EffectiveAt = now
	}
	const q = `INSERT INTO rule_versions(project_id,name,n_sigma,min_sigma,state,effective_at,created_at) VALUES(?,?,?,?,?,?,?)`
	res, err := s.db.Exec(q, r.ProjectID, r.Name, r.NSigma, r.MinSigma, string(r.State), iso(r.EffectiveAt), iso(now))
	if err != nil {
		return model.WrapErr("RuleStore.Create", err)
	}
	id, _ := res.LastInsertId()
	r.ID = id
	return nil
}

// Get 按 ID 获取。
func (s *RuleStore) Get(id int64) (*model.RuleVersion, error) {
	const q = `SELECT id,project_id,name,n_sigma,min_sigma,state,effective_at,created_at FROM rule_versions WHERE id=?`
	row := s.db.QueryRow(q, id)
	return scanRule(row)
}

// ListByProject 列出某项目全部规则版本（按生效时刻升序）。
func (s *RuleStore) ListByProject(projectID int64) ([]*model.RuleVersion, error) {
	const q = `SELECT id,project_id,name,n_sigma,min_sigma,state,effective_at,created_at FROM rule_versions WHERE project_id=? ORDER BY effective_at ASC`
	rows, err := s.db.Query(q, projectID)
	if err != nil {
		return nil, model.WrapErr("RuleStore.ListByProject", err)
	}
	defer rows.Close()
	var out []*model.RuleVersion
	for rows.Next() {
		r, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ActiveAt 返回某项目在指定时刻生效的规则版本（effective_at<=t 且状态为生效，取最新）。
func (s *RuleStore) ActiveAt(projectID int64, t time.Time) (*model.RuleVersion, error) {
	const q = `SELECT id,project_id,name,n_sigma,min_sigma,state,effective_at,created_at FROM rule_versions
		WHERE project_id=? AND state=? AND effective_at<=? ORDER BY effective_at DESC LIMIT 1`
	row := s.db.QueryRow(q, projectID, string(model.RuleActive), iso(t))
	return scanRule(row)
}

// SetState 更新规则状态。
func (s *RuleStore) SetState(id int64, st model.RuleState) error {
	const q = `UPDATE rule_versions SET state=? WHERE id=?`
	if _, err := s.db.Exec(q, string(st), id); err != nil {
		return model.WrapErr("RuleStore.SetState", err)
	}
	return nil
}

// UpdateEffectiveAt 更新规则显式生效时刻。
func (s *RuleStore) UpdateEffectiveAt(id int64, effectiveAt time.Time) error {
	const q = `UPDATE rule_versions SET effective_at=? WHERE id=?`
	if _, err := s.db.Exec(q, iso(effectiveAt), id); err != nil {
		return model.WrapErr("RuleStore.UpdateEffectiveAt", err)
	}
	return nil
}

func scanRule(scanner interface {
	Scan(dest ...interface{}) error
}) (*model.RuleVersion, error) {
	var (
		r            model.RuleVersion
		eff, created string
	)
	if err := scanner.Scan(&r.ID, &r.ProjectID, &r.Name, &r.NSigma, &r.MinSigma, &r.State, &eff, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, model.WrapErr("RuleStore.scan", err)
	}
	r.EffectiveAt = parseISO(eff)
	r.CreatedAt = parseISO(created)
	return &r, nil
}
