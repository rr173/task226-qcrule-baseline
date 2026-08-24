// Package stats 业务包：质控漂移检测核心算法。
//
// 计算某时间窗内控制品结果的均值/方差漂移，应用 Westgard 类规则（基于 n_sigma 控制限）
// 判定失控，并依据仪器事件时间线（试剂更换/校准/维护）给出漂移原因候选。
package stats

import (
	"math"
	"time"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/store"
	"task226-qcrule/internal/window"
)

// Analyzer 漂移分析器。
type Analyzer struct {
	results *store.ResultStore
}

// New 构造。
func New(results *store.ResultStore) *Analyzer { return &Analyzer{results: results} }

// Window 计算窗口定义（用于漂移统计）。
type Window struct {
	Start time.Time
	End   time.Time
}

// Compute 对指定项目、控制批在时间窗内计算结果，应用规则版本，生成漂移指标。
// 同时结合仪器事件推断原因候选。
func (a *Analyzer) Compute(projectID, batchID int64, batch *model.ControlBatch, rule *model.RuleVersion, win Window, events []*model.InstrumentEvent) (*model.DriftMetric, model.ResultState, error) {
	if !window.Valid(win.Start, win.End) {
		return nil, "", model.ErrBadRequest
	}
	results, err := a.results.ListByProjectWindow(projectID, win.Start, win.End)
	if err != nil {
		return nil, "", err
	}
	// 仅统计属于本批次的结果。
	var vals []float64
	for _, r := range results {
		if r.BatchID != batchID {
			continue
		}
		vals = append(vals, r.Value)
	}
	if len(vals) == 0 {
		return nil, model.ResultNew, nil
	}
	mean := meanOf(vals)
	sd := stdDev(vals, mean)
	meanShift := 0.0
	if batch.TargetSD != 0 {
		meanShift = (mean - batch.TargetMean) / batch.TargetSD
	}
	varRatio := 0.0
	if batch.TargetSD != 0 {
		varRatio = (sd * sd) / (batch.TargetSD * batch.TargetSD)
	}

	// 应用控制限：|meanShift| 超过 n_sigma 判定失控；方差比超过阈值（>4）视为方差失控；
	// 标准差过低（sd < minSigma，说明分辨力异常）也判失控。
	outOfCtrl := math.Abs(meanShift) > rule.NSigma || varRatio > 4.0 || (rule.MinSigma > 0 && sd > 0 && sd < rule.MinSigma)
	var state model.ResultState
	if outOfCtrl {
		state = model.ResultReview // 需复核
	} else {
		state = model.ResultJudged
	}

	reason := a.inferReason(win, events)
	d := &model.DriftMetric{
		ProjectID:     projectID,
		BatchID:       batchID,
		RuleVersionID: rule.ID,
		WindowStart:   win.Start,
		WindowEnd:     win.End,
		Mean:          mean,
		StdDev:        sd,
		TargetMean:    batch.TargetMean,
		TargetSD:      batch.TargetSD,
		MeanShift:     meanShift,
		VarRatio:      varRatio,
		Reason:        reason,
	}
	return d, state, nil
}

// inferReason 依据窗口内仪器事件推断漂移原因候选。
// 优先级：试剂更换 > 校准 > 维护 > 稳定/未知。
func (a *Analyzer) inferReason(win Window, events []*model.InstrumentEvent) model.DriftReason {
	var reagent, calibration, maintenance bool
	for _, e := range events {
		if window.Contains(e.OccurredAt, win.Start.Add(-72*time.Hour), win.End) {
			switch e.Kind {
			case "reagent_change":
				reagent = true
			case "calibration":
				calibration = true
			case "maintenance":
				maintenance = true
			}
		}
	}
	switch {
	case reagent:
		return model.ReasonReagentChange
	case calibration:
		return model.ReasonInstrumentDrift
	case maintenance:
		return model.ReasonInstrumentDrift
	default:
		return model.ReasonUnknown
	}
}

// ZScore 计算单条结果相对靶值的 Z 分数。
func ZScore(value float64, targetMean, targetSD float64) float64 {
	if targetSD == 0 {
		return 0
	}
	return (value - targetMean) / targetSD
}

func meanOf(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	var s float64
	for _, v := range vs {
		s += v
	}
	return s / float64(len(vs))
}

func stdDev(vs []float64, mean float64) float64 {
	if len(vs) < 2 {
		return 0
	}
	var acc float64
	for _, v := range vs {
		d := v - mean
		acc += d * d
	}
	return math.Sqrt(acc / float64(len(vs)-1))
}
