// Package model 定义医学检验室质控规则漂移服务的领域实体、状态枚举与错误类型。
//
// 业务域：医学检验质量工程师登记检验项目与控制品批次，每日接收质控结果和仪器事件，
// 服务应用当前生效的质控规则计算均值/方差漂移并生成原因候选，工程师可确认规则例外、
// 冻结一段质控结论并发布审计快照。
package model

import (
	"errors"
	"fmt"
	"time"
)

// 领域错误集合。所有错误均带可读信息，供 HTTP 层映射为状态码。
var (
	ErrNotFound        = errors.New("resource not found")
	ErrConflict        = errors.New("conflict: duplicate key")
	ErrInvalidUnit     = errors.New("invalid measurement unit")
	ErrUnknownInstrument = errors.New("unknown instrument")
	ErrSealed          = errors.New("operation on sealed resource rejected")
	ErrInvalidState    = errors.New("invalid state transition")
	ErrBadRequest      = errors.New("bad request")
	ErrSerialNumberConfict = errors.New("control serial number conflict")
)

// ProjectState 检验项目状态。
type ProjectState string

const (
	ProjectActive    ProjectState = "启用"
	ProjectCalibrating ProjectState = "校准中"
	ProjectPaused    ProjectState = "暂停"
	ProjectSealed    ProjectState = "封存"
)

// ControlBatchState 控制批状态。
type ControlBatchState string

const (
	BatchPending   ControlBatchState = "待接收"
	BatchValid     ControlBatchState = "有效"
	BatchOutOfCtrl ControlBatchState = "失控"
	BatchReplaced  ControlBatchState = "替换"
)

// ResultState 质控结果状态。
type ResultState string

const (
	ResultNew      ResultState = "新到"
	ResultJudged   ResultState = "已判定"
	ResultReview   ResultState = "需复核"
	ResultConfirmed ResultState = "确认"
	ResultRevoked  ResultState = "撤销"
)

// RuleState 规则版本状态。
type RuleState string

const (
	RuleDraft  RuleState = "草稿"
	RuleActive RuleState = "生效"
	RuleObsolete RuleState = "废止"
)

// DriftReason 漂移原因候选类别。
type DriftReason string

const (
	ReasonInstrumentDrift DriftReason = "设备漂移"
	ReasonReagentChange   DriftReason = "试剂更换"
	ReasonRuleVersion     DriftReason = "规则版本改变"
	ReasonStable          DriftReason = "稳定"
	ReasonUnknown         DriftReason = "未知"
)

// TestProject 检验项目实体。
type TestProject struct {
	ID          int64       `json:"id"`
	Code        string      `json:"code"`        // 项目编码，唯一
	Name        string      `json:"name"`        // 项目名称
	Unit        string      `json:"unit"`        // 计量单位
	State       ProjectState `json:"state"`
	SealedAt    *time.Time  `json:"sealed_at,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// ControlBatch 控制品批次实体。
type ControlBatch struct {
	ID          int64           `json:"id"`
	ProjectID   int64           `json:"project_id"`
	LotNo       string          `json:"lot_no"`       // 批号
	SerialNo    string          `json:"serial_no"`    // 控制序号，同一项目内唯一（幂等键）
	TargetMean  float64         `json:"target_mean"`  // 靶值均值
	TargetSD    float64         `json:"target_sd"`     // 靶值标准差
	State       ControlBatchState `json:"state"`
	ReceivedAt  time.Time       `json:"received_at"`
	CreatedAt   time.Time       `json:"created_at"`
}

// QCResult 质控结果实体（每日上报的控制品测量结果）。
type QCResult struct {
	ID          int64       `json:"id"`
	ProjectID   int64       `json:"project_id"`
	BatchID     int64       `json:"batch_id"`
	SerialNo    string      `json:"serial_no"`   // 与 ControlBatch.SerialNo 对应
	Value       float64     `json:"value"`       // 测量值
	Unit        string      `json:"unit"`        // 单位，须与项目单位一致
	MeasuredAt  time.Time   `json:"measured_at"`
	Instrument  string      `json:"instrument"`  // 仪器标识
	State       ResultState `json:"state"`
	RuleVersionID int64     `json:"rule_version_id,omitempty"`
	ZScore      float64     `json:"z_score,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
}

// InstrumentEvent 仪器事件（如校准、维护、试剂更换）。
type InstrumentEvent struct {
	ID         int64     `json:"id"`
	ProjectID  int64     `json:"project_id"`
	Instrument string    `json:"instrument"`
	Kind       string    `json:"kind"`     // calibration / maintenance / reagent_change
	OccurredAt time.Time `json:"occurred_at"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
}

// RuleVersion 质控规则版本（含均值/方差判据与生效时刻）。
type RuleVersion struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	Name        string    `json:"name"`
	// Ns 为 Westgard 类规则参数：连续 N 个结果需判定；Sigma 为控制界限（单位 SD）。
	NSigma      float64   `json:"n_sigma"`
	MinSigma    float64   `json:"min_sigma"`  // 低于该绝对值视为失控
	State       RuleState `json:"state"`
	EffectiveAt time.Time `json:"effective_at"` // 显式生效时刻
	CreatedAt   time.Time `json:"created_at"`
}

// DriftMetric 漂移指标快照（每次判定生成）。
type DriftMetric struct {
	ID           int64       `json:"id"`
	ProjectID    int64       `json:"project_id"`
	BatchID      int64       `json:"batch_id"`
	RuleVersionID int64      `json:"rule_version_id"`
	WindowStart  time.Time   `json:"window_start"`
	WindowEnd    time.Time   `json:"window_end"`
	Mean         float64     `json:"mean"`
	StdDev       float64     `json:"std_dev"`
	TargetMean   float64     `json:"target_mean"`
	TargetSD     float64     `json:"target_sd"`
	MeanShift    float64     `json:"mean_shift"`   // (mean-targetMean)/targetSD
	VarRatio     float64     `json:"var_ratio"`    // stdDev^2/targetSD^2
	Reason       DriftReason `json:"reason"`
	ComputedAt   time.Time   `json:"computed_at"`
}

// ReviewDecision 原因复核决定。
type ReviewDecision struct {
	ID         int64       `json:"id"`
	ProjectID  int64       `json:"project_id"`
	DriftID    int64       `json:"drift_id"`
	Reason     DriftReason `json:"reason"`
	Operator   string      `json:"operator"`
	Conclusion string      `json:"conclusion"` // confirmed / rejected
	Note       string      `json:"note"`
	CreatedAt  time.Time   `json:"created_at"`
}

// AuditSnapshot 审计快照（冻结一段质控结论）。
type AuditSnapshot struct {
	ID         int64     `json:"id"`
	ProjectID  int64     `json:"project_id"`
	BatchID    int64     `json:"batch_id"`
	RuleVersionID int64  `json:"rule_version_id"`
	Title      string    `json:"title"`
	Payload    string    `json:"payload"`   // 冻结时的 JSON 结论
	FrozenAt   time.Time `json:"frozen_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// NewID 生成实体的可读错误包装。
func WrapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}
