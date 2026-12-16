package datetime

import (
	"testing"
	"time"
)

func TestCalendarComparisonsUseUTC(t *testing.T) {
	original := time.Local
	t.Cleanup(func() { time.Local = original })

	// 2023-12-31 was Sunday; moving one second forward crosses every UTC boundary.
	midnight := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC).Unix()
	cases := []struct {
		name string
		same func(int64, int64) bool
		diff func(int64, int64) int32
	}{
		{"minute", IsSameMinute, HowDiffMin},
		{"hour", IsSameHour, HowDiffHour},
		{"day", IsSameDay, HowDiffDays},
		{"ISO week", IsSameWeek, HowDiffWeek},
		{"month", IsSameMonth, HowDiffMonth},
		{"year", IsSameYear, HowDiffYear},
	}
	for _, zone := range []*time.Location{time.UTC, time.FixedZone("UTC+08", 8*3600), time.FixedZone("UTC+05:30", 330*60)} {
		t.Run(zone.String(), func(t *testing.T) {
			time.Local = zone
			for _, tc := range cases {
				if tc.same(midnight-1, midnight) || !tc.same(midnight, midnight+1) {
					t.Errorf("%s: wrong same-period result at UTC midnight", tc.name)
				}
				if got := tc.diff(midnight-1, midnight); got != 1 {
					t.Errorf("%s: UTC boundary count = %d, want 1", tc.name, got)
				}
			}
			if !IsSameDayByDayBeginHour(midnight+6*3600-1, midnight+6*3600, 6) {
				t.Error("did not detect crossing 06:00 UTC within one day")
			}
		})
	}
}

func TestConfiguredFixedOffsets(t *testing.T) {
	for code, want := range map[string]int32{
		"es": 60, "CO": -300, "MK": 60, "UY": -180, "JO": 180,
		"gl": -120, "SY": 180, "KZ": 300, "AE": 240, "SR": -180, "US": -480, "ZZ": 0, "": 0,
	} {
		if got := GetConfTimeOffset(code); got != want {
			t.Errorf("GetConfTimeOffset(%q) = %d, want %d", code, got, want)
		}
	}
}

func TestWallClockWindow(t *testing.T) {
	const start = int64(1704067200) // 2024-01-01 00:00, encoded as UTC.
	const end = start + 60
	for _, tc := range []struct {
		name    string
		local   bool
		offset  int32
		country string
		shift   int64
	}{
		{"country lookup", false, 0, "es", 3600},
		{"explicit negative offset", false, -330, "ES", -330 * 60},
		{"bypass offset", true, 60, "ES", 0},
		{"unknown country", false, 0, "ZZ", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := start - tc.shift
			if got := LocalTimestamp(now, tc.local, tc.offset, tc.country); got != start {
				t.Fatalf("shifted timestamp = %d, want %d", got, start)
			}
			for _, delta := range []int64{-1, 0, 59, 60} {
				want := delta >= 0 && delta < 60
				if got := AppInTimeRangeByZone(start, end, tc.local, tc.offset, tc.country, now+delta); got != want {
					t.Errorf("at start %+ds: in window = %v, want %v", delta, got, want)
				}
			}
		})
	}
}

func TestZoneComparisonsAt(t *testing.T) {
	// Subtracting a minute from the epoch crosses all boundaries except ISO week.
	const previous = int64(-60)
	for name, compare := range map[string]func(int64, bool, int32, string, int64) bool{
		"hour": SameHourAt, "day": SameDayAt, "week": SameWeekAt,
		"month": SameMonthAt, "year": SameYearAt,
	} {
		if !compare(0, true, 0, "", 0) || !compare(3600, false, 0, "ES", 0) {
			t.Errorf("Same%sAt did not use the supplied epoch or its shifted value", name)
		}
	}
	for name, tc := range map[string]struct {
		diff func(int64, bool, int32, string, int64) int32
		want int32
	}{
		"minute": {DiffMinAt, 1}, "hour": {DiffHourAt, 1}, "day": {DiffDayAt, 1},
		"week": {DiffWeekAt, 0}, "month": {DiffMonthAt, 1}, "year": {DiffYearAt, 1},
	} {
		if got := tc.diff(previous, true, 0, "", 0); got != tc.want {
			t.Errorf("Diff%sAt = %d, want %d", name, got, tc.want)
		}
	}
	for now, want := range map[int64]int64{-1: -1, 0: 0, 59: 0, 60: 0, 61: 1} {
		if got := DiffTimeRangeAt(0, 60, true, 0, "", now); got != want {
			t.Errorf("DiffTimeRangeAt at %d = %d, want %d", now, got, want)
		}
	}
	if got := DiffTimeRangeAt(3599, 3601, false, 0, "ES", 0); got != 0 {
		t.Errorf("DiffTimeRangeAt with country offset = %d, want 0", got)
	}
}
