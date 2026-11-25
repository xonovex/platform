// Package timestamp reads the two date forms of the Workflow contract: an ISO
// 8601 datetime with an explicit UTC offset, and a calendar date.
package timestamp

import (
	"regexp"
	"strconv"
	"time"
)

var (
	datetimeOffset = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})T([0-9]{2}):([0-9]{2})(?::([0-9]{2})(?:\.([0-9]+))?)?(?:Z|([+-])([0-9]{2}):([0-9]{2}))$`)
	calendarDate   = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})$`)
)

func number(text string) int {
	n, _ := strconv.Atoi(text)
	return n
}

// daysInMonth counts the years 0 to 99 as 1900 to 1999 when it decides a leap
// year, because the reference validator inherits that reading from Date.UTC.
func daysInMonth(year, month int) int {
	if 0 <= year && year <= 99 {
		year += 1900
	}
	switch month {
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

func validDate(year, month, day int) bool {
	return 1 <= month && month <= 12 && 1 <= day && day <= daysInMonth(year, month)
}

// IsCalendarDate reports whether text is a valid YYYY-MM-DD date.
func IsCalendarDate(text string) bool {
	m := calendarDate.FindStringSubmatch(text)
	return m != nil && validDate(number(m[1]), number(m[2]), number(m[3]))
}

// Valid reports whether text is an ISO 8601 datetime with an explicit offset,
// such as 2026-10-27T09:30:00+01:00 or 2026-10-27T08:30Z.
func Valid(text string) bool {
	_, ok := Parse(text)
	return ok
}

// Parse returns the instant of a datetime with an offset, kept to the
// millisecond as the reference validator compares instants.
func Parse(text string) (time.Time, bool) {
	m := datetimeOffset.FindStringSubmatch(text)
	if m == nil {
		return time.Time{}, false
	}
	year, month, day := number(m[1]), number(m[2]), number(m[3])
	hour, minute, second := number(m[4]), number(m[5]), number(m[6])
	offsetHour, offsetMinute := number(m[9]), number(m[10])
	if !validDate(year, month, day) || hour > 23 || minute > 59 || second > 59 || offsetHour > 23 || offsetMinute > 59 {
		return time.Time{}, false
	}
	millis := number((m[7] + "000")[:3])
	offset := (offsetHour*60 + offsetMinute) * 60
	if m[8] == "-" {
		offset = -offset
	}
	zone := time.UTC
	if m[8] != "" {
		zone = time.FixedZone("", offset)
	}
	return time.Date(year, time.Month(month), day, hour, minute, second, millis*int(time.Millisecond), zone), true
}
