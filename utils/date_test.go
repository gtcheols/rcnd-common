package utils

import (
	"testing"
	"time"
)

func TestDate(t *testing.T) {
	t.Run("TestDate_GetTimestamp", TestDate_GetTimestamp)
	t.Run("TestDate_FormatAs", TestDate_FormatAs)
	t.Run("TestDate_FormatTimestamp", TestDate_FormatTimestamp)
}

func TestDate_GetTimestamp(t *testing.T) {
	tests := []struct {
		name string
	}{
		{"get_timestamp"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Date.GetTimestamp()
			t.Logf("get %s", result)
		})
	}
}

func TestDate_FormatAs(t *testing.T) {
	tests := []struct {
		name string
		tm   time.Time
		fm   string
	}{
		{"with_timestamp_format", time.Now(), TimestampFm},
		{"with_date_format", time.Now(), DateFm},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Date.FormatAs(tt.tm, tt.fm)
			t.Logf("FormatAs with %s : %s", tt.fm, result)
		})
	}
}

func TestDate_Formats(t *testing.T) {
	tm := time.Date(2026, 3, 7, 9, 5, 4, 0, time.UTC)
	tests := []struct {
		name string
		fm   string
		want string
	}{
		{"timestamp", TimestampFm, "20260307090504"},
		{"date", DateFm, "20260307"},
		{"date_hour", DateHourFm, "2026030709"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Date.FormatAs(tm, tt.fm); got != tt.want {
				t.Errorf("FormatAs(%q) = %q; want %q", tt.fm, got, tt.want)
			}
		})
	}
	if got := Date.FormatTimestamp(tm); got != "20260307090504" {
		t.Errorf("FormatTimestamp = %q", got)
	}
}

func TestDate_FormatTimestamp(t *testing.T) {
	tests := []struct {
		name string
		tm   time.Time
	}{
		{"current", time.Now()},
		{"yesterday", time.Now().AddDate(0, 0, -1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Date.FormatTimestamp(tt.tm)
			t.Logf("FormatTimestamp : %s", result)
		})
	}
}
