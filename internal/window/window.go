// Package window 业务包：漂移分析时间窗构造工具（滑动窗、日窗、对齐到整点）。
package window

import (
	"time"
)

// Daily 构造以 t 所在日期为起点的当日窗 [00:00, 次日 00:00)。
func Daily(t time.Time) (time.Time, time.Time) {
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return start, start.Add(24 * time.Hour)
}

// Sliding 以 end 为终点向前取 duration 长度的滑动窗。
func Sliding(end time.Time, duration time.Duration) (time.Time, time.Time) {
	return end.Add(-duration), end
}

// AlignHour 将时刻对齐到最近的整点（向下取整）。
func AlignHour(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
}

// Overlaps 判断两窗是否重叠。
func Overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

// Contains 判断时刻是否落在半开时间窗 [start, end) 内。
func Contains(t, start, end time.Time) bool {
	return !t.Before(start) && t.Before(end)
}

// Valid 判断时间窗是否为非空、正向窗口。
func Valid(start, end time.Time) bool {
	return start.Before(end)
}
