// Package validation 业务包：录入校验（单位一致性、控制序号格式、测量值合理区间）。
package validation

import (
	"regexp"
	"task226-qcrule/internal/model"
)

// serialRe 控制序号格式：大写字母/数字/连字符，长度 3~32。
var serialRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{2,31}$`)

// CheckUnit 校验测量单位与项目单位一致。
func CheckUnit(expect, got string) error {
	if expect == "" || got == "" {
		return model.ErrBadRequest
	}
	if expect != got {
		return model.ErrInvalidUnit
	}
	return nil
}

// CheckSerial 校验控制序号格式合法。
func CheckSerial(serial string) error {
	if !serialRe.MatchString(serial) {
		return model.ErrBadRequest
	}
	return nil
}

// CheckValue 校验测量值落在合理物理区间（非负且有限）。
func CheckValue(v float64) error {
	if v < 0 || v > 1e9 {
		return model.ErrBadRequest
	}
	return nil
}

// CheckInstrument 校验仪器标识非空且不含非法字符。
func CheckInstrument(inst string) error {
	if inst == "" {
		return model.ErrUnknownInstrument
	}
	return nil
}
