package store

import (
	"database/sql"
	"time"

	"task226-qcrule/internal/model"
)

// ResultStore 质控结果与仪器事件持久化。
type ResultStore struct {
	db *DB
}

// NewResultStore 构造。
func NewResultStore(db *DB) *ResultStore { return &ResultStore{db: db} }

// Create 写入一条质控结果（不在此处去重，去重由 service 层基于 serial_no + measured_at 幂等）。
func (s *ResultStore) Create(r *model.QCResult) error {
	now := time.Now()
	r.CreatedAt = now
	if r.State == "" {
		r.State = model.ResultNew
	}
	const q = `INSERT INTO qc_results(project_id,batch_id,serial_no,value,unit,measured_at,instrument,state,rule_version_id,z_score,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`
	res, err := s.db.Exec(q, r.ProjectID, r.BatchID, r.SerialNo, r.Value, r.Unit, iso(r.MeasuredAt), r.Instrument, string(r.State), r.RuleVersionID, r.ZScore, iso(now))
	if err != nil {
		return model.WrapErr("ResultStore.Create", err)
	}
	id, _ := res.LastInsertId()
	r.ID = id
	return nil
}

// Get 按 ID 获取。
func (s *ResultStore) Get(id int64) (*model.QCResult, error) {
	const q = `SELECT id,project_id,batch_id,serial_no,value,unit,measured_at,instrument,state,rule_version_id,z_score,created_at FROM qc_results WHERE id=?`
	row := s.db.QueryRow(q, id)
	return scanResult(row)
}

// GetByIdentity 按项目、控制序号和测量时刻查找结果，三者共同构成幂等键。
func (s *ResultStore) GetByIdentity(projectID int64, serialNo string, measuredAt time.Time) (*model.QCResult, error) {
	const q = `SELECT id,project_id,batch_id,serial_no,value,unit,measured_at,instrument,state,rule_version_id,z_score,created_at
		FROM qc_results WHERE project_id=? AND serial_no=? AND measured_at>=? AND measured_at<? ORDER BY measured_at ASC LIMIT 1`
	return scanResult(s.db.QueryRow(q, projectID, serialNo, iso(measuredAt), iso(measuredAt.Add(time.Second))))
}

// ListByProjectWindow 列出某项目时间窗内的结果（用于漂移统计），按测量时间升序。
func (s *ResultStore) ListByProjectWindow(projectID int64, start, end time.Time) ([]*model.QCResult, error) {
	const q = `SELECT id,project_id,batch_id,serial_no,value,unit,measured_at,instrument,state,rule_version_id,z_score,created_at
		FROM qc_results WHERE project_id=? AND measured_at>=? AND measured_at<=? ORDER BY measured_at ASC`
	rows, err := s.db.Query(q, projectID, iso(start), iso(end))
	if err != nil {
		return nil, model.WrapErr("ResultStore.ListByProjectWindow", err)
	}
	defer rows.Close()
	var out []*model.QCResult
	for rows.Next() {
		r, err := scanResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListByProject 列出项目全部结果，按测量时间升序返回。
func (s *ResultStore) ListByProject(projectID int64) ([]*model.QCResult, error) {
	const q = `SELECT id,project_id,batch_id,serial_no,value,unit,measured_at,instrument,state,rule_version_id,z_score,created_at
		FROM qc_results WHERE project_id=? ORDER BY measured_at ASC`
	rows, err := s.db.Query(q, projectID)
	if err != nil {
		return nil, model.WrapErr("ResultStore.ListByProject", err)
	}
	defer rows.Close()
	var out []*model.QCResult
	for rows.Next() {
		r, err := scanResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SetJudged 将结果标记为已判定并写入 Z 分数与规则版本。
func (s *ResultStore) SetJudged(id int64, st model.ResultState, z float64, ruleVersionID int64) error {
	const q = `UPDATE qc_results SET state=?, z_score=?, rule_version_id=? WHERE id=?`
	if _, err := s.db.Exec(q, string(st), z, ruleVersionID, id); err != nil {
		return model.WrapErr("ResultStore.SetJudged", err)
	}
	return nil
}

// AddInstrumentEvent 写入仪器事件。
func (s *ResultStore) AddInstrumentEvent(e *model.InstrumentEvent) error {
	now := time.Now()
	e.CreatedAt = now
	const q = `INSERT INTO instrument_events(project_id,instrument,kind,occurred_at,note,created_at) VALUES(?,?,?,?,?,?)`
	res, err := s.db.Exec(q, e.ProjectID, e.Instrument, e.Kind, iso(e.OccurredAt), e.Note, iso(now))
	if err != nil {
		return model.WrapErr("ResultStore.AddInstrumentEvent", err)
	}
	id, _ := res.LastInsertId()
	e.ID = id
	return nil
}

// ListInstrumentEvents 列出某项目仪器事件（按发生时间升序）。
func (s *ResultStore) ListInstrumentEvents(projectID int64) ([]*model.InstrumentEvent, error) {
	const q = `SELECT id,project_id,instrument,kind,occurred_at,note,created_at FROM instrument_events WHERE project_id=? ORDER BY occurred_at ASC`
	rows, err := s.db.Query(q, projectID)
	if err != nil {
		return nil, model.WrapErr("ResultStore.ListInstrumentEvents", err)
	}
	defer rows.Close()
	var out []*model.InstrumentEvent
	for rows.Next() {
		var e model.InstrumentEvent
		var occ, created string
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.Instrument, &e.Kind, &occ, &e.Note, &created); err != nil {
			return nil, model.WrapErr("ResultStore.scanEvent", err)
		}
		e.OccurredAt = parseISO(occ)
		e.CreatedAt = parseISO(created)
		out = append(out, &e)
	}
	return out, rows.Err()
}

func scanResult(scanner interface {
	Scan(dest ...interface{}) error
}) (*model.QCResult, error) {
	var (
		r                 model.QCResult
		measured, created string
	)
	if err := scanner.Scan(&r.ID, &r.ProjectID, &r.BatchID, &r.SerialNo, &r.Value, &r.Unit, &measured, &r.Instrument, &r.State, &r.RuleVersionID, &r.ZScore, &created); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, model.WrapErr("ResultStore.scan", err)
	}
	r.MeasuredAt = parseISO(measured)
	r.CreatedAt = parseISO(created)
	return &r, nil
}
