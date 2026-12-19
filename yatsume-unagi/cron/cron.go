package cron

import (
	"strconv"
	"strings"
	"time"
)

var monthNames = [...]string{
	"JAN", "FEB", "MAR", "APR", "MAY", "JUN",
	"JUL", "AUG", "SEP", "OCT", "NOV", "DEC",
}

var dayNames = [...]string{
	"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT",
}

type CronExpression struct {
	text   string
	fields []string

	minutes  [60]bool
	hours    [24]bool
	days     [32]bool
	months   [13]bool
	weekdays [7]bool

	dayOfMonthRestricted bool
	dayOfWeekRestricted  bool
}

// Text returns the expression as written.
func (c *CronExpression) Text() string {
	return c.text
}

// Fields returns the five raw fields:
// minute, hour, day-of-month, month, day-of-week.
func (c *CronExpression) Fields() []string {
	return append([]string(nil), c.fields...)
}

// Parse parses a five-field cron expression.
func Parse(text string) (*CronExpression, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, strconv.ErrSyntax
	}

	fields := strings.Fields(trimmed)
	if len(fields) != 5 {
		return nil, strconv.ErrSyntax
	}

	c := &CronExpression{
		text:                 trimmed,
		fields:               fields,
		dayOfMonthRestricted: !strings.HasPrefix(fields[2], "*"),
		dayOfWeekRestricted:  !strings.HasPrefix(fields[4], "*"),
	}

	if !parseField(fields[0], 0, 59, nil, c.minutes[:]) ||
		!parseField(fields[1], 0, 23, nil, c.hours[:]) ||
		!parseField(fields[2], 1, 31, nil, c.days[:]) ||
		!parseField(fields[3], 1, 12, monthNames[:], c.months[:]) {

		return nil, strconv.ErrSyntax
	}

	var weekdays [8]bool
	if !parseField(fields[4], 0, 7, dayNames[:], weekdays[:]) {
		return nil, strconv.ErrSyntax
	}

	// 7 is an alias for Sunday.
	weekdays[0] = weekdays[0] || weekdays[7]
	copy(c.weekdays[:], weekdays[:7])

	return c, nil
}

// Next returns the first matching minute strictly after after.
// Returns nil when no occurrence is found within five years.
func (c *CronExpression) Next(after time.Time) *time.Time {
	t := after.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)

	for t.Before(limit) {
		if !c.months[t.Month()] {
			t = time.Date(
				t.Year(), t.Month()+1, 1,
				0, 0, 0, 0, t.Location(),
			)
			continue
		}

		if !c.dayMatches(t) {
			t = time.Date(
				t.Year(), t.Month(), t.Day()+1,
				0, 0, 0, 0, t.Location(),
			)
			continue
		}

		if !c.hours[t.Hour()] {
			t = t.Truncate(time.Hour).Add(time.Hour)
			continue
		}

		if !c.minutes[t.Minute()] {
			t = t.Add(time.Minute)
			continue
		}

		return &t
	}

	return nil
}

// Occurrences enumerates matching occurrences within
// [fromInclusive, toInclusive], capped at maxCount.
func (c *CronExpression) Occurrences(
	fromInclusive time.Time,
	toInclusive time.Time,
	maxCount int,
) []time.Time {
	if toInclusive.Before(fromInclusive) || maxCount <= 0 {
		return nil
	}

	var result []time.Time

	cursor := fromInclusive.Add(-time.Minute)

	for len(result) < maxCount {
		next := c.Next(cursor)
		if next == nil || next.After(toInclusive) {
			break
		}

		if !next.Before(fromInclusive) {
			result = append(result, *next)
		}

		cursor = *next
	}

	return result
}

func (c *CronExpression) dayMatches(t time.Time) bool {
	dom := c.days[t.Day()]
	dow := c.weekdays[int(t.Weekday())]

	if c.dayOfMonthRestricted && c.dayOfWeekRestricted {
		return dom || dow
	}

	return dom && dow
}

func parseField(
	field string,
	min int,
	max int,
	names []string,
	target []bool,
) bool {
	for part := range strings.SplitSeq(field, ",") {
		if part == "" {
			return false
		}

		rangePart := part
		step := 1

		if before, after, ok := strings.Cut(part, "/"); ok {
			if strings.IndexByte(after, '/') >= 0 {
				return false
			}

			n, err := strconv.Atoi(after)
			if err != nil || n <= 0 {
				return false
			}

			step = n
			rangePart = before
		}

		var start, end int

		if rangePart == "*" {
			start = min
			end = max
		} else if dash := strings.IndexByte(rangePart, '-'); dash > 0 {
			var ok bool

			start, ok = parseValue(rangePart[:dash], names)
			if !ok {
				return false
			}

			end, ok = parseValue(rangePart[dash+1:], names)
			if !ok {
				return false
			}
		} else {
			var ok bool

			start, ok = parseValue(rangePart, names)
			if !ok {
				return false
			}

			// "5/15" means from 5 to max, every 15.
			if strings.Contains(part, "/") {
				end = max
			} else {
				end = start
			}
		}

		if start < min || end > max || start > end {
			return false
		}

		for v := start; v <= end; v += step {
			target[v] = true
		}
	}

	return true
}

func parseValue(text string, names []string) (int, bool) {
	if value, err := strconv.Atoi(text); err == nil {
		return value, true
	}

	for i, name := range names {
		if strings.EqualFold(name, text) {
			// Month names are 1-based.
			// Weekday names are 0-based.
			if len(names) == 12 {
				return i + 1, true
			}
			return i, true
		}
	}

	return 0, false
}
