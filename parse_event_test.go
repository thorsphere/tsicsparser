// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import the necessary packages for testing, error handling, and string manipulation.
import (
	"errors"  // For error handling.
	"strings" // For string manipulation.
	"testing" // For writing test cases.
	"time"    // For time operations.

	"github.com/thorsphere/tserr"       // For error handling.
	"github.com/thorsphere/tsfio"       // For file handling utilities.
	"github.com/thorsphere/tsicsparser" // For testing the tsicsparser package.
)

// TestParseEvent tests the ParseEvent function by reading a sample ICS file
// containing events and comparing the output against a golden file.
// It ensures that the parser correctly extracts event data and produces the expected output.
func TestParseEvent(t *testing.T) {
	// Define the path to the ICS file that will be used for testing.
	fn := "testdata/cal.ics"
	// Open the ICS file for reading using the tsfio package, which provides file handling utilities.
	f, e := tsfio.OpenFile(tsfio.Filename(fn))
	// If there is an error opening the file, we report it and stop the test.
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: fn, Err: e}))
	}
	// Close the fixture even if parsing or golden comparison fails.
	t.Cleanup(func() {
		// Report any failure to close the fixture.
		if err := f.Close(); err != nil {
			// Keep the filename in the diagnostic.
			t.Error(tserr.Op(&tserr.OpArgs{Op: "Close", Fn: fn, Err: err}))
		}
	})
	// Create a new ICSScanner to read from the opened file.
	s := tsicsparser.NewICSScanner(f, fn)
	// Use variables to hold the parsed event information.
	var tzs tsicsparser.Timezones
	var ev tsicsparser.Event
	var sb strings.Builder
	// Use a variable to hold any error that occurs during parsing.
	var err error
	// Scan through the ICS file to find the "BEGIN:VTIMEZONE" line
	// and parse the timezone information.
	for s.Scan() {
		// Read the current line from the scanner.
		line := s.Text()
		// Switch on the current line to determine what to do.
		switch line {
		// If we find the "BEGIN:VTIMEZONE" line, we call the ParseTimezone function
		case "BEGIN:VTIMEZONE":
			// If we find the "BEGIN:VTIMEZONE" line, we call the ParseTimezone function
			tz, err := tsicsparser.ParseTimezone(s)
			// If there is an error parsing the timezone, we report it and stop the test.
			if err != nil {
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseTimezone", Fn: fn, Err: err}))
			}
			// Collect every VTIMEZONE so events can resolve their TZID.
			tzs = append(tzs, tz)
			// Write the parsed timezone to the output buffer.
			sb.WriteString(tz.String())
		case "BEGIN:VEVENT":
			// If we find the "BEGIN:VEVENT" line, we call the ParseEvent function
			ev, err = tsicsparser.ParseEvent(s, tzs)
			// If there is an error parsing the event, we report it and stop the test.
			if err != nil {
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseEvent", Fn: fn, Err: err}))
			}
			// Write the parsed event to the output buffer.
			sb.WriteString(ev.String())
		default:
			// If we find any other line, we skip it.
		}
	}
	// Check for any errors that occurred during scanning and report them.
	if err := s.Err(); err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "Scan", Fn: fn, Err: err}))
	}
	// Compare the parsed events and timezones with the golden file.
	if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "event", Data: sb.String()}); err != nil {
		// Report any comparison failure.
		t.Fatal(err)
	}
}

// TestParseEventProperties checks that Parse preserves year-one times and reads supported properties with parameters.
func TestParseEventProperties(t *testing.T) {
	// Reuse the calendar envelope for each event so both parsing passes are exercised.
	const header = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\nBEGIN:VEVENT\n"
	// Use the hour before Go's zero time to construct valid events ending at zero.
	beforeZero := time.Date(0, time.December, 31, 23, 0, 0, 0, time.UTC)
	// Use an ordinary start for testing that well-formed parameters do not hide property values.
	ordinaryStart := time.Date(2025, time.January, 1, 12, 0, 0, 0, time.UTC)
	// Verify explicit and computed ends separately from default ends.
	tests := []struct {
		name string            // The scenario under test.
		body string            // The event properties in fixture order.
		want tsicsparser.Event // The expected event after both parsing passes.
	}{
		{
			name: "zero DATE-TIME start defaults to same instant",
			body: "DTSTART:00010101T000000Z\n",
		},
		{
			name: "zero DATE start defaults to next midnight",
			body: "DTSTART;VALUE=DATE:00010101\n",
			want: tsicsparser.Event{AllDay: true, End: time.Date(1, time.January, 2, 0, 0, 0, 0, time.UTC)},
		},
		{
			name: "duration before zero start",
			body: "DURATION:PT1H\nDTSTART:00010101T000000Z\n",
			want: tsicsparser.Event{End: time.Date(1, time.January, 1, 1, 0, 0, 0, time.UTC)},
		},
		{
			name: "explicit zero end before DTSTART",
			body: "DTEND:00010101T000000Z\nDTSTART:00001231T230000Z\n",
			want: tsicsparser.Event{Start: beforeZero},
		},
		{
			name: "computed zero end after DTSTART",
			body: "DTSTART:00001231T230000Z\nDURATION:PT1H\n",
			want: tsicsparser.Event{Start: beforeZero},
		},
		{
			name: "explicitly positive duration",
			body: "DTSTART:20250101T120000Z\nDURATION:+PT1S\n",
			want: tsicsparser.Event{Start: ordinaryStart, End: ordinaryStart.Add(time.Second)},
		},
		{
			name: "parameterized TEXT and RRULE values",
			body: "DTSTART:20250101T120000Z\n" +
				`UID;X-SOURCE=feed:event\,1` + "\n" +
				`SUMMARY;LANGUAGE=en:Rates\; Markets` + "\n" +
				`LOCATION;ALTREP="https://example.test/a;b":Washington\, DC` + "\n" +
				"RRULE;X-SOURCE=feed:FREQ=WEEKLY;BYDAY=WE,FR\n" +
				"DESCRIPTION;LANGUAGE=en:Ignored\n",
			want: tsicsparser.Event{
				Uid:      "event,1",
				Summary:  "Rates; Markets",
				Location: "Washington, DC",
				Start:    ordinaryStart,
				End:      ordinaryStart,
				RRule:    "FREQ=WEEKLY;BYDAY=WE,FR",
			},
		},
	}
	// Parse and check each fixture independently.
	for _, tt := range tests {
		// Isolate the failure to its event scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Parse through the public API rather than calling the event parser directly.
			cal, err := tsicsparser.Parse(strings.NewReader(header+tt.body+"END:VEVENT\nEND:VCALENDAR\n"), tt.name)
			// Fail if a valid event is rejected.
			if err != nil {
				// Report the parse error before accessing the calendar.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Require exactly one event before comparing its fields.
			if len(cal.Events) != 1 {
				// Report an unexpected count, including accidental recurrence expansion.
				t.Fatalf("got %d events; want 1", len(cal.Events))
			}
			// Compare the entire event, including the UTC representation of both times.
			if got := cal.Events[0]; got != tt.want {
				// Print the fields instead of using the event's human-readable table.
				t.Errorf("event = %#v; want %#v", got, tt.want)
			}
		})
	}
}

// TestParseDTValue tests the ParseDTValue function.
// It checks that the function correctly parses DTSTART/DTEND property values
// into UTC time.Time values, handling both UTC-suffixed (Zulu) datetimes and
// TZID-qualified local times that are converted to UTC via the calendar's
// timezone rules. It fails if the function returns an error or if the parsed
// time does not match the expected UTC value.
func TestParseDTValue(t *testing.T) {
	// Define a reusable US-Eastern timezone with DAYLIGHT and STANDARD rules
	// matching the testdata/cal.ics fixture, so that local-to-UTC
	// conversions exercise the same transition logic as the golden-file test.
	useEastern := tsicsparser.Timezone{
		TZID: "US-Eastern",
		Rules: []tsicsparser.TimezoneRule{
			{
				Type:         tsicsparser.Daylight,
				TZOffsetFrom: -5 * 3600,
				TZOffsetTo:   -4 * 3600,
				DTStart:      time.Date(2025, time.March, 9, 2, 0, 0, 0, time.UTC),
				RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
			},
			{
				Type:         tsicsparser.Standard,
				TZOffsetFrom: -4 * 3600,
				TZOffsetTo:   -5 * 3600,
				DTStart:      time.Date(2025, time.November, 2, 2, 0, 0, 0, time.UTC),
				RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
			},
		},
	}
	// Define a set of test cases for valid date-time values.
	tests := []struct {
		name   string
		value  string
		params map[string]string
		tzs    tsicsparser.Timezones
		prop   string
		want   time.Time
	}{
		{
			// UTC-suffixed (Zulu) datetime: no conversion needed.
			name:   "zulu datetime",
			value:  "20250101T120000Z",
			params: map[string]string{},
			tzs:    tsicsparser.Timezones{useEastern},
			prop:   "DTSTART",
			want:   time.Date(2025, time.January, 1, 12, 0, 0, 0, time.UTC),
		},
		{
			// TZID-qualified local time in winter (Standard/EST, UTC-5).
			// 10:00 EST → 15:00 UTC.
			name:   "TZID local time in standard period",
			value:  "20250102T100000",
			params: map[string]string{"TZID": "US-Eastern"},
			tzs:    tsicsparser.Timezones{useEastern},
			prop:   "DTSTART",
			want:   time.Date(2025, time.January, 2, 15, 0, 0, 0, time.UTC),
		},
		{
			// TZID-qualified local time in summer (Daylight/EDT, UTC-4).
			// 10:00 EDT → 14:00 UTC.
			name:   "TZID local time in daylight period",
			value:  "20250704T100000",
			params: map[string]string{"TZID": "US-Eastern"},
			tzs:    tsicsparser.Timezones{useEastern},
			prop:   "DTEND",
			want:   time.Date(2025, time.July, 4, 14, 0, 0, 0, time.UTC),
		},
	}
	// Run each test case as a subtest for clearer failure attribution.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse the date-time value into a UTC time.Time.
			got, err := tsicsparser.ParseDTValue(tt.value, tt.params, tt.tzs, tt.prop)
			// Fail immediately if an unexpected error is returned.
			if err != nil {
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseDTValue", Err: err}))
			}
			// Check that the parsed time matches the expected UTC value.
			if !got.Equal(tt.want) {
				t.Errorf("ParseDTValue(%q, %v) = %s, want %s",
					tt.value,
					tt.params,
					got.Format(time.RFC3339),
					tt.want.Format(time.RFC3339))
			}
		})
	}
}

// TestParseDTValueErr tests the ParseDTValue function.
// It checks that the function returns an error for malformed datetime values,
// floating times (no TZID and no Zulu suffix), and TZID mismatches. It fails
// if the function returns nil for any case.
func TestParseDTValueErr(t *testing.T) {
	// Reuse the same US-Eastern timezone as the success cases.
	useEastern := tsicsparser.Timezone{
		TZID: "US-Eastern",
		Rules: []tsicsparser.TimezoneRule{
			{
				Type:         tsicsparser.Daylight,
				TZOffsetFrom: -5 * 3600,
				TZOffsetTo:   -4 * 3600,
				DTStart:      time.Date(2025, time.March, 9, 2, 0, 0, 0, time.UTC),
				RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.March), ByDay: "2SU"},
			},
			{
				Type:         tsicsparser.Standard,
				TZOffsetFrom: -4 * 3600,
				TZOffsetTo:   -5 * 3600,
				DTStart:      time.Date(2025, time.November, 2, 2, 0, 0, 0, time.UTC),
				RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: int(time.November), ByDay: "1SU"},
			},
		},
	}
	// Define a set of test cases that should all return an error.
	tests := []struct {
		name   string
		value  string
		params map[string]string
		tzs    tsicsparser.Timezones
		prop   string
	}{
		{
			// Malformed datetime string that cannot be parsed by parseICSDateTime.
			name:   "invalid datetime format",
			value:  "not-a-date",
			params: map[string]string{},
			tzs:    tsicsparser.Timezones{useEastern},
			prop:   "DTSTART",
		},
		{
			// Floating time: no Zulu suffix and no TZID parameter.
			name:   "floating time without TZID",
			value:  "20250101T120000",
			params: map[string]string{},
			tzs:    tsicsparser.Timezones{useEastern},
			prop:   "DTSTART",
		},
		{
			// TZID present but does not match the timezone's TZID.
			name:   "TZID mismatch",
			value:  "20250101T120000",
			params: map[string]string{"TZID": "Europe/London"},
			tzs:    tsicsparser.Timezones{useEastern},
			prop:   "DTSTART",
		},
	}
	// Loop through the tests and verify that each one returns an error.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse the date-time value; an error is expected.
			_, err := tsicsparser.ParseDTValue(tt.value, tt.params, tt.tzs, tt.prop)
			// Verify that an error is returned for the invalid input.
			if err == nil {
				t.Error(tserr.NilFailed("ParseDTValue"))
			}
		})
	}
}

// TestParseEventErr checks that malformed event properties report the intended error.
func TestParseEventErr(t *testing.T) {
	// Use a valid start for errors that should not depend on a missing start.
	const start = "DTSTART:20250101T120000Z\n"
	// Use a start one hour before Go's zero time to test an end at that instant.
	const beforeZero = "DTSTART:00001231T230000Z\n"
	// Use the same date start for all-day end and duration validation.
	const dateStart = "DTSTART;VALUE=DATE:20250301\n"
	// Exercise structural, property and cross-property errors independently.
	tests := []struct {
		name  string                // The scenario under test.
		body  string                // The event properties, without component delimiters.
		want  string                // The diagnostic fragment that identifies the failure.
		noEnd bool                  // Whether to omit END:VEVENT and test a truncated stream.
		tzs   tsicsparser.Timezones // The timezone declarations available to the event.
	}{
		{
			name: "line without colon",
			body: start + "INVALIDLINE\n",
			want: "missing ':' separator",
		},
		{
			name: "invalid parameter format",
			body: "DTSTART;INVALID:20250101T120000Z\n",
			want: "expected name=value",
		},
		{
			name: "duplicate DTSTART",
			body: start + "DTSTART:20250102T120000Z\n",
			want: "DTSTART already set",
		},
		{
			name: "duplicate DTSTART after zero start",
			body: "DTSTART:00010101T000000Z\n" + start,
			want: "DTSTART already set",
		},
		{
			name: "duplicate DTEND",
			body: start + "DTEND:20250101T130000Z\nDTEND:20250101T140000Z\n",
			want: "DTEND already set",
		},
		{
			name: "duration reaching zero then DTEND",
			body: beforeZero + "DURATION:PT1H\nDTEND:00010101T010000Z\n",
			want: "DTEND and DURATION are mutually exclusive",
		},
		{
			name: "zero DTEND then duration",
			body: beforeZero + "DTEND:00010101T000000Z\nDURATION:PT2H\n",
			want: "DTEND and DURATION are mutually exclusive",
		},
		{
			name: "duration and DTEND before DTSTART",
			body: "DURATION:PT1H\nDTEND:20250101T130000Z\n" + start,
			want: "DTEND and DURATION are mutually exclusive",
		},
		{
			name: "duplicate duration before DTSTART",
			body: "DURATION:PT1H\nDURATION:PT2H\n" + start,
			want: "DURATION already set",
		},
		{
			name: "duplicate duration after a computed zero end",
			body: beforeZero + "DURATION:PT1H\nDURATION:PT2H\n",
			want: "DURATION already set",
		},
		{
			name: "invalid DTSTART datetime",
			body: "DTSTART:bad\n",
			want: "DATE-TIME",
		},
		{
			name: "invalid DTEND datetime",
			body: start + "DTEND:bad\n",
			want: "DATE-TIME",
		},
		{
			name: "floating time without TZID",
			body: "DTSTART:20250101T120000\n",
			want: "floating time not supported",
		},
		{
			name: "TZID mismatch",
			body: "DTSTART;TZID=Europe/London:20250101T120000\n",
			want: "Europe/London",
		},
		{
			name: "invalid DURATION",
			body: start + "DURATION:bad\n",
			want: "expected 'P' prefix",
		},
		{
			name: "zero duration",
			body: start + "DURATION:PT0M\n",
			want: "DURATION must be positive",
		},
		{
			name: "negative duration before DTSTART",
			body: "DURATION:-PT1H\n" + start,
			want: "DURATION must be positive",
		},
		{
			name: "explicitly negative zero duration",
			body: start + "DURATION:-PT0S\n",
			want: "DURATION must be positive",
		},
		{
			name: "zero all-day duration",
			body: dateStart + "DURATION:P0D\n",
			want: "DURATION must be positive",
		},
		{
			name: "negative all-day duration",
			body: dateStart + "DURATION:-P1W\n",
			want: "DURATION must be positive",
		},
		{
			name: "unexpected END inside VEVENT",
			body: start + "END:VALARM\n",
			want: "unexpected component end",
		},
		{
			name: "missing required DTSTART",
			body: "SUMMARY:Test\n",
			want: "missing required DTSTART",
		},
		{
			name: "zero DTEND present without DTSTART",
			body: "DTEND:00010101T000000Z\n",
			want: "DTEND present without DTSTART",
		},
		{
			name: "DURATION present without DTSTART",
			body: "DURATION:PT1H\n",
			want: "DURATION present without DTSTART",
		},
		{
			name:  "missing END:VEVENT",
			body:  start,
			want:  "END:VEVENT",
			noEnd: true,
		},
		{
			name: "invalid RRULE part without equals",
			body: start + "RRULE:FREQ=WEEKLY;NOEQUALS\n",
			want: "expected name=value",
		},
		{
			name: "invalid frequency on parameterized RRULE",
			body: start + "RRULE;X-SOURCE=feed:FREQ=FORTNIGHTLY\n",
			want: "unrecognized frequency",
		},
		{
			name: "invalid lowercase RRULE frequency",
			body: start + "RRULE:FREQ=weekly\n",
			want: "unrecognized frequency",
		},
		{
			name: "invalid RRULE UNTIL value",
			body: start + "RRULE:FREQ=WEEKLY;UNTIL=notadate\n",
			want: "expected DATE or DATE-TIME",
		},
		{
			name: "RRULE missing required FREQ",
			body: start + "RRULE:COUNT=10\n",
			want: "missing required FREQ",
		},
		{
			name: "RRULE with both UNTIL and COUNT",
			body: start + "RRULE:FREQ=WEEKLY;UNTIL=20250401T000000Z;COUNT=10\n",
			want: "must not contain both UNTIL and COUNT",
		},
		{
			name: "empty RRULE",
			body: start + "RRULE:\n",
			want: "empty RRULE",
		},
		{
			name: "duplicate RRULE with parameters",
			body: start + "RRULE:FREQ=WEEKLY\nRRULE;X-SOURCE=feed:FREQ=DAILY\n",
			want: "RRULE already set",
		},
		{
			name: "TZID combined with VALUE=DATE on DTSTART",
			body: "DTSTART;TZID=US-Eastern;VALUE=DATE:20250301\n",
			want: "TZID must not be combined with VALUE=DATE",
		},
		{
			name: "DTSTART DATE with DTEND DATE-TIME",
			body: "DTSTART;VALUE=DATE:20250301\nDTEND:20250302T120000Z\n",
			want: "DTSTART and DTEND value types must match",
		},
		{
			name: "DTSTART DATE-TIME with DTEND DATE",
			body: start + "DTEND;VALUE=DATE:20250102\n",
			want: "DTSTART and DTEND value types must match",
		},
		{
			name: "DTEND equal to DTSTART",
			body: start + "DTEND:20250101T120000Z\n",
			want: "DTEND must be later than DTSTART",
		},
		{
			name: "DTEND earlier than DTSTART",
			body: start + "DTEND:20250101T115959Z\n",
			want: "DTEND must be later than DTSTART",
		},
		{
			name: "distinct local and UTC times resolve to equal endpoints",
			body: start + "DTEND;TZID=Fixed:20250101T130000\n",
			want: "DTEND must be later than DTSTART",
			tzs: tsicsparser.Timezones{{
				TZID: "Fixed",
				Rules: []tsicsparser.TimezoneRule{{
					Type:         tsicsparser.Standard,
					TZOffsetFrom: 3600,
					TZOffsetTo:   3600,
					DTStart:      time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
				}},
			}},
		},
		{
			name: "all-day DTEND equal to DTSTART",
			body: dateStart + "DTEND;VALUE=DATE:20250301\n",
			want: "DTEND must be later than DTSTART",
		},
		{
			name: "all-day DTEND earlier than DTSTART and listed first",
			body: "DTEND;VALUE=DATE:20250228\n" + dateStart,
			want: "DTEND must be later than DTSTART",
		},
		{
			name: "DURATION with time component after DATE DTSTART",
			body: "DTSTART;VALUE=DATE:20250301\nDURATION:PT1H\n",
			want: "DURATION with DATE DTSTART must be dur-day or dur-week",
		},
		{
			name: "DURATION with time component before DATE DTSTART",
			body: "DURATION:PT1H\nDTSTART;VALUE=DATE:20250301\n",
			want: "DURATION with DATE DTSTART must be dur-day or dur-week",
		},
		{
			name: "whole-day time duration after DATE DTSTART",
			body: "DTSTART;VALUE=DATE:20250301\nDURATION:PT24H\n",
			want: "DURATION with DATE DTSTART must be dur-day or dur-week",
		},
		{
			name: "whole-day time duration before DATE DTSTART",
			body: "DURATION:PT24H\nDTSTART;VALUE=DATE:20250301\n",
			want: "DURATION with DATE DTSTART must be dur-day or dur-week",
		},
		{
			name: "day duration with zero time component",
			body: "DTSTART;VALUE=DATE:20250301\nDURATION:P1DT0H\n",
			want: "DURATION with DATE DTSTART must be dur-day or dur-week",
		},
		{
			name: "invalid VALUE=DATE DTSTART",
			body: "DTSTART;VALUE=DATE:20250332\n",
			want: "day out of range",
		},
		{
			name: "invalid VALUE=DATE DTEND",
			body: "DTSTART;VALUE=DATE:20250301\nDTEND;VALUE=DATE:20250332\n",
			want: "day out of range",
		},
		{
			name: "TZID combined with VALUE=DATE on DTEND",
			body: "DTSTART;VALUE=DATE:20250301\nDTEND;TZID=US-Eastern;VALUE=DATE:20250302\n",
			want: "TZID must not be combined with VALUE=DATE",
		},
	}

	// Iterate over each test case and run it as a subtest.
	for _, tt := range tests {
		// Isolate the diagnostics for each malformed event.
		t.Run(tt.name, func(t *testing.T) {
			// Start the fixture with the required opening delimiter.
			input := "BEGIN:VEVENT\n" + tt.body
			// Close the event unless testing unexpected EOF.
			if !tt.noEnd {
				// Append the standard event delimiter.
				input += "END:VEVENT\n"
			}
			// Read the fixture as an event stream.
			s := tsicsparser.NewICSScanner(strings.NewReader(input), tt.name)
			// Consume BEGIN:VEVENT before handing off to ParseEvent.
			if !s.Scan() || s.Text() != "BEGIN:VEVENT" {
				// Do not mistake a broken fixture for a parser error.
				t.Fatalf("expected BEGIN:VEVENT; got %q (scanner error: %v)", s.Text(), s.Err())
			}
			// Parse the malformed event.
			_, err := tsicsparser.ParseEvent(s, tt.tzs)
			// Require an error before checking its cause.
			if err == nil {
				// Report the unexpected success.
				t.Fatal(tserr.NilFailed("ParseEvent"))
			}
			// Check the diagnostic so unrelated failures cannot pass the test.
			if !strings.Contains(err.Error(), tt.want) {
				// Report the mismatch.
				t.Errorf("ParseEvent error = %q; want it to contain %q", err, tt.want)
			}
		})
	}
}

// TestParseEventNestedBlockErr tests that a structural error inside a
// nested sub-component (e.g. VALARM) is surfaced by parseEvent through
// the collectRawBlock error branch in its case "BEGIN" arm, rather
// than being masked or misattributed to the outer VEVENT.
func TestParseEventNestedBlockErr(t *testing.T) {
	// A VEVENT containing a nested BEGIN:VALARM whose body is
	// malformed: END:VTODO appears at depth 0 inside the VALARM, so
	// collectRawBlock returns "unexpected END:VTODO inside VALARM".
	// parseEvent must propagate that error from its case "BEGIN" arm
	// (the collectRawBlock error branch), not from its own END handling
	// (which would say "inside VEVENT").
	input := "BEGIN:VEVENT\nDTSTART:20250101T120000Z\nBEGIN:VALARM\nEND:VTODO\nEND:VEVENT"
	// Create a new ICSScanner with the test input string.
	s := tsicsparser.NewICSScanner(strings.NewReader(input), "test")
	// Consume the BEGIN:VEVENT line, mirroring how the calendar parser
	// hands the scanner to parseEvent after spotting BEGIN.
	s.Scan()
	// Call ParseEvent and verify that an error is returned.
	_, err := tsicsparser.ParseEvent(s, nil)
	// If there is no error, the test has failed.
	if err == nil {
		t.Fatal(tserr.NilFailed("nested block error should surface"))
	}
	// The error must originate from collectRawBlock (referencing the
	// nested VALARM block), not from parseEvent's own END handling
	// (which would reference VEVENT). This proves the error propagated
	// through the collectRawBlock error branch.
	if !strings.Contains(err.Error(), "VALARM") {
		t.Fatal(tserr.UnexpectedError(&tserr.UnexpectedErrorArgs{
			Expected: errors.New("error referencing VALARM (from collectRawBlock)"),
			Actual:   err,
		}))
	}
}

// TestParseEventAllDay tests the VALUE=DATE handling in parseEvent:
// the date parses to midnight UTC, AllDay is set, and — with no DTEND
// or DURATION — End defaults to Start + 24h per RFC 5545 §3.6.1.
func TestParseEventAllDay(t *testing.T) {
	// A VEVENT with VALUE=DATE should parse to a midnight UTC start
	// time, and AllDay should be set.
	input := "BEGIN:VEVENT\nDTSTART;VALUE=DATE:20250301\nSUMMARY:All day\nEND:VEVENT"
	// Create a new ICSScanner with the test input string.
	s := tsicsparser.NewICSScanner(strings.NewReader(input), "test")
	// Consume the BEGIN:VEVENT line, mirroring how the calendar
	// parser hands the scanner to parseEvent after spotting BEGIN.
	s.Scan() // consume BEGIN:VEVENT, mirroring parseCalendar
	// Call ParseEvent and verify that an error is returned.
	ev, err := tsicsparser.ParseEvent(s, nil)
	// If there is an error parsing the event, we report it and stop the test.
	if err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseEvent", Err: err}))
	}
	// Expected start is midnight UTC on March 1st.
	wantStart := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	// If event start does not match expected, report the mismatch.
	if !ev.Start.Equal(wantStart) {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
			Var: "start", Want: wantStart.Format(time.RFC3339), Actual: ev.Start.Format(time.RFC3339)}))
	}
	// If AllDay is not set, report the mismatch.
	if !ev.AllDay {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "AllDay", Want: "true", Actual: "false"}))
	}
	// Expected end is start + 24h.
	wantEnd := wantStart.AddDate(0, 0, 1)
	// If event end does not match expected, report the mismatch.
	if !ev.End.Equal(wantEnd) {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
			Var: "end (+24h default)", Want: wantEnd.Format(time.RFC3339), Actual: ev.End.Format(time.RFC3339)}))
	}
}

// TestParseEventAllDayDTEND tests a VALUE=DATE DTSTART paired with a
// matching VALUE=DATE DTEND: the types match, so no error, and End is
// the exclusive end date — the +24h default is NOT applied because
// DTEND was given explicitly.
func TestParseEventAllDayDTEND(t *testing.T) {
	// A VEVENT with VALUE=DATE should parse to a midnight UTC start
	// time, and AllDay should be set.
	input := "BEGIN:VEVENT\nDTSTART;VALUE=DATE:20250301\nDTEND;VALUE=DATE:20250302\nEND:VEVENT"
	// Create a new ICSScanner with the test input string.
	s := tsicsparser.NewICSScanner(strings.NewReader(input), "test")
	// Consume the BEGIN:VEVENT line, mirroring how the calendar
	// parser hands the scanner to parseEvent after spotting BEGIN.
	s.Scan()
	// Call ParseEvent and verify that an error is returned.
	ev, err := tsicsparser.ParseEvent(s, nil)
	// If there is an error parsing the event, we report it and stop the test.
	if err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseEvent", Err: err}))
	}
	// Expected start is midnight UTC on March 1st.
	wantStart := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	// Expected end is midnight UTC on March 2nd.
	wantEnd := time.Date(2025, time.March, 2, 0, 0, 0, 0, time.UTC)
	// If event start does not match expected, report the mismatch.
	if !ev.Start.Equal(wantStart) {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "start", Want: wantStart.Format(time.RFC3339), Actual: ev.Start.Format(time.RFC3339)}))
	}
	// If event end does not match expected, report the mismatch.
	if !ev.End.Equal(wantEnd) {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "end", Want: wantEnd.Format(time.RFC3339), Actual: ev.End.Format(time.RFC3339)}))
	}
	// If event all-day flag does not match expected, report the mismatch.
	if !ev.AllDay {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "allday", Want: "true", Actual: "false"}))
	}
}

// TestParseEventAllDayDuration verifies that day and week durations with a
// DATE DTSTART produce the expected exclusive end in either property order.
func TestParseEventAllDayDuration(t *testing.T) {
	// Define valid durations in both property orders.
	tests := []struct {
		name  string    // The scenario to test.
		input string    // The input VEVENT.
		want  time.Time // The expected exclusive end.
	}{
		{
			name:  "P1D after DTSTART",
			input: "BEGIN:VEVENT\nDTSTART;VALUE=DATE:20250301\nDURATION:P1D\nEND:VEVENT",
			want:  time.Date(2025, time.March, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "P2W after DTSTART",
			input: "BEGIN:VEVENT\nDTSTART;VALUE=DATE:20250301\nDURATION:P2W\nEND:VEVENT",
			want:  time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "P1D before DTSTART",
			input: "BEGIN:VEVENT\nDURATION:P1D\nDTSTART;VALUE=DATE:20250301\nEND:VEVENT",
			want:  time.Date(2025, time.March, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "signed week duration before DTSTART",
			input: "BEGIN:VEVENT\nDURATION:+P2W\nDTSTART;VALUE=DATE:20250301\nEND:VEVENT",
			want:  time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC),
		},
	}
	// Iterate over each test case and run it as a subtest.
	for _, tt := range tests {
		// Run each test case as a subtest to isolate failures and provide better reporting.
		t.Run(tt.name, func(t *testing.T) {
			// Create a new ICSScanner with the test input string.
			s := tsicsparser.NewICSScanner(strings.NewReader(tt.input), "test")
			// Consume the BEGIN:VEVENT line, mirroring how the calendar
			// parser hands the scanner to parseEvent after spotting BEGIN.
			s.Scan()
			// Parse the event and require success.
			ev, err := tsicsparser.ParseEvent(s, nil)
			// Report an error if there was an issue parsing the event.
			if err != nil {
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseEvent", Fn: tt.name, Err: err}))
			}
			// Report an error if the actual end time does not match the expected time.
			if !ev.End.Equal(tt.want) {
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
					Var: "end", Want: tt.want.Format(time.RFC3339), Actual: ev.End.Format(time.RFC3339)}))
			}
		})
	}
}
