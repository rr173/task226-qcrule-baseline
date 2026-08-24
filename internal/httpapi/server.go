// Package httpapi 提供 HTTP 层，路由统一前缀 /api，承载 ≥20 个 API 入口。
package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/service"
	"task226-qcrule/internal/stats"
)

// Server HTTP 服务。
type Server struct {
	svc *service.Service
}

// New 构造。
func New(svc *service.Service) *Server { return &Server{svc: svc} }

// Router 构建路由（前缀 /api）。
func (s *Server) Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/projects", s.handleProjects)                      // GET 列表 / POST 登记
	mux.HandleFunc("/api/projects/by-code", s.handleProjectByCode)         // GET 按编码查询
	mux.HandleFunc("/api/projects/", s.handleProjectByID)                  // GET/SEAL
	mux.HandleFunc("/api/batches", s.handleBatches)                        // POST 登记控制批
	mux.HandleFunc("/api/batches/by-serial", s.handleBatchBySerial)        // GET 按序号查询
	mux.HandleFunc("/api/batches/", s.handleBatchByID)                     // GET 列表
	mux.HandleFunc("/api/results", s.handleResults)                        // POST 写入结果
	mux.HandleFunc("/api/results/", s.handleResultList)                    // GET 项目结果
	mux.HandleFunc("/api/instrument-events", s.handleInstrumentEvents)     // POST 登记仪器事件
	mux.HandleFunc("/api/instrument-events/", s.handleInstrumentEventList) // GET 项目事件
	mux.HandleFunc("/api/rules", s.handleRules)                            // GET 列表 / POST 草稿
	mux.HandleFunc("/api/rules/by-id", s.handleRuleByID)                   // GET 规则版本
	mux.HandleFunc("/api/rules/publish", s.handleRulePublish)              // POST 发布
	mux.HandleFunc("/api/drift", s.handleDrift)                            // POST 执行漂移分析
	mux.HandleFunc("/api/drift/", s.handleDriftList)                       // GET 列表
	mux.HandleFunc("/api/drift/by-id", s.handleDriftByID)                  // GET 漂移指标
	mux.HandleFunc("/api/reviews", s.handleReviews)                        // POST 复核 / GET 列表
	mux.HandleFunc("/api/snapshots", s.handleSnapshots)                    // POST 冻结 / GET 列表
	mux.HandleFunc("/api/stats", s.handleStats)                            // GET 项目统计
	mux.HandleFunc("/api/health", s.handleHealth)                          // GET 健康检查
	return mux
}

// ---- 项目 ----

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := s.svc.ListProjects()
		jsonOrErr(w, list, err)
	case http.MethodPost:
		var body struct {
			Code string `json:"code"`
			Name string `json:"name"`
			Unit string `json:"unit"`
		}
		if err := decode(r, &body); err != nil {
			bad(w, err)
			return
		}
		p, err := s.svc.RegisterProject(body.Code, body.Name, body.Unit)
		jsonOrErr(w, p, err)
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) handleProjectByCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		bad(w, model.ErrBadRequest)
		return
	}
	p, err := s.svc.GetProjectByCode(code)
	jsonOrErr(w, p, err)
}

func (s *Server) handleProjectByID(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r.URL.Path, "/api/projects/")
	if err != nil {
		bad(w, err)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/seal") {
		if r.Method != http.MethodPost {
			methodNotAllowed(w)
			return
		}
		err := s.svc.SealProject(id)
		jsonOrErr(w, map[string]string{"status": "sealed"}, err)
		return
	}
	if r.Method == http.MethodGet {
		p, err := s.svc.GetProject(id)
		jsonOrErr(w, p, err)
		return
	}
	methodNotAllowed(w)
}

// ---- 控制批 ----

func (s *Server) handleBatches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var body struct {
		ProjectID  int64   `json:"project_id"`
		LotNo      string  `json:"lot_no"`
		SerialNo   string  `json:"serial_no"`
		TargetMean float64 `json:"target_mean"`
		TargetSD   float64 `json:"target_sd"`
	}
	if err := decode(r, &body); err != nil {
		bad(w, err)
		return
	}
	b, _, err := s.svc.RegisterBatch(body.ProjectID, body.LotNo, body.SerialNo, body.TargetMean, body.TargetSD)
	jsonOrErr(w, b, err)
}

func (s *Server) handleBatchByID(w http.ResponseWriter, r *http.Request) {
	// /api/batches/<id> 或 /api/batches?project_id= 列表
	if strings.Contains(r.URL.Path, "/api/batches/") {
		id, err := idFromPath(r.URL.Path, "/api/batches/")
		if err != nil {
			bad(w, err)
			return
		}
		if r.Method == http.MethodGet {
			b, err := s.svc.GetBatch(id)
			jsonOrErr(w, b, err)
			return
		}
		methodNotAllowed(w)
		return
	}
	pidStr := r.URL.Query().Get("project_id")
	pid, err := strconv.ParseInt(pidStr, 10, 64)
	if err != nil {
		bad(w, model.ErrBadRequest)
		return
	}
	list, err := s.svc.ListBatches(pid)
	jsonOrErr(w, list, err)
}

func (s *Server) handleBatchBySerial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	pid, err := queryInt(r, "project_id")
	if err != nil {
		bad(w, err)
		return
	}
	serial := r.URL.Query().Get("serial_no")
	if serial == "" {
		bad(w, model.ErrBadRequest)
		return
	}
	b, err := s.svc.GetBatchBySerial(pid, serial)
	jsonOrErr(w, b, err)
}

// ---- 结果 ----

func (s *Server) handleResults(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var body struct {
		ProjectID  int64   `json:"project_id"`
		BatchID    int64   `json:"batch_id"`
		SerialNo   string  `json:"serial_no"`
		Value      float64 `json:"value"`
		Unit       string  `json:"unit"`
		MeasuredAt string  `json:"measured_at"`
		Instrument string  `json:"instrument"`
	}
	if err := decode(r, &body); err != nil {
		bad(w, err)
		return
	}
	t, err := time.Parse(time.RFC3339, body.MeasuredAt)
	if err != nil {
		bad(w, model.ErrBadRequest)
		return
	}
	res := &model.QCResult{
		ProjectID:  body.ProjectID,
		BatchID:    body.BatchID,
		SerialNo:   body.SerialNo,
		Value:      body.Value,
		Unit:       body.Unit,
		MeasuredAt: t,
		Instrument: body.Instrument,
		State:      model.ResultNew,
	}
	out, created, err := s.svc.IngestResult(res)
	jsonOrErr(w, map[string]interface{}{"result": out, "created": created}, err)
}

func (s *Server) handleInstrumentEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var body struct {
		ProjectID  int64  `json:"project_id"`
		Instrument string `json:"instrument"`
		Kind       string `json:"kind"`
		OccurredAt string `json:"occurred_at"`
		Note       string `json:"note"`
	}
	if err := decode(r, &body); err != nil {
		bad(w, err)
		return
	}
	t, err := time.Parse(time.RFC3339, body.OccurredAt)
	if err != nil {
		bad(w, model.ErrBadRequest)
		return
	}
	e, err := s.svc.AddInstrumentEvent(body.ProjectID, body.Instrument, body.Kind, t, body.Note)
	jsonOrErr(w, e, err)
}

func (s *Server) handleResultList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	pid, err := queryInt(r, "project_id")
	if err != nil {
		bad(w, err)
		return
	}
	list, err := s.svc.ListResults(pid)
	jsonOrErr(w, list, err)
}

func (s *Server) handleInstrumentEventList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	pid, err := queryInt(r, "project_id")
	if err != nil {
		bad(w, err)
		return
	}
	list, err := s.svc.ListInstrumentEvents(pid)
	jsonOrErr(w, list, err)
}

// ---- 规则 ----

func (s *Server) handleRules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		pid, err := queryInt(r, "project_id")
		if err != nil {
			bad(w, model.ErrBadRequest)
			return
		}
		list, err := s.svc.ListRules(pid)
		jsonOrErr(w, list, err)
	case http.MethodPost:
		var body struct {
			ProjectID   int64   `json:"project_id"`
			Name        string  `json:"name"`
			NSigma      float64 `json:"n_sigma"`
			MinSigma    float64 `json:"min_sigma"`
			EffectiveAt string  `json:"effective_at"`
		}
		if err := decode(r, &body); err != nil {
			bad(w, err)
			return
		}
		var eff time.Time
		if body.EffectiveAt != "" {
			eff, _ = time.Parse(time.RFC3339, body.EffectiveAt)
		}
		rv, err := s.svc.DraftRule(body.ProjectID, body.Name, body.NSigma, body.MinSigma, eff)
		jsonOrErr(w, rv, err)
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) handleRulePublish(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var body struct {
		RuleID      int64  `json:"rule_id"`
		EffectiveAt string `json:"effective_at"`
	}
	if err := decode(r, &body); err != nil {
		bad(w, err)
		return
	}
	var eff time.Time
	if body.EffectiveAt != "" {
		eff, _ = time.Parse(time.RFC3339, body.EffectiveAt)
	}
	err := s.svc.PublishRule(body.RuleID, eff)
	jsonOrErr(w, map[string]string{"status": "published"}, err)
}

func (s *Server) handleRuleByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	id, err := queryInt(r, "id")
	if err != nil {
		bad(w, err)
		return
	}
	rule, err := s.svc.GetRule(id)
	jsonOrErr(w, rule, err)
}

// ---- 漂移 ----

func (s *Server) handleDrift(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var body struct {
		ProjectID int64  `json:"project_id"`
		BatchID   int64  `json:"batch_id"`
		Start     string `json:"start"`
		End       string `json:"end"`
	}
	if err := decode(r, &body); err != nil {
		bad(w, err)
		return
	}
	start, err1 := time.Parse(time.RFC3339, body.Start)
	end, err2 := time.Parse(time.RFC3339, body.End)
	if err1 != nil || err2 != nil {
		bad(w, model.ErrBadRequest)
		return
	}
	d, state, err := s.svc.AnalyzeDrift(body.ProjectID, body.BatchID, stats.Window{Start: start, End: end})
	if d == nil && err == nil {
		jsonOrErr(w, map[string]string{"state": string(state)}, nil)
		return
	}
	jsonOrErr(w, map[string]interface{}{"drift": d, "state": string(state)}, err)
}

func (s *Server) handleDriftList(w http.ResponseWriter, r *http.Request) {
	pid, err := queryInt(r, "project_id")
	if err != nil {
		bad(w, model.ErrBadRequest)
		return
	}
	list, err := s.svc.ListDrift(pid)
	jsonOrErr(w, list, err)
}

func (s *Server) handleDriftByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	id, err := queryInt(r, "id")
	if err != nil {
		bad(w, err)
		return
	}
	d, err := s.svc.GetDrift(id)
	jsonOrErr(w, d, err)
}

// ---- 复核 ----

func (s *Server) handleReviews(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			ProjectID  int64  `json:"project_id"`
			DriftID    int64  `json:"drift_id"`
			Reason     string `json:"reason"`
			Operator   string `json:"operator"`
			Conclusion string `json:"conclusion"`
			Note       string `json:"note"`
		}
		if err := decode(r, &body); err != nil {
			bad(w, err)
			return
		}
		dec, err := s.svc.ConfirmReview(body.ProjectID, body.DriftID, model.DriftReason(body.Reason), body.Operator, body.Conclusion, body.Note)
		jsonOrErr(w, dec, err)
	case http.MethodGet:
		pid, err := queryInt(r, "project_id")
		if err != nil {
			bad(w, model.ErrBadRequest)
			return
		}
		list, err := s.svc.ListReviews(pid)
		jsonOrErr(w, list, err)
	default:
		methodNotAllowed(w)
	}
}

// ---- 快照 ----

func (s *Server) handleSnapshots(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			ProjectID     int64       `json:"project_id"`
			BatchID       int64       `json:"batch_id"`
			RuleVersionID int64       `json:"rule_version_id"`
			Title         string      `json:"title"`
			Payload       interface{} `json:"payload"`
		}
		if err := decode(r, &body); err != nil {
			bad(w, err)
			return
		}
		snap, err := s.svc.FreezeSnapshot(body.ProjectID, body.BatchID, body.RuleVersionID, body.Title, body.Payload)
		jsonOrErr(w, snap, err)
	case http.MethodGet:
		pid, err := queryInt(r, "project_id")
		if err != nil {
			bad(w, model.ErrBadRequest)
			return
		}
		list, err := s.svc.ListSnapshots(pid)
		jsonOrErr(w, list, err)
	default:
		methodNotAllowed(w)
	}
}

// ---- 统计与健康 ----

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	pid, err := queryInt(r, "project_id")
	if err != nil {
		bad(w, model.ErrBadRequest)
		return
	}
	proj, err := s.svc.GetProject(pid)
	if err != nil {
		bad(w, err)
		return
	}
	batches, _ := s.svc.ListBatches(pid)
	drifts, _ := s.svc.ListDrift(pid)
	jsonOrErr(w, map[string]interface{}{
		"project": proj,
		"batches": len(batches),
		"drifts":  len(drifts),
	}, nil)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	jsonOrErr(w, map[string]string{"status": "ok"}, nil)
}

// ---- 辅助 ----

// writeJSON 写出 JSON 响应。
