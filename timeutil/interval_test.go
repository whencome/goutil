package timeutil

import "testing"

func TestGetInterval(t *testing.T) {
	const hour = 3600
	tests := []struct {
		name           string
		start, end     string
		includeWeekend bool
		want           int64
	}{
		{"fridayToMonday", "2026-12-18 18:00:00", "2026-12-21 09:00:00", false, 15 * hour},
		{"weekendOnly", "2026-12-19 12:00:00", "2026-12-20 12:00:00", false, 0},
		{"wholeWeekend", "2026-12-19 00:00:00", "2026-12-21 00:00:00", false, 0},
		{"intoSaturday", "2026-12-18 23:59:59", "2026-12-19 00:00:01", false, 1},
		{"intoMonday", "2026-12-20 23:59:59", "2026-12-21 00:00:01", false, 1},
		{"weekdaysOnly", "2026-12-21 23:30:00", "2026-12-22 01:00:00", false, 90 * 60},
		{"nextFriday", "2026-12-18 18:00:00", "2026-12-25 09:00:00", false, 111 * hour},
		{"nextSaturday", "2026-12-19 18:00:00", "2026-12-26 09:00:00", false, 120 * hour},
		{"wholeWeek", "2026-12-18 18:00:00", "2026-12-25 18:00:00", false, 120 * hour},
		{"multipleWeeks", "2026-12-04 18:00:00", "2026-12-21 09:00:00", false, 255 * hour},
		// 上海 1991 年的两次夏令时切换都发生在周日，不应改变工作日秒数。
		{"springForward", "1991-04-12 18:00:00", "1991-04-21 12:00:00", false, 126 * hour},
		{"fallBack", "1991-09-13 18:00:00", "1991-09-22 12:00:00", false, 126 * hour},
		{"includeWeekend", "2026-12-18 18:00:00", "2026-12-21 09:00:00", true, 63 * hour},
		{"equal", "2026-12-18 18:00:00", "2026-12-18 18:00:00", false, 0},
		{"reversed", "2026-12-21 09:00:00", "2026-12-18 18:00:00", true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := Unix(tt.start), Unix(tt.end)
			if start == 0 || end == 0 {
				t.Fatal("invalid test timestamp")
			}
			if got := GetInterval(start, end, tt.includeWeekend); got != tt.want {
				t.Errorf("GetInterval(%s, %s, %t) = %d, want %d", tt.start, tt.end, tt.includeWeekend, got, tt.want)
			}
		})
	}
}
