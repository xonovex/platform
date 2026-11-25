package timestamp_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/timestamp"
)

func TestIsCalendarDate(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"2026-10-27", true},
		{"2024-02-29", true},
		{"2023-02-29", false},
		{"1900-02-29", false},
		{"2000-02-29", true},
		// Date.UTC reads years 0 to 99 as 1900 to 1999.
		{"0000-02-29", false},
		{"0001-02-29", false},
		{"0004-02-29", true},
		{"0100-02-29", false},
		{"0400-02-29", true},
		{"2026-04-31", false},
		{"2026-04-30", true},
		{"2026-06-31", false},
		{"2026-09-31", false},
		{"2026-11-31", false},
		{"2026-01-31", true},
		{"2026-12-31", true},
		{"2026-00-10", false},
		{"2026-13-10", false},
		{"2026-10-00", false},
		{"2026-10-32", false},
		{"2026-1-01", false},
		{"2026-10-27 ", false},
		{" 2026-10-27", false},
		{"2026-10-27\n", false},
		{"2026-10-27T00:00Z", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := timestamp.IsCalendarDate(tt.in); got != tt.want {
			t.Errorf("IsCalendarDate(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		millis int64
		ok     bool
	}{
		{"epoch Z", "1970-01-01T00:00Z", 0, true},
		{"seconds Z", "1970-01-01T00:00:01Z", 1000, true},
		{"fraction one digit", "1970-01-01T00:00:00.5Z", 500, true},
		{"fraction three digits", "1970-01-01T00:00:00.123Z", 123, true},
		{"fraction truncated", "1970-01-01T00:00:00.123999Z", 123, true},
		{"fraction short", "1970-01-01T00:00:00.12Z", 120, true},
		{"positive offset", "1970-01-01T01:00:00+01:00", 0, true},
		{"negative offset", "1970-01-01T00:00:00-01:30", 5400000, true},
		{"zero offset", "1970-01-01T00:00:00+00:00", 0, true},
		{"example", "2026-10-27T09:30:00+01:00", 1793089800000, true},
		{"before epoch", "1969-12-31T23:59:59Z", -1000, true},
		{"leap day", "2024-02-29T12:00Z", 1709208000000, true},
		{"no offset", "2026-10-27T09:30:00", 0, false},
		{"date only", "2026-10-27", 0, false},
		{"lowercase z", "2026-10-27T09:30:00z", 0, false},
		{"space separator", "2026-10-27 09:30:00Z", 0, false},
		{"trailing text", "2026-10-27T09:30:00Z ", 0, false},
		{"bad month", "2026-13-27T09:30Z", 0, false},
		{"bad day", "2026-02-30T09:30Z", 0, false},
		{"bad hour", "2026-10-27T24:00Z", 0, false},
		{"bad minute", "2026-10-27T09:60Z", 0, false},
		{"bad second", "2026-10-27T09:30:60Z", 0, false},
		{"bad offset hour", "2026-10-27T09:30+24:00", 0, false},
		{"bad offset minute", "2026-10-27T09:30+01:60", 0, false},
		{"fraction without seconds", "2026-10-27T09:30.5Z", 0, false},
		{"empty fraction", "2026-10-27T09:30:00.Z", 0, false},
		{"empty", "", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := timestamp.Parse(tt.in)
			if ok != tt.ok {
				t.Fatalf("Parse ok = %v, want %v", ok, tt.ok)
			}
			if timestamp.Valid(tt.in) != tt.ok {
				t.Errorf("Valid = %v, want %v", !tt.ok, tt.ok)
			}
			if ok && got.UnixMilli() != tt.millis {
				t.Errorf("Parse = %d ms, want %d", got.UnixMilli(), tt.millis)
			}
		})
	}
}

func TestParseKeepsTheOffsetZone(t *testing.T) {
	got, _ := timestamp.Parse("2026-10-27T09:30:00+01:00")
	if _, seconds := got.Zone(); seconds != 3600 {
		t.Errorf("zone offset = %d, want 3600", seconds)
	}
	got, _ = timestamp.Parse("2026-10-27T09:30:00Z")
	if _, seconds := got.Zone(); seconds != 0 {
		t.Errorf("zone offset = %d, want 0", seconds)
	}
}
