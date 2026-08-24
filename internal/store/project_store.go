package store

import (
	"database/sql"
	"time"

	"task226-qcrule/internal/model"
)

// ProjectStore 检验项目持久化。
type ProjectStore struct {
	db *DB
}

// NewProjectStore 构造。
func NewProjectStore(db *DB) *ProjectStore { return &ProjectStore{db: db} }

// Create 登记检验项目。code 唯一，冲突返回 ErrConflict。
func (s *ProjectStore) Create(p *model.TestProject) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = p.CreatedAt
	if p.State == "" {
		p.State = model.ProjectActive
	}
	const q = `INSERT INTO test_projects(code,name,unit,state,sealed_at,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?)`
	res, err := s.db.Exec(q, p.Code, p.Name, p.Unit, string(p.State), nil, iso(p.CreatedAt), iso(p.UpdatedAt))
	if err != nil {
		if isUniqueErr(err) {
			return model.ErrConflict
		}
		return model.WrapErr("ProjectStore.Create", err)
	}
	id, _ := res.LastInsertId()
	p.ID = id
	return nil
}

// Get 按 ID 获取。
func (s *ProjectStore) Get(id int64) (*model.TestProject, error) {
	const q = `SELECT id,code,name,unit,state,sealed_at,created_at,updated_at FROM test_projects WHERE id=?`
	row := s.db.QueryRow(q, id)
	return scanProject(row)
}

// GetByCode 按编码获取。
func (s *ProjectStore) GetByCode(code string) (*model.TestProject, error) {
	const q = `SELECT id,code,name,unit,state,sealed_at,created_at,updated_at FROM test_projects WHERE code=?`
	row := s.db.QueryRow(q, code)
	return scanProject(row)
}

// List 列出全部（按 ID 升序）。
func (s *ProjectStore) List() ([]*model.TestProject, error) {
	const q = `SELECT id,code,name,unit,state,sealed_at,created_at,updated_at FROM test_projects ORDER BY id ASC`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, model.WrapErr("ProjectStore.List", err)
	}
	defer rows.Close()
	var out []*model.TestProject
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdateState 更新状态。封存时写入 sealed_at。
func (s *ProjectStore) UpdateState(id int64, st model.ProjectState) error {
	var sealed *string
	now := time.Now()
	if st == model.ProjectSealed {
		t := iso(now)
		sealed = &t
	}
	const q = `UPDATE test_projects SET state=?, sealed_at=CASE WHEN ? IS NOT NULL THEN ? ELSE sealed_at END, updated_at=? WHERE id=?`
	if _, err := s.db.Exec(q, string(st), sealed, sealed, iso(now), id); err != nil {
		return model.WrapErr("ProjectStore.UpdateState", err)
	}
	return nil
}

func scanProject(scanner interface {
	Scan(dest ...interface{}) error
}) (*model.TestProject, error) {
	var (
		p                        model.TestProject
		sealed, created, updated sql.NullString
	)
	if err := scanner.Scan(&p.ID, &p.Code, &p.Name, &p.Unit, &p.State, &sealed, &created, &updated); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, model.WrapErr("ProjectStore.scan", err)
	}
	if sealed.Valid && sealed.String != "" {
		p.SealedAt = parseOpt(sealed.String)
	}
	p.CreatedAt = parseISO(created.String)
	p.UpdatedAt = parseISO(updated.String)
	return &p, nil
}
