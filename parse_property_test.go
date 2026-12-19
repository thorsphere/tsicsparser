// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import packages for comparing results and testing property parsing.
import (
	"maps"    // For comparing parameter maps.
	"strings" // For creating in-memory ICS streams.
	"testing" // For writing test cases.
	"time"    // For time operations.

	"github.com/thorsphere/tserr"       // For error handling.
	"github.com/thorsphere/tsicsparser" // For testing the tsicsparser package.
)

// TestUnescapeText checks RFC 5545 TEXT decoding, including literal backslashes.
func TestUnescapeText(t *testing.T) {
	// Cover every recognized escape and verify that unknown escapes are preserved.
	tests := []struct {
		name string // The subtest name.
		raw  string // The encoded TEXT value.
		want string // The decoded TEXT value.
	}{
		{name: "punctuation", raw: `Washington\, DC\; USA`, want: "Washington, DC; USA"},
		{name: "newlines", raw: `one\ntwo\Nthree`, want: "one\ntwo\nthree"},
		{name: "literal backslash", raw: `C:\\new`, want: `C:\new`},
		{name: "unknown escape", raw: `x\q`, want: `x\q`},
		{name: "trailing backslash", raw: `x\`, want: `x\`},
	}
	// Check each value without involving any content-line parsing.
	for _, tt := range tests {
		// Run the named decoding case.
		t.Run(tt.name, func(t *testing.T) {
			// Check the decoded value against the expected literal string.
			if got := tsicsparser.UnescapeText(tt.raw); got != tt.want {
				// Report the mismatched decoded value.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "text", Want: tt.want, Actual: got}))
			}
		})
	}
}

// TestSplitKeyParams checks that property keys yield their base name and parameters.
func TestSplitKeyParams(t *testing.T) {
	// Define a set of test cases covering the common shapes of ICS keys.
	tests := []struct {
		name       string            // The subtest name.
		input      string            // The raw property key.
		wantBase   string            // The expected property name.
		wantParams map[string]string // The expected parameter map.
	}{
		{
			name:       "no parameters",
			input:      "DTSTART",
			wantBase:   "DTSTART",
			wantParams: map[string]string{},
		},
		{
			name:       "single parameter",
			input:      "DTSTART;TZID=America/New_York",
			wantBase:   "DTSTART",
			wantParams: map[string]string{"TZID": "America/New_York"},
		},
		{
			name:       "single parameter with double quotes",
			input:      "DTSTART;TZID=\"America/New_York\"",
			wantBase:   "DTSTART",
			wantParams: map[string]string{"TZID": "America/New_York"},
		},
		{
			name:       "multiple parameters",
			input:      "DTSTART;TZID=US-Eastern;VALUE=DATE-TIME",
			wantBase:   "DTSTART",
			wantParams: map[string]string{"TZID": "US-Eastern", "VALUE": "DATE-TIME"},
		},
		{
			name:       "delimiters inside a quoted value",
			input:      `DTSTART;X-LABEL="a:b;c=d,e";VALUE=DATE`,
			wantBase:   "DTSTART",
			wantParams: map[string]string{"X-LABEL": "a:b;c=d,e", "VALUE": "DATE"},
		},
		{
			name:       "quoted parameter list stays raw",
			input:      `DTSTART;X-LIST="a;b","c:d";VALUE=DATE`,
			wantBase:   "DTSTART",
			wantParams: map[string]string{"X-LIST": `"a;b","c:d"`, "VALUE": "DATE"},
		},
		{
			name:       "empty parameter value",
			input:      "DTSTART;TZID=",
			wantBase:   "DTSTART",
			wantParams: map[string]string{"TZID": ""},
		},
		{
			name:       "empty quoted parameter value",
			input:      `DTSTART;TZID=""`,
			wantBase:   "DTSTART",
			wantParams: map[string]string{"TZID": ""},
		},
	}
	// Run each test case as a subtest for clearer failure attribution.
	for _, tt := range tests {
		// Name the subtest after its parameter shape.
		t.Run(tt.name, func(t *testing.T) {
			// Split the key into base name and parameters.
			base, params, err := tsicsparser.SplitKeyParams(tt.input)
			// Fail immediately if an unexpected error is returned.
			if err != nil {
				// Report the unexpected parsing error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SplitKeyParams", Err: err}))
			}
			// Check that the base name matches the expected value.
			if base != tt.wantBase {
				// Report the unexpected base name.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
					Var:    "base",
					Want:   tt.wantBase,
					Actual: base,
				}))
			}
			// Check that the parameter map matches the expected map.
			if !maps.Equal(params, tt.wantParams) {
				// Report the actual and expected parameter maps.
				t.Errorf("params = %v; want %v", params, tt.wantParams)
			}
		})
	}
}

// TestSplitKeyParamsErr checks that parameters without an equals sign are rejected.
func TestSplitKeyParamsErr(t *testing.T) {
	// Define a set of test cases for malformed parameter formats.
	tests := []struct {
		name  string // The subtest name.
		input string // The malformed property key.
	}{
		{"trailing parameter without equals", "DTSTART;INVALID"},
		{"second parameter without equals", "DTSTART;TZID=US;ANOTHER"},
		{"missing equals after a quoted value", `DTSTART;X-LABEL="a;b";INVALID`},
		{"only semicolon", "DTSTART;"},
	}
	// Loop through the tests and verify that each one returns an error.
	for _, tt := range tests {
		// Name the subtest after its malformed parameter.
		t.Run(tt.name, func(t *testing.T) {
			// Split the key into base name and parameters.
			_, _, err := tsicsparser.SplitKeyParams(tt.input)
			// Verify that an error is returned for the malformed input.
			if err == nil {
				// Report that the malformed parameter was accepted.
				t.Error(tserr.NilFailed("SplitKeyParams"))
			}
		})
	}
}

// TestSplitKeyValue checks that only a colon outside quoted parameters separates the key from the value.
func TestSplitKeyValue(t *testing.T) {
	// Cover plain and quoted properties, and reject lines without an unquoted colon.
	tests := []struct {
		name      string // The subtest name.
		line      string // The raw content line.
		wantKey   string // The expected raw key.
		wantValue string // The expected raw value.
		wantErr   bool   // Whether the line lacks a separator.
	}{
		{name: "plain property", line: "BEGIN:VEVENT", wantKey: "BEGIN", wantValue: "VEVENT"},
		{name: "empty value", line: "SUMMARY:", wantKey: "SUMMARY"},
		{name: "quotes and colons in value", line: `SUMMARY:"Q:C": release`, wantKey: "SUMMARY", wantValue: `"Q:C": release`},
		{name: "quoted parameter", line: `X-PROP;X-REF="https://example.test/a;b":x:y`, wantKey: `X-PROP;X-REF="https://example.test/a;b"`, wantValue: "x:y"},
		{name: "missing separator", line: "SUMMARY", wantErr: true},
		{name: "only a quoted colon", line: `X-PROP;X-REF="a:b"`, wantErr: true},
		{name: "unterminated quote", line: `X-PROP;X-REF="a:b`, wantErr: true},
	}
	// Exercise each content line separately.
	for _, tt := range tests {
		// Name the subtest after the delimiter case it covers.
		t.Run(tt.name, func(t *testing.T) {
			// Split the line while leaving the raw key and value intact.
			got, err := tsicsparser.SplitKeyValue(tt.line)
			// Check malformed lines before examining the result.
			if tt.wantErr {
				// Require an error when the separator is absent.
				if err == nil {
					// Report that an invalid line was accepted.
					t.Error(tserr.NilFailed("SplitKeyValue"))
				}
				// Do not inspect the key-value pair on the error path.
				return
			}
			// Stop if a valid line was rejected.
			if err != nil {
				// Report the unexpected parsing error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SplitKeyValue", Err: err}))
			}
			// Check both slices returned by the splitter.
			if got == nil || got.Key != tt.wantKey || got.Value != tt.wantValue {
				// Report the actual pair and the expected key and value.
				t.Errorf("SplitKeyValue(%q) = %+v; want key %q and value %q", tt.line, got, tt.wantKey, tt.wantValue)
			}
		})
	}
}

// TestParseQuotedPropertyParams checks that a quoted extension parameter does not hide VALUE=DATE from Parse.
func TestParseQuotedPropertyParams(t *testing.T) {
	// Cover both delimiter types independently and in a single parameter value.
	tests := []struct {
		name  string // The subtest name.
		label string // The contents of the quoted extension parameter.
	}{
		{name: "colon", label: "a:b"},
		{name: "semicolon", label: "a;b"},
		{name: "colon and semicolon", label: "a:b;c"},
	}
	// Run each variant through the public parser.
	for _, tt := range tests {
		// Name the subtest after the delimiters in the extension parameter.
		t.Run(tt.name, func(t *testing.T) {
			// Put VALUE=DATE after the quoted parameter so both splits must work.
			input := "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\n" +
				"BEGIN:VEVENT\nUID:quoted-params\nDTSTAMP:20250301T000000Z\n" +
				"DTSTART;X-LABEL=\"" + tt.label + "\";VALUE=DATE:20250301\nEND:VEVENT\nEND:VCALENDAR\n"
			// Parse the calendar from an in-memory stream.
			cal, err := tsicsparser.Parse(strings.NewReader(input), tt.name)
			// Stop if the valid calendar was rejected.
			if err != nil {
				// Report the unexpected parsing error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Require a single event before indexing the slice.
			if len(cal.Events) != 1 {
				// Report missing or extra events.
				t.Fatalf("got %d events; want 1", len(cal.Events))
			}
			// Verify that the date property was interpreted as an all-day start.
			wantStart := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
			// Check the resulting event's date and classification.
			if got := cal.Events[0]; !got.AllDay || got.Start != wantStart {
				// Report both values to distinguish a date error from a classification error.
				t.Errorf("event start = %v, all-day = %t; want %v, true", got.Start, got.AllDay, wantStart)
			}
		})
	}
}

// TestParseICSDate checks that valid ICS dates parse to midnight UTC.
func TestParseICSDate(t *testing.T) {
	// Define a set of test cases covering valid date-only values,
	// including calendar edge cases (leap day, year boundary).
	tests := []struct {
		name  string    // The subtest name.
		input string    // The ICS DATE value.
		want  time.Time // The expected instant at midnight UTC.
	}{
		{
			name:  "regular date",
			input: "20250301",
			want:  time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "leap day",
			input: "20240229",
			want:  time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "year boundary",
			input: "20250101",
			want:  time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	// Run each test case as a subtest for clearer failure attribution.
	for _, tt := range tests {
		// Name the subtest after its date case.
		t.Run(tt.name, func(t *testing.T) {
			// Parse the date-only value into a time.Time.
			got, err := tsicsparser.ParseICSDate(tt.input)
			// Fail immediately if an unexpected error is returned.
			if err != nil {
				// Report the unexpected parsing error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseICSDate", Err: err}))
			}
			// Check the instant: midnight (00:00:00) on the parsed date.
			if !got.Equal(tt.want) {
				// Report the instant with subsecond precision.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
					Var:    "date",
					Want:   tt.want.Format(time.RFC3339Nano),
					Actual: got.Format(time.RFC3339Nano),
				}))
			}
			// Check the location: must be UTC, not just an equal instant.
			// Equal() alone cannot catch a location change, because it
			// compares instants regardless of the attached location.
			if got.Location() != time.UTC {
				// Report the unexpected location.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
					Var:    "location",
					Want:   time.UTC.String(),
					Actual: got.Location().String(),
				}))
			}
		})
	}
}

// TestParseICSDateErr checks that malformed date-only values are rejected.
func TestParseICSDateErr(t *testing.T) {
	// Define a set of malformed inputs. Note the datetime-shaped entry:
	// a full DATE-TIME value must NOT be accepted by the date-only parser,
	// otherwise DTSTART;VALUE=DATE:20250301T120000 would parse instead of
	// erroring.
	tests := []struct {
		name  string // The subtest name.
		input string // The malformed ICS DATE value.
	}{
		{name: "not a date", input: "notadate"},
		{name: "empty string", input: ""},
		{name: "too short", input: "2025030"},
		{name: "too long", input: "202503011"},
		{name: "invalid month", input: "20251301"},
		{name: "invalid day", input: "20250132"},
		{name: "non-leap Feb 29", input: "20250229"},
		{name: "datetime value rejected", input: "20250301T120000"},
		{name: "zulu datetime value rejected", input: "20250301T120000Z"},
	}
	// Loop through the tests and verify that each one returns an error.
	for _, tt := range tests {
		// Name the subtest after its malformed date.
		t.Run(tt.name, func(t *testing.T) {
			// Parse the date-only value; an error is expected.
			_, err := tsicsparser.ParseICSDate(tt.input)
			// Verify that an error is returned for the invalid input.
			if err == nil {
				// Report that the malformed date was accepted.
				t.Error(tserr.NilFailed("ParseICSDate"))
			}
		})
	}
}
