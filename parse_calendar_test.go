// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import packages for in-memory inputs, golden fixtures, and parser assertions.
import (
	"os"      // Import the os package to open the read-only calendar fixture.
	"strings" // Import the strings package to work with string manipulation functions.
	"testing" // Import the testing package to write unit tests for the tsicsparser package.
	"time"    // Import the time package to work with date and time values in the tests.

	"github.com/thorsphere/tserr"       // Import the tserr package to handle error reporting and formatting in the tests.
	"github.com/thorsphere/tsfio"       // Import the tsfio package to handle file input/output operations in the tests.
	"github.com/thorsphere/tsicsparser" // Import the tsicsparser package to test calendar parsing.
)

// TestParseProdId checks the fields returned for both supported registration flags.
func TestParseProdId(t *testing.T) {
	// Exercise registered and unregistered identifiers with fixed expected fields.
	tests := []struct {
		name       string // The registration scenario.
		input      string // The product identifier value.
		registered bool   // Whether the identifier is registered.
	}{
		{name: "registered", input: "+//Thorsphere//tsicsparser//en", registered: true},
		{name: "unregistered", input: "-//Thorsphere//tsicsparser//en"},
	}
	// Compare each parsed identifier as a whole.
	for _, tt := range tests {
		// Report failures under the registration scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Parse the identifier text.
			got, err := tsicsparser.ParseProdId(tt.input)
			// Stop if the parser rejected the supported format.
			if err != nil {
				// Report the unexpected error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseProdId", Err: err}))
			}
			// Construct the expected structured identifier.
			want := tsicsparser.ProdId{Registered: tt.registered, Organisation: "Thorsphere", Product: "tsicsparser", Language: "en"}
			// Compare all fields without relying on the formatter under test.
			if got != want {
				// Report both structured values.
				t.Errorf("ParseProdId(%q) = %#v; want %#v", tt.input, got, want)
			}
		})
	}
}

// TestParseProdIdErr tests the parseProdId function with invalid product identifier strings
// to ensure that it correctly returns errors for malformed input. It verifies that the parser
// handles cases where the registered flag or product identifier format is incorrect.
func TestParseProdIdErr(t *testing.T) {
	// Define a set of test cases with invalid calendar input strings to test error handling.
	tests := []struct {
		name  string
		input string
	}{
		{name: "Invalid Registered Flag", input: "bad//Thorsphere//tsicsparser//en"},
		{name: "Invalid ProdID", input: "+//Thorsphere//tsicsparser"},
	}
	// Iterate over the test cases and run each one as a subtest.
	for _, tt := range tests {
		// Run each test case as a subtest to isolate failures and provide better reporting.
		t.Run(tt.name, func(t *testing.T) {
			// Call the parseProdId function to parse the product identifier string.
			_, err := tsicsparser.ParseProdId(tt.input)
			// If there is an error during parsing, report it and stop the test.
			if err == nil {
				t.Fatal(tserr.NilFailed(tt.name))
			}
		},
		)
	}
}

// TestParseCalendarErr checks diagnostics for malformed or incomplete calendars.
func TestParseCalendarErr(t *testing.T) {
	// Share the valid required properties when they are not the fault under test.
	const (
		begin = "BEGIN:VCALENDAR\n"                       // The opening calendar marker.
		prod  = "PRODID:+//Thorsphere//tsicsparser//en\n" // A valid structured product identifier.
		head  = begin + "VERSION:2.0\n" + prod            // A calendar with both required fields.
		end   = "END:VCALENDAR\n"                         // The closing calendar marker.
	)
	// Cover calendar structure, required fields, and deferred event errors.
	tests := []struct {
		name    string // The malformed calendar scenario.
		input   string // The complete test stream.
		wantErr string // The diagnostic substring identifying the failure.
	}{
		{name: "missing PRODID", input: begin + "VERSION:2.0\n" + end, wantErr: "missing required PRODID"},
		{name: "missing VERSION", input: begin + prod + end, wantErr: "missing required VERSION"},
		{name: "nested BEGIN:VCALENDAR", input: head + head + end + end, wantErr: "nested VCALENDAR"},
		{name: "property without colon", input: head + "NOCOLONLINE\n" + end, wantErr: "missing ':' separator"},
		{name: "malformed PRODID", input: begin + "VERSION:2.0\nPRODID:+//Thorsphere//tsicsparser\n" + end, wantErr: "expected at least four components"},
		{name: "event property without colon", input: head + "BEGIN:VEVENT\nNOCOLONLINE\nEND:VEVENT\n" + end, wantErr: "missing ':' separator"},
		{name: "timezone with stray END:DAYLIGHT", input: head + "BEGIN:VTIMEZONE\nTZID:US-Eastern\nEND:DAYLIGHT\nEND:VTIMEZONE\n" + end, wantErr: "expected END:VTIMEZONE"},
		{name: "unexpected END:VEVENT", input: head + "END:VEVENT\n" + end, wantErr: "missing matching BEGIN:VEVENT"},
		{name: "unexpected END:VTIMEZONE", input: head + "END:VTIMEZONE\n" + end, wantErr: "missing matching BEGIN:VTIMEZONE"},
		{name: "unsupported component property without colon", input: head + "BEGIN:VTODO\nNOCOLONLINE\nEND:VTODO\n" + end, wantErr: "missing ':' separator"},
		{name: "event without DTSTART", input: head + "BEGIN:VEVENT\nSUMMARY:Test\nEND:VEVENT\n" + end, wantErr: "missing required DTSTART"},
		{name: "unexpected END:VALARM", input: head + "END:VALARM\n" + end, wantErr: "unexpected component end"},
		{name: "EOF without BEGIN:VCALENDAR", input: "VERSION:2.0\n" + prod, wantErr: "BEGIN:VCALENDAR"},
		{name: "EOF with event without DTSTART", input: head + "BEGIN:VEVENT\nSUMMARY:Test\nEND:VEVENT\n", wantErr: "missing required DTSTART"},
		{name: "EOF missing PRODID", input: begin + "VERSION:2.0\n", wantErr: "missing required PRODID"},
		{name: "EOF unexpected end of input", input: head, wantErr: "unexpected end of input"},
		{name: "parameterized calendar opener", wantErr: "component marker cannot have parameters", input: "BEGIN;X-EXAMPLE=foo:VCALENDAR\n"},
		{name: "parameterized calendar closer", wantErr: "component marker requires a name and no parameters", input: "BEGIN:VCALENDAR\nEND;X-EXAMPLE=foo:VCALENDAR\n"},
		{name: "empty component name", wantErr: "component marker requires a name and no parameters", input: "BEGIN:VCALENDAR\nBEGIN:\nEND:\n"},
		{name: "malformed property parameter", wantErr: "expected name=value", input: "BEGIN:VCALENDAR\nNAME;LANGUAGE:Example\n"},
	}
	// Check each error independently.
	for _, tt := range tests {
		// Identify the malformed calendar in the test output.
		t.Run(tt.name, func(t *testing.T) {
			// Use the public entry point to check the reported diagnostic.
			_, err := tsicsparser.Parse(strings.NewReader(tt.input), tt.name)
			// Require an error for this input.
			if err == nil {
				// Report acceptance of the malformed calendar.
				t.Fatal(tserr.NilFailed("Parse"))
			}
			// Reject errors from unrelated parsing paths.
			if !strings.Contains(err.Error(), tt.wantErr) {
				// Report the differing diagnostic.
				t.Errorf("Parse error = %v; want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

// TestParseCalendarEventBeforeTimezone checks both endpoints of an event
// whose timezone definition occurs later in the stream.
func TestParseCalendarEventBeforeTimezone(t *testing.T) {
	// VEVENT appears BEFORE its VTIMEZONE. Pre-fix this failed with
	// "no rules in timezone"; post-fix the event resolves correctly.
	input := "BEGIN:VCALENDAR\n" +
		"VERSION:2.0\n" +
		"PRODID:+//Thorsphere//tsicsparser//en\n" +
		"BEGIN:VEVENT\n" +
		"UID:tz-after-event@test\n" +
		"DTSTART;TZID=US-Eastern:20250102T100000\n" +
		"DTEND;TZID=US-Eastern:20250102T110000\n" +
		"END:VEVENT\n" +
		"BEGIN:VTIMEZONE\n" +
		"TZID:US-Eastern\n" +
		"BEGIN:DAYLIGHT\n" +
		"TZOFFSETFROM:-0500\n" +
		"TZOFFSETTO:-0400\n" +
		"DTSTART:20250309T020000\n" +
		"RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=2SU\n" +
		"END:DAYLIGHT\n" +
		"BEGIN:STANDARD\n" +
		"TZOFFSETFROM:-0400\n" +
		"TZOFFSETTO:-0500\n" +
		"DTSTART:20251102T020000\n" +
		"RRULE:FREQ=YEARLY;BYMONTH=11;BYDAY=1SU\n" +
		"END:STANDARD\n" +
		"END:VTIMEZONE\n" +
		"END:VCALENDAR"
	// Create a new ICSScanner to read the input string.
	s := tsicsparser.NewICSScanner(strings.NewReader(input), "test")
	// Call the ParseCalendar function to parse the calendar input string.
	cal, err := tsicsparser.ParseCalendar(s)
	// If there is an error during parsing, report it and stop the test.
	if err != nil {
		// Report an error if there was an issue parsing the calendar.
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseCalendar", Err: err}))
	}
	// Check if the parsed calendar contains exactly one event.
	if len(cal.Events) != 1 {
		// Report an error if the number of events in the parsed calendar does not match the expected count.
		t.Fatal(tserr.EqualInt(&tserr.EqualIntArgs{Var: "number of events", Actual: int64(len(cal.Events)), Want: 1}))
	}
	// Define the expected UTC time for the event's start time.
	want := time.Date(2025, time.January, 2, 15, 0, 0, 0, time.UTC) // 10:00 EST -> 15:00 UTC
	// Check if the parsed event's start time matches the expected UTC time.
	if !cal.Events[0].Start.Equal(want) {
		// Report an error if the actual start time does not match the expected time.
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "event start", Actual: cal.Events[0].Start.Format(time.RFC3339), Want: want.Format(time.RFC3339)}))
	}
	// Check that DTEND resolves against the same late declaration.
	wantEnd := time.Date(2025, time.January, 2, 16, 0, 0, 0, time.UTC)
	// Compare the converted end instant.
	if got := cal.Events[0].End; !got.Equal(wantEnd) {
		// Report a mismatch without relying on debug rendering.
		t.Errorf("end = %v; want %v", got, wantEnd)
	}
}

// TestParseCalendarTimezoneIDs checks duplicate detection and exact TZID matching.
func TestParseCalendarTimezoneIDs(t *testing.T) {
	// Build a calendar with a second-precision timezone declared after its event.
	const (
		head = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\n" +
			"BEGIN:VEVENT\nDTSTART;TZID=\"Region,East\":20250309T120000\n" +
			"DTEND;TZID=\"Region,East\":20250309T130000\nEND:VEVENT\n" +
			"BEGIN:VTIMEZONE\nTZID:Region\\,East\nBEGIN:STANDARD\nDTSTART;VALUE=DATE-TIME:20250309T020000\n" +
			"TZOFFSETFROM:-050030\nTZOFFSETTO:-050030\nEND:STANDARD\nEND:VTIMEZONE\n" // The first definition, at UTC-05:00:30.
		tail = "\nBEGIN:STANDARD\nDTSTART:20250309T020000\n" +
			"TZOFFSETFROM:+0100\nTZOFFSETTO:+0100\nEND:STANDARD\nEND:VTIMEZONE\nEND:VCALENDAR\n" // The second definition, at UTC+01:00.
	)
	// Cover two spellings that decode to the same ID and one distinct casing.
	tests := []struct {
		name    string // The scenario under test.
		id      string // The second TZID as it appears in the stream.
		wantErr bool   // Whether the second definition is a duplicate.
	}{
		{name: "same spelling", id: `Region\,East`, wantErr: true},
		{name: "same decoded ID", id: "Region,East", wantErr: true},
		{name: "case-sensitive ID", id: `region\,East`},
	}
	// Check each second declaration in isolation.
	for _, tt := range tests {
		// Identify the case in the test output.
		t.Run(tt.name, func(t *testing.T) {
			// Parse the calendar through the public entry point.
			input := head + "BEGIN:VTIMEZONE\nTZID:" + tt.id + tail
			// Resolve the event only after reading the timezone definitions.
			cal, err := tsicsparser.Parse(strings.NewReader(input), tt.name)
			// Reject duplicate definitions even if their encoded spellings differ.
			if tt.wantErr {
				// Require the duplicate diagnostic rather than an unrelated parse error.
				if err == nil {
					// Report that an ambiguous calendar was accepted.
					t.Fatal(tserr.NilFailed("Parse"))
				}
				// Check that parsing failed because of the repeated identifier.
				if !strings.Contains(err.Error(), "duplicate timezone identifier") {
					// Report the unexpected diagnostic.
					t.Errorf("Parse error = %v; want a duplicate timezone identifier error", err)
				}
				// No event should be resolved from an ambiguous calendar.
				return
			}
			// Distinct case-sensitive IDs should parse successfully.
			if err != nil {
				// Report the unexpected error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Require both timezone definitions and the event before checking the time.
			if len(cal.Timezones) != 2 || len(cal.Events) != 1 {
				// Report the unexpected calendar shape.
				t.Fatalf("got %d timezones and %d events; want 2 timezones and 1 event", len(cal.Timezones), len(cal.Events))
			}
			// Use the offset from the exact match, including its 30 seconds.
			wantStart := time.Date(2025, time.March, 9, 17, 0, 30, 0, time.UTC)
			// Apply the same offset to the event's separate end date-time.
			wantEnd := time.Date(2025, time.March, 9, 18, 0, 30, 0, time.UTC)
			// Check that both endpoints used the exact TZID match.
			if event := cal.Events[0]; event.Start != wantStart || event.End != wantEnd {
				// Report both converted UTC endpoints.
				t.Errorf("event times = %v to %v; want %v to %v", event.Start, event.End, wantStart, wantEnd)
			}
		})
	}
}

// TestParseCal tests the parsing of a calendar from an ICS file.
// It reads the ICS file, parses the calendar data, and compares the output against a golden file
// to ensure that the parsing is correct and consistent with expected results.
func TestParseCal(t *testing.T) {
	// Define the path to the ICS file that will be used for testing.
	fn := "testdata/cal.ics"
	// Open the existing fixture without creating or modifying it.
	f, e := os.Open(fn)
	// If there is an error opening the file, we report it and stop the test.
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: fn, Err: e}))
	}
	// Close the fixture after testing, even on failure.
	t.Cleanup(func() {
		// Check the reader's close result.
		if err := f.Close(); err != nil {
			// Report a failure to close the fixture.
			t.Error(tserr.Op(&tserr.OpArgs{Op: "Close", Fn: fn, Err: err}))
		}
	})
	// Create a new ICSScanner to read from the opened file.
	s := tsicsparser.NewICSScanner(f, fn)
	// Call the ParseCalendar function to parse the calendar data from the scanner.
	cal, err := tsicsparser.ParseCalendar(s)
	// If there is an error during parsing, report it and stop the test.
	if err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseCalendar", Fn: fn, Err: err}))
	}
	// Check for any errors that occurred during scanning and report them.
	if err := s.Err(); err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "Scan", Fn: fn, Err: err}))
	}
	// Compare the full calendar rendering with the golden fixture.
	if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "cal", Data: cal.String()}); err != nil {
		t.Fatal(err)
	}
}

// TestParseCalendarName checks property parameters, TEXT decoding, and NAME precedence.
func TestParseCalendarName(t *testing.T) {
	// Use the same required properties in every calendar.
	const header = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:+//Thorsphere//tsicsparser//en\n"
	// Vary only the optional properties affecting the display name.
	tests := []struct {
		name       string // The naming scenario.
		properties string // The additional calendar-level properties.
		want       string // The expected display name.
	}{
		{name: "NAME before SUMMARY", properties: "NAME:Standard Name\nSUMMARY:Legacy Summary\n", want: "Standard Name"},
		{name: "parameterized NAME after SUMMARY", properties: "SUMMARY:Legacy Summary\n" +
			`NAME;ALTREP="https://example.test/name";LANGUAGE=en:Rates\, Markets` + "\n", want: "Rates, Markets"},
		{name: "empty NAME before SUMMARY", properties: "NAME:\nSUMMARY:Legacy Summary\n"},
		{name: "empty NAME after SUMMARY", properties: "SUMMARY:Legacy Summary\nNAME:\n"},
		{name: "parameterized legacy SUMMARY", properties: `SUMMARY;LANGUAGE=en:Rates\; Markets` + "\n", want: "Rates; Markets"},
		{name: "proprietary name is ignored", properties: "X-WR-CALNAME:My Calendar\n"},
	}
	// Parse each naming scenario independently.
	for _, tt := range tests {
		// Report failures under the scenario name.
		t.Run(tt.name, func(t *testing.T) {
			// Parse the complete calendar using the public API.
			cal, err := tsicsparser.Parse(strings.NewReader(header+tt.properties+"END:VCALENDAR"), tt.name)
			// Stop if valid calendar metadata was rejected.
			if err != nil {
				// Report the parse error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Check both the decoded text and property precedence.
			if cal.Name != tt.want {
				// Report the unexpected display name.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "Name", Actual: cal.Name, Want: tt.want}))
			}
		})
	}
}

// TestParseCalendarComponents checks nested component boundaries and skipped fields.
func TestParseCalendarComponents(t *testing.T) {
	// Keep required calendar properties fixed across component scenarios.
	const header = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\n"
	// Exercise skipped calendar components and subcomponents of buffered events.
	tests := []struct {
		name    string // The component scenario.
		body    string // The component lines inside the calendar.
		wantErr string // The expected diagnostic substring, if any.
	}{
		{name: "well-formed VTODO and VALARM", body: "BEGIN:VTODO\nNAME:Ignored\nEND:VTODO\n" +
			"BEGIN:VEVENT\nDTSTART:20250101T120000Z\nSUMMARY:Kept\nBEGIN:VALARM\nSUMMARY:Ignored\nEND:VALARM\nEND:VEVENT\n"},
		{name: "mismatched nested end in skipped VTODO", body: "BEGIN:VTODO\nBEGIN:VALARM\nEND:VJOURNAL\nEND:VTODO\n", wantErr: "expected END:VALARM"},
		{name: "crossed ends in buffered event", body: "BEGIN:VEVENT\nDTSTART:20250101T120000Z\nBEGIN:VALARM\nEND:VEVENT\nEND:VALARM\nEND:VEVENT\n", wantErr: "expected END:VALARM"},
		{name: "calendar nested in skipped VTODO", body: "BEGIN:VTODO\nBEGIN:VCALENDAR\nEND:VCALENDAR\nEND:VTODO\n", wantErr: "nested VCALENDAR"},
		{name: "parameterized marker in skipped VTODO", body: "BEGIN:VTODO\nBEGIN;X-EXAMPLE=foo:VALARM\nEND;X-EXAMPLE=foo:VALARM\nEND:VTODO\n", wantErr: "component marker requires a name and no parameters"},
	}
	// Test each component stream independently.
	for _, tt := range tests {
		// Report failures under the component scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Parse through the public entry point to exercise both passes.
			cal, err := tsicsparser.Parse(strings.NewReader(header+tt.body+"END:VCALENDAR"), tt.name)
			// Verify malformed inputs fail for the intended structural reason.
			if tt.wantErr != "" {
				// Require a diagnostic instead of silently skipping the malformed block.
				if err == nil {
					// Report that the block was accepted.
					t.Fatal(tserr.NilFailed("Parse"))
				}
				// Confirm the diagnostic identifies the broken marker.
				if !strings.Contains(err.Error(), tt.wantErr) {
					// Report a failure from the wrong parser path.
					t.Errorf("Parse error = %v; want an error containing %q", err, tt.wantErr)
				}
				// Do not inspect calendar contents after an expected error.
				return
			}
			// Stop if a supported calendar with skipped components was rejected.
			if err != nil {
				// Report the unexpected error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Verify that no skipped properties were promoted to the enclosing component.
			if cal.Name != "" || len(cal.Events) != 1 || cal.Events[0].Summary != "Kept" {
				// Report the actual metadata and event fields.
				t.Errorf("got calendar name %q and events %#v; want no name and one event with summary %q", cal.Name, cal.Events, "Kept")
			}
		})
	}
}

// TestCalendarString checks that non-printable metadata is rendered without losing rows.
func TestCalendarString(t *testing.T) {
	// Exercise values from both the calendar and product identifier tables.
	tests := []struct {
		name string               // The rendering scenario.
		cal  tsicsparser.Calendar // The calendar to render.
		want string               // The display value that must remain in the table.
	}{
		{name: "printable name", cal: tsicsparser.Calendar{Name: "Rates, Markets"}, want: "Rates, Markets"},
		{name: "calendar name with newline", cal: tsicsparser.Calendar{Name: "Rates\nMarkets"}, want: `"Rates\nMarkets"`},
		{name: "product identifier with newline", cal: tsicsparser.Calendar{ProdId: tsicsparser.ProdId{Product: "Rates\nMarkets"}}, want: `"Rates\nMarkets"`},
	}
	// Render each calendar independently.
	for _, tt := range tests {
		// Identify the field and value type in the test output.
		t.Run(tt.name, func(t *testing.T) {
			// Render without changing the original field value.
			got := tt.cal.String()
			// Require the printable or escaped display value.
			if !strings.Contains(got, tt.want) {
				// Report the output with the missing value.
				t.Errorf("Calendar.String() = %q; want it to contain %q", got, tt.want)
			}
		})
	}
}

// TestParseCalendarFirstCalendar checks that Parse returns the first calendar in a stream.
func TestParseCalendarFirstCalendar(t *testing.T) {
	// Give the first calendar an identifiable name.
	const first = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\nNAME:First\nEND:VCALENDAR\n"
	// Exercise both an immediate stream end and a subsequent calendar.
	tests := []struct {
		name string // The stream scenario.
		tail string // The content after the first calendar.
	}{
		{name: "one calendar"},
		{name: "two calendars", tail: "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\nNAME:Second\nEND:VCALENDAR\n"},
	}
	// Keep the first-calendar behavior independent of later components.
	for _, tt := range tests {
		// Report failures under the stream scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Parse the first calendar without validating the remainder.
			cal, err := tsicsparser.Parse(strings.NewReader(first+tt.tail), tt.name)
			// Stop on an unexpected parse failure.
			if err != nil {
				// Report the unexpected error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Verify that the first calendar is the result.
			if cal.Name != "First" {
				// Report the unexpected name.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "Name", Actual: cal.Name, Want: "First"}))
			}
		})
	}
}

// TestCollectRawBlockErrors checks diagnostics for broken or unclosed blocks.
func TestCollectRawBlockErrors(t *testing.T) {
	// Supply bodies after an already consumed BEGIN:VEVENT marker.
	tests := []struct {
		name    string // The malformed block scenario.
		input   string // The block body after BEGIN:VEVENT.
		wantErr string // The diagnostic substring identifying the problem.
	}{
		{name: "property without colon", input: "SUMMARY-Test\nEND:VEVENT", wantErr: "missing ':' separator"},
		{name: "unexpected end", input: "END:VTODO", wantErr: "expected END:VEVENT"},
		{name: "missing outer end", input: "SUMMARY:Test", wantErr: "END:VEVENT"},
		{name: "missing nested end", input: "BEGIN:VALARM\nACTION:DISPLAY", wantErr: "END:VALARM"},
	}
	// Iterate over each test case defined in the tests slice.
	for _, tt := range tests {
		// Run each test case as a subtest to isolate failures and provide better reporting.
		t.Run(tt.name, func(t *testing.T) {
			// Create a new ICSScanner with the test input string.
			s := tsicsparser.NewICSScanner(strings.NewReader(tt.input), "test")
			// Consume the body of the event component.
			_, err := tsicsparser.CollectRawBlock(s, "VEVENT")
			// Require an error for the malformed block.
			if err == nil {
				// Report acceptance of the malformed body.
				t.Fatal(tserr.NilFailed("CollectRawBlock"))
			}
			// Ensure the diagnostic identifies the expected problem.
			if !strings.Contains(err.Error(), tt.wantErr) {
				// Report the unexpected diagnostic.
				t.Errorf("CollectRawBlock error = %v; want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

// TestParseBufferedEventsErr tests that a parseEvent error during pass 2
// is surfaced by parseBufferedEvents through its error branch, rather
// than being silently swallowed. Each case provides a raw VEVENT body
// (the lines between BEGIN:VEVENT and END:VEVENT, exclusive, as
// collected by pass 1) that makes parseEvent return an error when
// parseBufferedEvents reconstructs and re-scans it.
func TestParseBufferedEventsErr(t *testing.T) {
	// Define test cases, each providing a raw VEVENT body that triggers
	// a distinct parseEvent failure during pass 2.
	tests := []struct {
		name string
		raw  []string
	}{
		{
			// No DTSTART: parseEvent reaches END:VEVENT with a zero
			// Start (and no End/DURATION) and returns
			// "missing required DTSTART in VEVENT".
			name: "missing required DTSTART",
			raw:  []string{"SUMMARY:Test"},
		},
		{
			// A line without a colon cannot be split by splitKeyValue,
			// so parseEvent returns that error before reaching END:VEVENT.
			name: "line without colon",
			raw:  []string{"DTSTART:20250101T120000Z", "INVALIDLINE"},
		},
	}
	// Iterate over each test case and run it as a subtest.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A minimal calendar; Timezones is empty because the
			// malformed events do not reference any TZID.
			cal := &tsicsparser.Calendar{}
			// Call ParseBufferedEvents with a single malformed raw block.
			// parseBufferedEvents joins the raw lines and appends
			// "\nEND:VEVENT" before handing the body to parseEvent.
			err := tsicsparser.ParseBufferedEvents(cal, [][]string{tt.raw})
			// If there is no error, the parseEvent error was not
			// propagated through the "return err" branch — the test
			// has failed.
			if err == nil {
				t.Fatal(tserr.NilFailed(tt.name))
			}
		})
	}
}

// TestParseCalendarIgnoresUnknownKeys tests that a non-X- prefixed
// calendar-level property such as COLOR does not affect the returned metadata.
func TestParseCalendarIgnoresUnknownKeys(t *testing.T) {
	input := "BEGIN:VCALENDAR\n" +
		"VERSION:2.0\n" +
		"PRODID:+//Thorsphere//tsicsparser//en\n" +
		"COLOR:blue\n" +
		"END:VCALENDAR"
	s := tsicsparser.NewICSScanner(strings.NewReader(input), "test")
	cal, err := tsicsparser.ParseCalendar(s)
	if err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ParseCalendar", Err: err}))
	}
	// The unknown key must not populate any Calendar field.
	if cal.Name != "" {
		t.Fatal(tserr.EqualStr(&tserr.EqualStrArgs{
			Var: "Name", Actual: cal.Name, Want: "",
		}))
	}
	// The calendar must still parse with its required fields intact.
	if cal.Version != "2.0" {
		t.Fatal(tserr.EqualStr(&tserr.EqualStrArgs{
			Var: "Version", Actual: cal.Version, Want: "2.0",
		}))
	}
}
