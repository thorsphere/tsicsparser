// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import packages for building calendar inputs and checking conversion results.
import (
	"strconv" // Import strconv to build ordinals at the platform's integer limit.
	"strings" // Import strings to build in-memory calendar input.
	"testing" // Import testing to register tests and report failures.
	"time"    // Import time to build and compare test dates.

	"github.com/thorsphere/tserr"       // Import tserr to report assertion failures.
	"github.com/thorsphere/tsicsparser" // Import tsicsparser to exercise conversion and parsing.
)

// TestParseWeekday checks that two-letter weekday codes are case insensitive.
func TestParseWeekday(t *testing.T) {
	// Define a test case for each weekday.
	tests := []struct {
		input string       // The weekday abbreviation to parse.
		want  time.Weekday // The weekday represented by input.
	}{
		{"SU", time.Sunday},
		{"MO", time.Monday},
		{"TU", time.Tuesday},
		{"WE", time.Wednesday},
		{"TH", time.Thursday},
		{"FR", time.Friday},
		{"sa", time.Saturday},
	}
	// Loop through the tests and check if the weekday matches the expected weekday.
	for _, tt := range tests {
		// Parse the weekday from the input string.
		wd, err := tsicsparser.ParseWeekday(tt.input)
		// Check if there is an error parsing the weekday.
		if err != nil {
			// Stop before comparing a failed parse.
			t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseWeekday(" + tt.input + ")", Err: err}))
		}
		// Check if the weekday matches the expected weekday.
		if wd != tt.want {
			// Report the weekday mismatch.
			t.Error(tserr.EqualInt(&tserr.EqualIntArgs{Var: "weekday", Want: int64(tt.want), Actual: int64(wd)}))
		}
	}
}

// TestParseWeekdayErr checks that an unrecognized weekday is rejected.
func TestParseWeekdayErr(t *testing.T) {
	// Check if the function returns an error for an invalid weekday.
	_, err := tsicsparser.ParseWeekday("invalid")
	// Check if the error is not nil.
	if err == nil {
		// Report the invalid abbreviation that was accepted.
		t.Error(tserr.NilFailed("ParseWeekday"))
	}
}

// TestParseByDay checks signed ordinals, case-insensitive weekdays, and missing ordinals.
func TestParseByDay(t *testing.T) {
	// Define a test case for each weekday.
	tests := []struct {
		input string       // The BYDAY value to parse.
		or    int          // The expected ordinal, or zero if absent.
		wd    time.Weekday // The expected weekday.
	}{
		{"-1MO", -1, time.Monday},
		{"1TU", 1, time.Tuesday},
		{"-2WE", -2, time.Wednesday},
		{"2TH", 2, time.Thursday},
		{"-3FR", -3, time.Friday},
		{"+3sa", 3, time.Saturday},
		{"MO", 0, time.Monday},
	}
	// Loop through the tests and check if the ordinal and weekday match the expected values.
	for _, tt := range tests {
		// Parse the weekday from the input string.
		ordinal, weekday, err := tsicsparser.ParseByDay(tt.input)
		// Check if there is an error parsing the weekday.
		if err != nil {
			// Stop before comparing a failed parse.
			t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseByDay(" + tt.input + ")", Err: err}))
		}
		// Check if the ordinal matches the expected ordinal.
		if ordinal != tt.or {
			// Report the ordinal mismatch.
			t.Error(tserr.EqualInt(&tserr.EqualIntArgs{Var: "ordinal", Want: int64(tt.or), Actual: int64(ordinal)}))
		}
		// Check if the weekday matches the expected weekday.
		if weekday != tt.wd {
			// Report the weekday mismatch.
			t.Error(tserr.EqualInt(&tserr.EqualIntArgs{Var: "weekday", Want: int64(tt.wd), Actual: int64(weekday)}))
		}
	}
}

// TestParseByDayErr checks that malformed ordinal or weekday strings are rejected.
func TestParseByDayErr(t *testing.T) {
	// Define a test case for each invalid weekday.
	tests := []struct {
		input string // The malformed BYDAY value to reject.
	}{
		{"-1INVALID"},
		{"1IN"},
		{"iMO"},
		{"M"},
	}
	// Loop through the tests and check if the function returns an error.
	for _, tt := range tests {
		// Parse the weekday from the input string.
		_, _, err := tsicsparser.ParseByDay(tt.input)
		// Check if there is an error parsing the weekday.
		if err == nil {
			// Identify the malformed pattern that was accepted.
			t.Error(tserr.NilFailed("ParseByDay(" + tt.input + ")"))
		}
	}
}

// TestNthWeekday checks ordinal weekdays from both ends of the month.
func TestNthWeekday(t *testing.T) {
	// Define a test case for each weekday.
	tests := []struct {
		year  int        // The requested calendar year.
		month time.Month // The requested calendar month.
		byDay string     // The ordinal weekday pattern to resolve.
		want  int        // The expected day of month.
	}{
		{1984, time.June, "2SU", 10},
		{1984, time.June, "-2SU", 17},
		{2024, time.February, "5TH", 29},
		{2024, time.February, "-5TH", 1},
		{2024, time.December, "-1TU", 31},
	}
	// Loop through the tests and check if the weekday matches the expected weekday.
	for _, tt := range tests {
		// Resolve the requested ordinal weekday.
		day, err := tsicsparser.NthWeekday(tt.year, tt.month, tt.byDay)
		// Check if there is an error parsing the weekday.
		if err != nil {
			// Stop before comparing a failed calculation.
			t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "NthWeekday(" + tt.byDay + ")", Err: err}))
		}
		// Compare the resolved day of month.
		if day != tt.want {
			// Identify the pattern and date that resolved incorrectly.
			t.Errorf("NthWeekday(%d, %s, %q) = %d, want %d", tt.year, tt.month, tt.byDay, day, tt.want)
		}
	}
}

// TestNthWeekdayErr checks that impossible dates and ordinals are rejected.
func TestNthWeekdayErr(t *testing.T) {
	// Build an ordinal whose unchecked week multiplication wraps to a small number.
	wrappedOrdinal := strconv.Itoa(int(^uint(0)/7) + 2)
	// Define a test case for each invalid weekday.
	tests := []struct {
		year  int        // The requested calendar year.
		month time.Month // The requested month, which may be invalid.
		byDay string     // The weekday pattern to reject.
	}{
		{1984, time.June, "-1INVALID"},
		{1984, time.June, "1IN"},
		{1984, time.June, "iMO"},
		{1984, time.June, "MO"},
		{1984, time.June, "0MO"},
		{1984, time.June, "5MO"},
		{1984, time.June, "-5MO"},
		{1984, time.June, "6MO"},
		{1984, time.June, "-6MO"},
		{1984, time.June, wrappedOrdinal + "MO"},
		{1984, time.June, "-" + wrappedOrdinal + "MO"},
		{1984, 0, "1MO"},
		{1984, 13, "-1MO"},
	}
	// Loop through the tests and check if the function returns an error.
	for _, tt := range tests {
		// Parse the weekday from the input string.
		_, err := tsicsparser.NthWeekday(tt.year, tt.month, tt.byDay)
		// Check if there is an error parsing the weekday.
		if err == nil {
			// Identify the invalid month or weekday pattern that was accepted.
			t.Error(tserr.NilFailed("NthWeekday(" + strconv.Itoa(int(tt.month)) + ", " + tt.byDay + ")"))
		}
	}
}

// TestTransitionTime checks transition dates and time-of-day precision for fixed and yearly rules.
func TestTransitionTime(t *testing.T) {
	// Use a distinct location and fractional time to test verbatim DTSTART returns.
	fixedStart := time.Date(2007, time.March, 11, 2, 0, 0, 500_000_000, time.FixedZone("test offset", 3600))
	// Define a set of test cases covering both recurring (RRULE-based) and
	// fixed (DTSTART-only) timezone transitions.
	tests := []struct {
		name string                   // The behavior under test.
		rule tsicsparser.TimezoneRule // The observance to evaluate.
		year int                      // The year in which to resolve the transition.
		want time.Time                // The expected wall-clock transition.
	}{
		{
			// US Eastern: daylight saving begins on the 2nd Sunday of March at 02:00.
			// In 2024, the 2nd Sunday of March is March 10.
			name: "recurring daylight US-Eastern 2024",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Daylight,
				DTStart: time.Date(0, time.March, 10, 2, 0, 0, 0, time.UTC),
				RRule: &tsicsparser.RRule{
					Freq:    "YEARLY",
					ByMonth: int(time.March),
					ByDay:   "2SU",
				},
			},
			year: 2024,
			want: time.Date(2024, time.March, 10, 2, 0, 0, 0, time.UTC),
		},
		{
			// US Eastern: daylight saving begins on the 2nd Sunday of March at 02:00.
			// In 2024, the 2nd Sunday of March is March 10.
			// The RRULE's ByMonth is missing (0), so the function falls back to DTStart's month (March).
			name: "recurring daylight US-Eastern 2024 fallback when ByMonth is 0",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Daylight,
				DTStart: time.Date(0, time.March, 10, 2, 0, 0, 0, time.UTC),
				RRule: &tsicsparser.RRule{
					Freq:    "YEARLY",
					ByMonth: 0,
					ByDay:   "2SU",
				},
			},
			year: 2024,
			want: time.Date(2024, time.March, 10, 2, 0, 0, 0, time.UTC),
		},
		{
			// US Eastern: daylight saving begins on the 2nd Sunday of March at 02:00.
			// In 2025, the 2nd Sunday of March is March 9.
			name: "recurring daylight US-Eastern 2025",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Daylight,
				DTStart: time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
				RRule: &tsicsparser.RRule{
					Freq:    "YEARLY",
					ByMonth: int(time.March),
					ByDay:   "2SU",
				},
			},
			year: 2025,
			want: time.Date(2025, time.March, 9, 2, 0, 0, 0, time.UTC),
		},
		{
			// US Eastern: standard time begins on the 1st Sunday of November at 02:00.
			// In 2024, the 1st Sunday of November is November 3.
			name: "recurring standard US-Eastern 2024",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Standard,
				DTStart: time.Date(0, time.November, 3, 2, 0, 0, 0, time.UTC),
				RRule: &tsicsparser.RRule{
					Freq:    "YEARLY",
					ByMonth: int(time.November),
					ByDay:   "1SU",
				},
			},
			year: 2024,
			want: time.Date(2024, time.November, 3, 2, 0, 0, 0, time.UTC),
		},
		{
			// Last Sunday of October at 03:00.
			// In 2024, the last Sunday of October is October 27.
			name: "recurring last Sunday October 2024",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Daylight,
				DTStart: time.Date(0, time.October, 27, 3, 0, 0, 0, time.UTC),
				RRule: &tsicsparser.RRule{
					Freq:    "YEARLY",
					ByMonth: int(time.October),
					ByDay:   "-1SU",
				},
			},
			year: 2024,
			want: time.Date(2024, time.October, 27, 3, 0, 0, 0, time.UTC),
		},
		{
			// A rule without RRULE uses the DTSTART month and day in the requested year.
			name: "fixed transition without RRule",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Standard,
				DTStart: fixedStart,
			},
			year: 2024,
			want: time.Date(2024, time.March, 11, 2, 0, 0, 500_000_000, time.UTC),
		},
		{
			// Fast path: a fixed (non-recurring) rule where the requested year
			// matches DTStart's year. transitionTime must return DTStart verbatim
			// without going through the time.Date reconstruction, preserving the
			// exact nanosecond and location of DTStart.
			name: "fixed transition fast path when year matches DTStart year",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Standard,
				DTStart: fixedStart,
			},
			year: 2007,
			want: fixedStart,
		},
		{
			// Only the date should change; the full time of day comes from DTSTART.
			name: "time of day preserved from DTSTART",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Daylight,
				DTStart: time.Date(0, time.March, 25, 1, 30, 45, 123_000_000, time.UTC),
				RRule: &tsicsparser.RRule{
					Freq:    "YEARLY",
					ByMonth: int(time.March),
					ByDay:   "4SU",
				},
			},
			year: 2030,
			want: time.Date(2030, time.March, 24, 1, 30, 45, 123_000_000, time.UTC),
		},
	}
	// Run each test case as a subtest for clearer failure attribution.
	for _, tt := range tests {
		// Run this transition case independently.
		t.Run(tt.name, func(t *testing.T) {
			// Compute the transition time for the given rule and year.
			got, err := tsicsparser.TransitionTime(tt.rule, tt.year)
			// Fail immediately if an unexpected error is returned.
			if err != nil {
				// Report why the transition failed to resolve.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "transitionTime", Err: err}))
			}
			// Compare the exact time, including its location and fractional second.
			if got != tt.want {
				// Report both values with full precision and location names.
				t.Errorf("transitionTime(year=%d) = %s (%s), want %s (%s)",
					tt.year, got.Format(time.RFC3339Nano), got.Location(), tt.want.Format(time.RFC3339Nano), tt.want.Location())
			}
		})
	}
}

// TestTransitionTimeErr checks that transitions without a date in the target year are rejected.
func TestTransitionTimeErr(t *testing.T) {
	// Define a set of test cases that should all return an error.
	tests := []struct {
		name string                   // The invalid transition case.
		rule tsicsparser.TimezoneRule // The observance to evaluate.
		year int                      // The year that has no matching date.
	}{
		{
			// Fixed transition on Feb 29 requested for a non-leap year (2025).
			// time.Date(2025, Feb, 29, ...) normalizes to Mar 1, so the
			// resulting month (March) != DTStart's month (February) and
			// transitionTime returns an InvalidFormat error.
			name: "fixed transition Feb 29 in non-leap year",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Standard,
				DTStart: time.Date(2004, time.February, 29, 2, 0, 0, 0, time.UTC),
			},
			year: 2025,
		},
		{
			name: "recurring fifth Thursday in a non-leap February",
			rule: tsicsparser.TimezoneRule{
				Type:    tsicsparser.Daylight,
				DTStart: time.Date(2024, time.February, 29, 2, 0, 0, 0, time.UTC),
				RRule:   &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.February), ByDay: "5TH"},
			},
			year: 2025,
		},
	}
	// Loop through the tests and verify that each one returns an error.
	for _, tt := range tests {
		// Run this invalid transition case independently.
		t.Run(tt.name, func(t *testing.T) {
			// Compute the transition time for the given rule and year.
			_, err := tsicsparser.TransitionTime(tt.rule, tt.year)
			// Verify that an error is returned for the invalid input.
			if err == nil {
				// Report the missing transition that was accepted.
				t.Error(tserr.NilFailed("transitionTime"))
			}
		})
	}
}

// TestConvertToUTC checks seasonal offsets, transition boundaries, and fixed offsets.
func TestConvertToUTC(t *testing.T) {
	// Define a set of test cases covering the full matrix of convertToUTC behavior.
	tests := []struct {
		name      string               // The offset selection case.
		localTime time.Time            // The local time stored as UTC wall-clock fields.
		tzid      string               // The timezone identifier referenced by the event.
		tz        tsicsparser.Timezone // The timezone whose rules determine the offset.
		want      time.Time            // The expected UTC instant.
	}{
		{
			// Northern Hemisphere: June 15 is between the March and November
			// transitions, so daylight time (UTC-4) is in effect.
			// 12:00 local → 16:00 UTC.
			name:      "northern hemisphere summer daylight",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.June, 15, 16, 0, 0, 0, time.UTC),
		},
		{
			// Northern Hemisphere: January 15 is before the spring transition.
			// Standard (UTC-5) is in effect. 12:00 local → 17:00 UTC.
			name:      "northern hemisphere winter standard",
			localTime: time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.January, 15, 17, 0, 0, 0, time.UTC),
		},
		{
			// Northern Hemisphere: on the boundary date Nov 2 2025 at 01:30 local
			// — before the 02:00 transition that ends DST. Daylight (UTC-4) still active.
			// 01:30 local → 05:30 UTC.
			name:      "northern hemisphere before fall transition",
			localTime: time.Date(2025, time.November, 2, 1, 30, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.November, 2, 5, 30, 0, 0, time.UTC),
		},
		{
			// Northern Hemisphere: on Nov 2 2025 at 03:00 local — after the 02:00 transition.
			// Standard (UTC-5) is now in effect. 03:00 local → 08:00 UTC.
			name:      "northern hemisphere after fall transition",
			localTime: time.Date(2025, time.November, 2, 3, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.November, 2, 8, 0, 0, 0, time.UTC),
		},
		{
			// Northern Hemisphere: on Nov 2 2025 at 02:00 local — at the 02:00 transition.
			// Standard (UTC-5) is now in effect. 02:00 local → 07:00 UTC.
			name:      "northern hemisphere at fall transition",
			localTime: time.Date(2025, time.November, 2, 2, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.November, 2, 7, 0, 0, 0, time.UTC),
		},
		{
			// The spring-forward gap starts at 02:00, so use the old UTC-5 offset.
			name:      "northern hemisphere at start of spring gap",
			localTime: time.Date(2025, time.March, 9, 2, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.March, 9, 7, 0, 0, 0, time.UTC),
		},
		{
			// Southern Hemisphere: Sydney. Daylight starts in October, standard in April.
			// Jan 15 2025 is in the middle of daylight (UTC+11). 12:00 local → 01:00 UTC.
			name:      "southern hemisphere summer daylight",
			localTime: time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "Australia/Sydney",
			tz: tsicsparser.Timezone{
				TZID: "Australia/Sydney",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: 10 * 3600,
						TZOffsetTo:   11 * 3600,
						DTStart:      time.Date(0, time.October, 6, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.October), ByDay: "1SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: 11 * 3600,
						TZOffsetTo:   10 * 3600,
						DTStart:      time.Date(0, time.April, 6, 3, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.April), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.January, 15, 1, 0, 0, 0, time.UTC),
		},
		{
			// Southern Hemisphere: July 15 2025 — between the April standard transition and
			// the October daylight transition.
			// Standard (UTC+10) is in effect. 12:00 local → 02:00 UTC.
			name:      "southern hemisphere winter standard",
			localTime: time.Date(2025, time.July, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "Australia/Sydney",
			tz: tsicsparser.Timezone{
				TZID: "Australia/Sydney",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: 10 * 3600,
						TZOffsetTo:   11 * 3600,
						DTStart:      time.Date(0, time.October, 6, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.October), ByDay: "1SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: 11 * 3600,
						TZOffsetTo:   10 * 3600,
						DTStart:      time.Date(0, time.April, 6, 3, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.April), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.July, 15, 2, 0, 0, 0, time.UTC),
		},
		{
			// Southern Hemisphere: October 5 2025 is the first Sunday in October.
			// The gap starts at 02:00, so use the old UTC+10 offset.
			name:      "southern hemisphere at start of spring gap",
			localTime: time.Date(2025, time.October, 5, 2, 0, 0, 0, time.UTC),
			tzid:      "Australia/Sydney",
			tz: tsicsparser.Timezone{
				TZID: "Australia/Sydney",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: 10 * 3600,
						TZOffsetTo:   11 * 3600,
						DTStart:      time.Date(0, time.October, 6, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.October), ByDay: "1SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: 11 * 3600,
						TZOffsetTo:   10 * 3600,
						DTStart:      time.Date(0, time.April, 6, 3, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.April), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.October, 4, 16, 0, 0, 0, time.UTC),
		},
		{
			// Southern Hemisphere: April 6 2025 — at the April standard transition (SH fall back).
			// At exactly the transition, standard (UTC+10) is in effect. 03:00 local → 17:00 UTC.
			name:      "southern hemisphere at fall transition",
			localTime: time.Date(2025, time.April, 6, 3, 0, 0, 0, time.UTC),
			tzid:      "Australia/Sydney",
			tz: tsicsparser.Timezone{
				TZID: "Australia/Sydney",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: 10 * 3600,
						TZOffsetTo:   11 * 3600,
						DTStart:      time.Date(0, time.October, 6, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.October), ByDay: "1SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: 11 * 3600,
						TZOffsetTo:   10 * 3600,
						DTStart:      time.Date(0, time.April, 6, 3, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.April), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.April, 5, 17, 0, 0, 0, time.UTC),
		},
		{
			// Single-rule timezone (Standard only, no DST). UTC+0 no transitions.
			// 12:00 local → 12:00 UTC.
			name:      "standard-only no DST",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "UTC",
			tz: tsicsparser.Timezone{
				TZID: "UTC",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:       tsicsparser.Standard,
						TZOffsetTo: 0,
						DTStart:    time.Date(0, time.January, 1, 0, 0, 0, 0, time.UTC),
					},
				},
			},
			want: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
		},
		{
			// Single-rule timezone (Daylight only). The TZOffsetTo is applied directly.
			// Represents a fixed-UTC+5:30 zone (e.g., legacy India without a STANDARD rule).
			// 12:00 local → 06:30 UTC.
			name:      "daylight-only no standard rule",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "Custom-IST",
			tz: tsicsparser.Timezone{
				TZID: "Custom-IST",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:       tsicsparser.Daylight,
						TZOffsetTo: 5*3600 + 30*60,
						DTStart:    time.Date(0, time.January, 1, 0, 0, 0, 0, time.UTC),
					},
				},
			},
			want: time.Date(2025, time.June, 15, 6, 30, 0, 0, time.UTC),
		},
		{
			// A positive TZOffsetTo places this timezone east of UTC.
			// Berlin standard is UTC+1, so 12:00 local → 11:00 UTC.
			name:      "positive offset standard-only Europe/Berlin winter",
			localTime: time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "Europe/Berlin",
			tz: tsicsparser.Timezone{
				TZID: "Europe/Berlin",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:       tsicsparser.Standard,
						TZOffsetTo: 1 * 3600,
						DTStart:    time.Date(0, time.January, 1, 0, 0, 0, 0, time.UTC),
					},
				},
			},
			want: time.Date(2025, time.January, 15, 11, 0, 0, 0, time.UTC),
		},
		{
			// 02:30 is inside the spring-forward gap and uses the old UTC-5 offset.
			name:      "northern hemisphere inside spring gap",
			localTime: time.Date(2025, time.March, 9, 2, 30, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
					},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
					},
				},
			},
			want: time.Date(2025, time.March, 9, 7, 30, 0, 0, time.UTC),
		},
		{
			// The last rule of each type wins, and daylight wins when the dates coincide.
			name:      "coincident transitions use the last daylight rule",
			localTime: time.Date(2025, time.March, 9, 2, 30, 0, 0, time.UTC),
			tzid:      "Coincident",
			tz: tsicsparser.Timezone{
				TZID: "Coincident",
				Rules: []tsicsparser.TimezoneRule{
					{Type: tsicsparser.Standard, TZOffsetTo: -6 * 3600},
					{Type: tsicsparser.Daylight, TZOffsetTo: -5 * 3600},
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(2025, time.March, 9, 2, 0, 0, 0, time.UTC),
					},
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(2025, time.March, 9, 2, 0, 0, 0, time.UTC),
					},
				},
			},
			want: time.Date(2025, time.March, 9, 6, 30, 0, 0, time.UTC),
		},
	}
	// Run each test case as a subtest for clearer failure attribution.
	for _, tt := range tests {
		// Run this conversion case independently.
		t.Run(tt.name, func(t *testing.T) {
			// Convert the local time to UTC using the given timezone.
			got, err := tsicsparser.ConvertToUTC(tt.localTime, tt.tzid, tt.tz)
			// Fail immediately if an unexpected error is returned.
			if err != nil {
				// Report the failed conversion.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "convertToUTC", Err: err}))
			}
			// Check the instant and require the returned location to be UTC.
			if got != tt.want {
				// Report the exact times, including their locations if they differ.
				t.Errorf("convertToUTC(%v, %q) = %v, want %v", tt.localTime, tt.tzid, got, tt.want)
			}
		})
	}
}

// TestConvertToUTCNonHourGap checks a 30-minute advance into the next local year.
func TestConvertToUTCNonHourGap(t *testing.T) {
	// Put the forward jump in STANDARD to ensure the offset change, not the observance type, controls the gap.
	tz := tsicsparser.Timezone{
		TZID: "HalfHour",
		Rules: []tsicsparser.TimezoneRule{
			{
				Type:         tsicsparser.Standard,
				TZOffsetFrom: 10*3600 + 30*60,
				TZOffsetTo:   11 * 3600,
				DTStart:      time.Date(2025, time.December, 31, 23, 45, 0, 0, time.UTC),
				RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.December), ByDay: "5WE"},
			},
			{
				Type:         tsicsparser.Daylight,
				TZOffsetFrom: 11 * 3600,
				TZOffsetTo:   10*3600 + 30*60,
				DTStart:      time.Date(2025, time.June, 1, 2, 0, 0, 0, time.UTC),
				RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.June), ByDay: "1SU"},
			},
		},
	}
	// Check the wall-clock gap [December 31 23:45, January 1 00:15).
	tests := []struct {
		name  string    // The local time's relation to the gap.
		local time.Time // The input wall time, stored in UTC.
		want  time.Time // The expected UTC instant.
	}{
		{"before gap", time.Date(2025, time.December, 31, 23, 44, 59, 0, time.UTC), time.Date(2025, time.December, 31, 13, 14, 59, 0, time.UTC)},
		{"gap start", time.Date(2025, time.December, 31, 23, 45, 0, 0, time.UTC), time.Date(2025, time.December, 31, 13, 15, 0, 0, time.UTC)},
		{"inside gap in next year", time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, time.December, 31, 13, 30, 0, 0, time.UTC)},
		{"gap end in next year", time.Date(2026, time.January, 1, 0, 15, 0, 0, time.UTC), time.Date(2025, time.December, 31, 13, 15, 0, 0, time.UTC)},
		{"previous year without an occurrence", time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, time.December, 31, 13, 0, 0, 0, time.UTC)},
	}
	// Exercise each boundary independently.
	for _, tt := range tests {
		// Run the conversion for this wall time.
		t.Run(tt.name, func(t *testing.T) {
			// Convert the supplied local time using the paired observances.
			got, err := tsicsparser.ConvertToUTC(tt.local, tz.TZID, tz)
			// Stop if the conversion failed.
			if err != nil {
				// Report why the conversion failed.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "convertToUTC", Err: err}))
			}
			// Check that the offset follows the exact 30-minute gap.
			if got != tt.want {
				// Report the incorrect UTC instant.
				t.Errorf("convertToUTC(%v) = %v, want %v", tt.local, got, tt.want)
			}
		})
	}
}

// TestConvertToUTCErr checks rejection of invalid identifiers, offsets, and observances.
func TestConvertToUTCErr(t *testing.T) {
	// Define a reusable "valid" US-Eastern ruleset for the BYDAY-error case.
	validRules := []tsicsparser.TimezoneRule{
		{
			Type:         tsicsparser.Daylight,
			TZOffsetFrom: -5 * 3600,
			TZOffsetTo:   -4 * 3600,
			DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
			RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
		},
		{
			Type:         tsicsparser.Standard,
			TZOffsetFrom: -4 * 3600,
			TZOffsetTo:   -5 * 3600,
			DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
			RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
		},
	}
	// Define reusable "invalid" US-Eastern rulesets for the Offset-error case.
	invalidRules1 := []tsicsparser.TimezoneRule{
		{
			Type:         tsicsparser.Daylight,
			TZOffsetFrom: -5 * 3600,
			TZOffsetTo:   -4 * 3600,
			DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
			RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
		},
		{
			Type:         tsicsparser.Standard,
			TZOffsetFrom: -5 * 3600, // <-- mismatch
			TZOffsetTo:   -5 * 3600,
			DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
			RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
		},
	}
	invalidRules2 := []tsicsparser.TimezoneRule{
		{
			Type:         tsicsparser.Daylight,
			TZOffsetFrom: -5 * 3600,
			TZOffsetTo:   -4 * 3600,
			DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
			RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
		},
		{
			Type:         tsicsparser.Standard,
			TZOffsetFrom: -4 * 3600,
			TZOffsetTo:   -4 * 3600, // <-- mismatch
			DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
			RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
		},
	}

	// Define a set of test cases that should all return an error.
	tests := []struct {
		name      string               // The invalid conversion case.
		localTime time.Time            // The local event time to convert.
		tzid      string               // The requested, possibly invalid timezone identifier.
		tz        tsicsparser.Timezone // The timezone definition to evaluate.
	}{
		{
			name:      "empty TZID",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "",
			tz: tsicsparser.Timezone{
				TZID:  "US-Eastern",
				Rules: validRules,
			},
		},
		{
			name:      "TZID mismatch",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "Europe/London",
			tz: tsicsparser.Timezone{
				TZID:  "US-Eastern",
				Rules: validRules,
			},
		},
		{
			name:      "Offset mismatch 1",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID:  "US-Eastern",
				Rules: invalidRules1,
			},
		},
		{
			name:      "Offset mismatch 2",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID:  "US-Eastern",
				Rules: invalidRules2,
			},
		},
		{
			name:      "no rules",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "Empty",
			tz: tsicsparser.Timezone{
				TZID:  "Empty",
				Rules: nil,
			},
		},
		{
			name:      "no daylight and no standard",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "Weird",
			tz: tsicsparser.Timezone{
				TZID: "Weird",
				Rules: []tsicsparser.TimezoneRule{
					// A rule with an unrecognized type — neither Daylight nor Standard.
					{Type: tsicsparser.RuleType(99)},
				},
			},
		},
		{
			name:      "invalid BYDAY in daylight RRULE",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					{
						Type:         tsicsparser.Daylight,
						TZOffsetFrom: -5 * 3600,
						TZOffsetTo:   -4 * 3600,
						DTStart:      time.Date(0, time.March, 9, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "INVALID"},
					},
					validRules[1],
				},
			},
		},
		{
			name:      "invalid BYDAY in standard RRULE",
			localTime: time.Date(2025, time.June, 15, 12, 0, 0, 0, time.UTC),
			tzid:      "US-Eastern",
			tz: tsicsparser.Timezone{
				TZID: "US-Eastern",
				Rules: []tsicsparser.TimezoneRule{
					validRules[0],
					{
						Type:         tsicsparser.Standard,
						TZOffsetFrom: -4 * 3600,
						TZOffsetTo:   -5 * 3600,
						DTStart:      time.Date(0, time.November, 2, 2, 0, 0, 0, time.UTC),
						RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "INVALID"},
					},
				},
			},
		},
	}
	// Loop through the tests and verify that each one returns an error.
	for _, tt := range tests {
		// Run this invalid conversion case independently.
		t.Run(tt.name, func(t *testing.T) {
			// Attempt to convert the local time to UTC.
			_, err := tsicsparser.ConvertToUTC(tt.localTime, tt.tzid, tt.tz)
			// Verify that an error is returned for the invalid input.
			if err == nil {
				// Report the invalid timezone that was accepted.
				t.Error(tserr.NilFailed("convertToUTC"))
			}
		})
	}
}

// TestParseFractionalTransition checks UTC conversion at both ends of a fractional forward gap.
func TestParseFractionalTransition(t *testing.T) {
	// Use a fractional second, which the parser accepts even though RFC 5545 omits that syntax.
	const calendar = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\n" +
		"BEGIN:VTIMEZONE\nTZID:Example\n" +
		"BEGIN:DAYLIGHT\nDTSTART:20240310T020000.500\nTZOFFSETFROM:-0500\nTZOFFSETTO:-0400\n" +
		"RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=2SU\nEND:DAYLIGHT\n" +
		"BEGIN:STANDARD\nDTSTART:20241103T020000\nTZOFFSETFROM:-0400\nTZOFFSETTO:-0500\n" +
		"RRULE:FREQ=YEARLY;BYMONTH=11;BYDAY=1SU\nEND:STANDARD\nEND:VTIMEZONE\n"
	// Check that the old offset applies from the gap start up to but not including its end.
	tests := []struct {
		name  string    // The local time's relation to the transition.
		local string    // The event DTSTART in the embedded timezone.
		want  time.Time // The expected UTC instant.
	}{
		{"before gap", "20250309T020000.499", time.Date(2025, time.March, 9, 7, 0, 0, 499_000_000, time.UTC)},
		{"gap start", "20250309T020000.500", time.Date(2025, time.March, 9, 7, 0, 0, 500_000_000, time.UTC)},
		{"just inside gap end", "20250309T030000.499", time.Date(2025, time.March, 9, 8, 0, 0, 499_000_000, time.UTC)},
		{"gap end", "20250309T030000.500", time.Date(2025, time.March, 9, 7, 0, 0, 500_000_000, time.UTC)},
		{"after gap", "20250309T030000.501", time.Date(2025, time.March, 9, 7, 0, 0, 501_000_000, time.UTC)},
	}
	// Exercise the public parser for each local time.
	for _, tt := range tests {
		// Run this boundary case independently.
		t.Run(tt.name, func(t *testing.T) {
			// Add an event referring to the calendar's embedded timezone.
			input := calendar + "BEGIN:VEVENT\nUID:fractional\nDTSTAMP:20250101T000000Z\n" +
				"DTSTART;TZID=Example:" + tt.local + "\nEND:VEVENT\nEND:VCALENDAR\n"
			// Parse the complete calendar without accessing the host timezone database.
			cal, err := tsicsparser.Parse(strings.NewReader(input), t.Name())
			// Stop if parsing failed.
			if err != nil {
				// Report the parser error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Require one event before examining its start time.
			if len(cal.Events) != 1 {
				// Report the unexpected event count.
				t.Fatalf("got %d events, want 1", len(cal.Events))
			}
			// Check the parsed UTC instant at full precision.
			if got := cal.Events[0].Start; got != tt.want {
				// Report the expected and actual UTC instants.
				t.Errorf("Start for %s = %v, want %v", tt.local, got, tt.want)
			}
		})
	}
}
