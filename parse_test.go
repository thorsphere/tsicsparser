// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import necessary packages for testing the tsicsparser package.
import (
	"errors"         // Import the errors package to check read-error identity.
	"io"             // Import the io package to compose test streams.
	"strings"        // Import the strings package for in-memory ICS streams.
	"testing"        // Import the testing package to write unit tests for the tsicsparser package.
	"testing/iotest" // Import the iotest package to simulate reader failures.
	"time"           // Import the time package to check UTC conversion.

	"github.com/thorsphere/tserr"       // Import the tserr package to handle error reporting and formatting in the tests.
	"github.com/thorsphere/tsfio"       // Import the tsfio package to handle file input/output operations in the tests.
	"github.com/thorsphere/tsicsparser" // Import the tsicsparser package to test the Parse function.
)

// TestParse tests the exported Parse function by reading the sample
// calendar from testdata/cal.ics and comparing the parsed output
// against the golden file. It exercises the full public pipeline —
// reader, BOM stripping, line folding, two-pass event/timezone
// resolution — and must produce output identical to the internal
// parseCalendar path tested by TestParseCal.
func TestParse(t *testing.T) {
	// Define the path to the ICS file that will be used for testing.
	fn := "testdata/cal.ics"
	// Open the ICS file for reading using the tsfio package, which provides file handling utilities.
	f, e := tsfio.OpenFile(tsfio.Filename(fn))
	// If there is an error opening the file, we report an error and stop the test.
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: fn, Err: e}))
	}
	// Register cleanup after opening the fixture successfully.
	t.Cleanup(func() {
		// Check that closing the fixture succeeds.
		if err := f.Close(); err != nil {
			// Report the file whose close failed.
			t.Error(tserr.Op(&tserr.OpArgs{Op: "Close", Fn: fn, Err: err}))
		}
	})
	// Call the Parse function to parse the calendar data directly from the file reader.
	cal, err := tsicsparser.Parse(f, fn)
	// If there is an error while parsing the calendar, we report an error and stop the test.
	if err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "Parse", Fn: fn, Err: err}))
	}
	// Evaluate the parsed calendar against the golden file to ensure correctness.
	// This reuses testdata/cal.golden: Parse must yield the same result as the
	// scanner-based path, so the same golden file is the reference.
	if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "cal", Data: cal.String()}); err != nil {
		t.Fatal(err)
	}
}

// TestParseReaderErrors checks that Parse rejects nil input and preserves read errors before the calendar is complete.
func TestParseReaderErrors(t *testing.T) {
	// Use a distinct error so it cannot be confused with a parse error.
	readErr := errors.New("fixture read failed")
	// Supply valid metadata so a missing closing marker is the only structural issue.
	const header = "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\n"
	// Exercise errors before any input and while reading an otherwise valid calendar.
	tests := []struct {
		name string    // The reader scenario.
		r    io.Reader // The stream to parse.
		want error     // The expected error identity, if specified.
	}{
		{name: "nil reader"},
		{name: "immediate failure", r: iotest.ErrReader(readErr), want: readErr},
		{name: "failure before calendar closes", r: io.MultiReader(strings.NewReader(header), iotest.ErrReader(readErr)), want: readErr},
	}
	// Run each reader scenario independently.
	for _, tt := range tests {
		// Label failures with the reader scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Parse through the public reader API.
			cal, err := tsicsparser.Parse(tt.r, tt.name)
			// Require a parse error in every case.
			if err == nil {
				// Report that invalid input was accepted.
				t.Fatal(tserr.NilFailed("Parse"))
			}
			// Require that Parse did not return a partial calendar.
			if cal != nil {
				// Report the unexpected result.
				t.Errorf("Parse returned a calendar with error %v: %+v", err, cal)
			}
			// Check that reader errors remain distinguishable from syntax errors.
			if tt.want != nil && !errors.Is(err, tt.want) {
				// Report the unexpected error.
				t.Errorf("Parse error = %v; want %v", err, tt.want)
			}
		})
	}
}

// TestParseTextEscapes checks that Parse decodes TEXT only after unfolding, and exactly once.
func TestParseTextEscapes(t *testing.T) {
	// Exercise calendar, event, and timezone TEXT fields alongside a literal TZID parameter.
	input := "BEGIN:VCALENDAR\nVERSION:2.0\n" +
		`PRODID:-//Example\, Inc.//Calendar//EN` + "\n" +
		`NAME:Rates\; Markets` + "\n" +
		"BEGIN:VEVENT\n" +
		`UID:example\,id` + "\n" +
		"SUMMARY:First\\\r\n nEND:VEVENT\n" +
		`LOCATION:C:\\new\, Washington\; DC` + "\n" +
		`DTSTART;TZID="Example\north":20250301T120000` + "\n" +
		"END:VEVENT\nBEGIN:VTIMEZONE\n" +
		`TZID:Example\\north` + "\n" +
		"BEGIN:STANDARD\nDTSTART:19700101T000000\nTZOFFSETFROM:-0500\nTZOFFSETTO:-0500\n" +
		`TZNAME:City\, USA` + "\nEND:STANDARD\nEND:VTIMEZONE\nEND:VCALENDAR\n"
	// Parse through both calendar passes.
	cal, err := tsicsparser.Parse(strings.NewReader(input), "text escapes")
	// Stop if escaped content was rejected or mistaken for a component marker.
	if err != nil {
		// Report the parsing failure.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
	}
	// Require the event and timezone before indexing the results.
	if len(cal.Events) != 1 || len(cal.Timezones) != 1 || len(cal.Timezones[0].Rules) != 1 {
		// Report the unexpected calendar structure.
		t.Fatalf("want one event and one timezone with one rule; got %+v", cal)
	}
	// Verify all the decoded TEXT fields, including the literal backslash in LOCATION.
	tests := []struct {
		name string // The name of the parsed field.
		got  string // The actual parsed value.
		want string // The expected decoded value.
	}{
		{name: "PRODID", got: cal.ProdId.Organisation, want: "Example, Inc."},
		{name: "NAME", got: cal.Name, want: "Rates; Markets"},
		{name: "UID", got: cal.Events[0].Uid, want: "example,id"},
		{name: "SUMMARY", got: cal.Events[0].Summary, want: "First\nEND:VEVENT"},
		{name: "LOCATION", got: cal.Events[0].Location, want: `C:\new, Washington; DC`},
		{name: "TZID", got: cal.Timezones[0].TZID, want: `Example\north`},
		{name: "TZNAME", got: cal.Timezones[0].Rules[0].TZName, want: "City, USA"},
	}
	// Check every parsed TEXT field.
	for _, tt := range tests {
		// Compare each result to its decoded value.
		if tt.got != tt.want {
			// Report the affected field and its values.
			t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: tt.name, Want: tt.want, Actual: tt.got}))
		}
	}
	// Compute the expected UTC instant using the embedded fixed offset.
	wantStart := time.Date(2025, time.March, 1, 17, 0, 0, 0, time.UTC)
	// Check that the literal TZID parameter resolved to the embedded timezone.
	if got := cal.Events[0].Start; !got.Equal(wantStart) {
		// Report the incorrect start instant.
		t.Errorf("start = %v; want %v", got, wantStart)
	}
}

// TestParseRRuleDoesNotDecodeTextEscapes checks that a TEXT escape cannot turn invalid RRULE syntax into valid syntax.
func TestParseRRuleDoesNotDecodeTextEscapes(t *testing.T) {
	// A RECUR value must use a plain semicolon to separate parts.
	input := "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\n" +
		"BEGIN:VEVENT\nDTSTART:20250301T120000Z\n" +
		`RRULE:FREQ=WEEKLY\;BYDAY=MO` + "\nEND:VEVENT\nEND:VCALENDAR\n"
	// Parse the malformed rule without interpreting TEXT escapes.
	_, err := tsicsparser.Parse(strings.NewReader(input), "RRULE escapes")
	// Require a syntax error rather than accepting the decoded rule.
	if err == nil {
		// Report that the invalid rule was accepted.
		t.Error(tserr.NilFailed("Parse"))
	} else if !strings.Contains(err.Error(), "RRULE") {
		// Ensure that the error came from the recurrence rule.
		t.Errorf("expected an RRULE error; got %v", err)
	}
}
