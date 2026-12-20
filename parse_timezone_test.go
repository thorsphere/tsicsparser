// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import packages for reading fixtures and checking parsed timezones.
import (
	"os"      // Import os to read the ICS fixture without modifying it.
	"strings" // Import strings to build in-memory streams and check diagnostics.
	"testing" // Import testing to run tests and subtests.
	"time"    // Import time to check observance onsets.

	"github.com/thorsphere/tserr"       // Import tserr to report assertion failures.
	"github.com/thorsphere/tsfio"       // Import tsfio to compare golden files.
	"github.com/thorsphere/tsicsparser" // Import tsicsparser to exercise the timezone parser and types.
)

// TestParseTimezoneGolden checks the rendered timezone from the calendar fixture.
func TestParseTimezoneGolden(t *testing.T) {
	// Identify and read the calendar fixture.
	fn := "testdata/cal.ics"
	// Load it without creating or modifying any files.
	data, err := os.ReadFile(fn)
	// Stop if the fixture could not be read.
	if err != nil {
		// Identify the unreadable fixture.
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "ReadFile", Fn: fn, Err: err}))
	}
	// Position the scanner at the start of the timezone component.
	s := tsicsparser.NewICSScanner(strings.NewReader(string(data)), fn)
	// Inspect lines until the opener is found.
	for s.Scan() {
		// Stop at the first timezone in the fixture.
		if s.Text() == "BEGIN:VTIMEZONE" {
			// Leave the scanner positioned to read the component body.
			break
		}
	}
	// Distinguish a scan error from an empty or incomplete fixture.
	if err := s.Err(); err != nil {
		// Report the scan error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Scan", Err: err}))
	}
	// Require the opener before attempting to parse the body.
	if s.Text() != "BEGIN:VTIMEZONE" {
		// Report the missing fixture component.
		t.Fatal(tserr.NotFound("BEGIN:VTIMEZONE in " + fn))
	}
	// Parse the timezone body after its opener.
	tz, err := tsicsparser.ParseTimezone(s)
	// Stop if the fixture does not parse.
	if err != nil {
		// Report the parsing error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseTimezone", Err: err}))
	}
	// Compare the rendered timezone with the golden file.
	if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "timezone", Data: tz.String()}); err != nil {
		// Report any difference or fixture read error.
		t.Fatal(err)
	}
}

// TestTimezoneWithoutRules checks the empty-state rendering of a manually constructed timezone.
func TestTimezoneWithoutRules(t *testing.T) {
	// Construct a timezone without observances directly, not through the parser.
	tz := tsicsparser.Timezone{TZID: "Test"}
	// Compare the rendered empty state with its golden file.
	if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "timezone-wr", Data: tz.String()}); err != nil {
		// Report any difference or fixture read error.
		t.Fatal(err)
	}
}

// TestParseTimezone checks parsed fields, parameters, and scanner boundaries for valid observances.
func TestParseTimezone(t *testing.T) {
	// Cover both observance types, numeric zero, and DTSTART equal to Go's zero time.
	tests := []struct {
		name string                   // The scenario being tested.
		body string                   // The timezone body and its closing marker.
		id   string                   // The expected decoded timezone identifier.
		want tsicsparser.TimezoneRule // The expected single observance.
	}{
		{
			name: "standard with zero values",
			body: "TZID:Zero\nBEGIN:STANDARD\n\nDTSTART:00010101T000000\n" +
				"TZOFFSETFROM:+000000\nTZOFFSETTO:+0000\nEND:STANDARD\nEND:VTIMEZONE\n",
			id:   "Zero",
			want: tsicsparser.TimezoneRule{Type: tsicsparser.Standard},
		},
		{
			name: "daylight with parameters",
			body: `TZID;X-SOURCE="vendor:one;two":Region\,East` + "\nBEGIN:DAYLIGHT\n" +
				"DTSTART;VALUE=DATE-TIME:20250309T020000.5\nTZOFFSETFROM:-050030\nTZOFFSETTO;X-SOURCE=vendor:-040015\n" +
				"TZNAME:Old name\nTZNAME;LANGUAGE=en:East\\, summer\nX-IGNORED:anything\n" +
				"RRULE;X-SOURCE=vendor:FREQ=YEARLY;BYMONTH=3;BYDAY=2SU\nEND:DAYLIGHT\nEND:VTIMEZONE\n",
			id: "Region,East",
			want: tsicsparser.TimezoneRule{
				Type:         tsicsparser.Daylight,
				DTStart:      time.Date(2025, time.March, 9, 2, 0, 0, 500_000_000, time.UTC),
				TZOffsetFrom: -18030,
				TZOffsetTo:   -14415,
				TZName:       "East, summer",
				RRule:        &tsicsparser.RRule{Freq: "YEARLY", ByMonth: 3, ByDay: "2SU"},
			},
		},
	}
	// Run each successful parse with an extra line after the component.
	for _, tt := range tests {
		// Isolate failures by observance scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Start after BEGIN:VTIMEZONE, as the calendar parser does.
			s := tsicsparser.NewICSScanner(strings.NewReader(tt.body+"BEGIN:VEVENT\n"), tt.name)
			// Parse exactly one timezone component.
			tz, err := tsicsparser.ParseTimezone(s)
			// Stop before inspecting results if parsing failed.
			if err != nil {
				// Report the unexpected parser error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseTimezone", Err: err}))
			}
			// Compare the identifier independently of the observance.
			if tz.TZID != tt.id {
				// Report the unexpected decoded identifier.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "TZID", Actual: tz.TZID, Want: tt.id}))
			}
			// Require one observance before accessing it.
			if len(tz.Rules) != 1 {
				// Report the unexpected number of rules.
				t.Fatalf("want one observance, got %d", len(tz.Rules))
			}
			// Copy the expected and actual observances for separate pointer comparisons.
			got, want := tz.Rules[0], tt.want
			// Compare recurrence contents, not pointer identities.
			if (got.RRule == nil) != (want.RRule == nil) || (got.RRule != nil && *got.RRule != *want.RRule) {
				// Report the unexpected recurrence pattern.
				t.Errorf("RRULE = %+v; want %+v", got.RRule, want.RRule)
			}
			// Exclude the pointers from the value comparison.
			got.RRule, want.RRule = nil, nil
			// Check that all other fields, including the time's location, match.
			if got != want {
				// Report the unexpected observance fields.
				t.Errorf("observance = %+v; want %+v", got, want)
			}
			// Confirm the parser left the following component untouched.
			if !s.Scan() || s.Text() != "BEGIN:VEVENT" {
				// Report that the parser stopped at the wrong position.
				t.Errorf("next line = %q, scan error = %v; want BEGIN:VEVENT", s.Text(), s.Err())
			}
		})
	}
}

// TestParseTimezoneErrors checks that malformed timezone bodies report the relevant error.
func TestParseTimezoneErrors(t *testing.T) {
	// Share the valid parts so each case changes only the field or marker under test.
	const (
		id       = "TZID:Test\n"                 // The required timezone identifier.
		begin    = "BEGIN:STANDARD\n"            // The observance opening marker.
		start    = "DTSTART:20250309T020000\n"   // A valid local transition date-time.
		from     = "TZOFFSETFROM:+0000\n"        // A valid zero offset before the transition.
		to       = "TZOFFSETTO:+0000\n"          // A valid zero offset after the transition.
		rrule    = "RRULE:FREQ=YEARLY;BYDAY=2SU" // A supported yearly pattern, without a newline.
		endRule  = "END:STANDARD\n"              // The observance closing marker.
		endZone  = "END:VTIMEZONE\n"             // The timezone closing marker.
		ruleBody = start + from + to             // All required observance properties.
		std      = begin + ruleBody + endRule    // A complete observance.
	)
	// Cover structural and semantic errors without relying on full error strings.
	tests := []struct {
		name string // The case name.
		body string // The input after BEGIN:VTIMEZONE.
		want string // The identifying diagnostic fragment.
	}{
		{name: "missing TZID", body: std + endZone, want: "missing required TZID"},
		{name: "empty TZID", body: "TZID:\n" + std + endZone, want: tserr.Empty("TZID").Error()},
		{name: "duplicate TZID", body: id + "TZID;X-SOURCE=vendor:Other\n" + std + endZone, want: "already set in VTIMEZONE"},
		{name: "invalid TZID line", body: "TZID;Test\n" + std + endZone, want: "missing ':' separator"},
		{name: "invalid TZID parameter", body: "TZID;BROKEN:Test\n" + std + endZone, want: "expected name=value"},
		{name: "no observances", body: id + endZone, want: "missing STANDARD or DAYLIGHT observance"},
		{name: "unknown observance", body: id + "BEGIN:OTHER\n" + ruleBody + "END:OTHER\n" + endZone, want: "unexpected component start"},
		{name: "nested observance", body: id + begin + std + endRule + endZone, want: "nested component is not permitted"},
		{name: "parameters on opener", body: id + "BEGIN;X-EXTRA=x:STANDARD\n" + ruleBody + endRule + endZone, want: "component marker cannot have parameters"},
		{name: "parameters on closer", body: id + begin + ruleBody + "END;X-EXTRA=x:STANDARD\n" + endZone, want: "expected END:STANDARD"},
		{name: "unmatched end", body: id + "\nEND:DAYLIGHT\n" + std + endZone, want: "expected END:VTIMEZONE"},
		{name: "mismatched end", body: id + begin + ruleBody + "END:DAYLIGHT\n" + endZone, want: "expected END:STANDARD"},
		{name: "premature timezone end", body: id + begin + ruleBody + endZone, want: "expected END:STANDARD"},
		{name: "missing observance end", body: id + begin + ruleBody, want: "END:STANDARD"},
		{name: "missing timezone end", body: id + std, want: "END:VTIMEZONE"},
		{name: "DTSTART outside observance", body: id + start + std + endZone, want: "must be inside a STANDARD or DAYLIGHT observance"},
		{name: "RRULE outside observance", body: id + rrule + "\n" + std + endZone, want: "must be inside a STANDARD or DAYLIGHT observance"},
		{name: "TZOFFSETFROM outside observance", body: id + from + std + endZone, want: "must be inside a STANDARD or DAYLIGHT observance"},
		{name: "TZOFFSETTO outside observance", body: id + to + std + endZone, want: "must be inside a STANDARD or DAYLIGHT observance"},
		{name: "TZNAME outside observance", body: id + "TZNAME:Test\n" + std + endZone, want: "must be inside a STANDARD or DAYLIGHT observance"},
		{name: "TZID inside observance", body: id + begin + "TZID:Other\n" + ruleBody + endRule + endZone, want: "must be declared on VTIMEZONE"},
		{name: "invalid observance line", body: id + begin + "DTSTART\n" + from + to + endRule + endZone, want: "missing ':' separator"},
		{name: "invalid observance parameter", body: id + begin + "DTSTART;VALUE:20250309T020000\n" + from + to + endRule + endZone, want: "expected name=value"},
		{name: "missing DTSTART", body: id + begin + from + to + endRule + endZone, want: "missing required DTSTART"},
		{name: "missing TZOFFSETFROM", body: id + begin + start + to + endRule + endZone, want: "missing required TZOFFSETFROM"},
		{name: "missing TZOFFSETTO", body: id + begin + start + from + endRule + endZone, want: "missing required TZOFFSETTO"},
		{name: "duplicate DTSTART", body: id + begin + ruleBody + "DTSTART;VALUE=DATE-TIME:20250309T030000\n" + endRule + endZone, want: "already set in timezone observance"},
		{name: "duplicate TZOFFSETFROM", body: id + begin + ruleBody + from + endRule + endZone, want: "already set in timezone observance"},
		{name: "duplicate TZOFFSETTO", body: id + begin + ruleBody + to + endRule + endZone, want: "already set in timezone observance"},
		{name: "duplicate RRULE", body: id + begin + ruleBody + rrule + "\n" + rrule + "\n" + endRule + endZone, want: "already set in timezone observance"},
		{name: "UTC DTSTART", body: id + begin + "DTSTART:20250309T020000Z\n" + from + to + endRule + endZone, want: "without a Z suffix"},
		{name: "TZID-qualified DTSTART", body: id + begin + "DTSTART;TZID=Test:20250309T020000\n" + from + to + endRule + endZone, want: "without TZID"},
		{name: "non-DATE-TIME DTSTART", body: id + begin + "DTSTART;VALUE=DATE:20250309\n" + from + to + endRule + endZone, want: "expected a local DATE-TIME"},
		{name: "invalid DTSTART", body: id + begin + "DTSTART:bad\n" + from + to + endRule + endZone, want: "DATE-TIME"},
		{name: "invalid TZOFFSETFROM", body: id + begin + start + "TZOFFSETFROM:bad\n" + to + endRule + endZone, want: "TZOFFSETFROM"},
		{name: "invalid TZOFFSETTO", body: id + begin + start + from + "TZOFFSETTO:bad\n" + endRule + endZone, want: "TZOFFSETTO"},
		{name: "empty RRULE", body: id + begin + ruleBody + "RRULE:\n" + endRule + endZone, want: "empty RRULE"},
		{name: "invalid RRULE syntax", body: id + begin + ruleBody + "RRULE:invalid\n" + endRule + endZone, want: "expected name=value"},
		{name: "invalid RRULE month", body: id + begin + ruleBody + rrule + ";BYMONTH=bad\n" + endRule + endZone, want: "BYMONTH"},
		{name: "unsupported RRULE part", body: id + begin + ruleBody + rrule + ";UNTIL=20250309T070000Z\n" + endRule + endZone, want: "unsupported in timezone rules"},
	}
	// Check each failure independently.
	for _, tt := range tests {
		// Isolate the diagnostic for this case.
		t.Run(tt.name, func(t *testing.T) {
			// Leave the scanner just after the implicit opening marker.
			s := tsicsparser.NewICSScanner(strings.NewReader(tt.body), tt.name)
			// Parse the malformed body.
			_, err := tsicsparser.ParseTimezone(s)
			// Require an error before checking its content.
			if err == nil {
				// Report that the invalid timezone was accepted.
				t.Fatal(tserr.NilFailed("ParseTimezone"))
			}
			// Check that the parser identified the intended failure.
			if !strings.Contains(err.Error(), tt.want) {
				// Report the mismatch against the relevant diagnostic fragment.
				t.Errorf("ParseTimezone error = %q; want it to contain %q", err, tt.want)
			}
		})
	}
}

// TestParseOffset checks valid offsets and rejects incorrect signs, widths, digits, and ranges.
func TestParseOffset(t *testing.T) {
	// Include zero, minute precision, second precision, and all field limits.
	tests := []struct {
		value   string // The encoded offset.
		want    int    // The expected number of seconds on success.
		wantErr bool   // Whether parsing must fail.
	}{
		{value: "+0000", want: 0},
		{value: "+000000", want: 0},
		{value: "+0530", want: 19800},
		{value: "-0500", want: -18000},
		{value: "-000001", want: -1},
		{value: "+235959", want: 86399},
		{value: "-0000", wantErr: true},
		{value: "-000000", wantErr: true},
		{value: "+2400", wantErr: true},
		{value: "+1260", wantErr: true},
		{value: "-123460", wantErr: true},
		{value: "00530", wantErr: true},
		{value: "+530", wantErr: true},
		{value: "++530", wantErr: true},
		{value: "+05-1", wantErr: true},
		{value: "+05a0", wantErr: true},
	}
	// Run each input as a separate case.
	for _, tt := range tests {
		// Include the original spelling in failure names.
		t.Run(tt.value, func(t *testing.T) {
			// Decode the offset as the observance parser does.
			got, err := tsicsparser.ParseOffset(tt.value)
			// Validate failures without requiring a particular wording.
			if tt.wantErr {
				// Require an error for invalid values.
				if err == nil {
					// Report that the invalid offset was accepted.
					t.Error(tserr.NilFailed("ParseOffset"))
				}
				// Do not compare the result of a failed parse with a valid offset.
				return
			}
			// Stop if a valid offset was rejected.
			if err != nil {
				// Report the unexpected parse error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseOffset", Err: err}))
			}
			// Verify the sign and precision of the decoded offset.
			if got != tt.want {
				// Report the incorrect second count.
				t.Errorf("ParseOffset(%q) = %d; want %d", tt.value, got, tt.want)
			}
		})
	}
}

// TestTimezoneStringErrors checks that rejected cells result in diagnostics, not partial tables.
func TestTimezoneStringErrors(t *testing.T) {
	// Exercise both header and row errors using non-printable text.
	tests := []struct {
		name string               // The invalid cell under test.
		tz   tsicsparser.Timezone // The timezone passed directly to String.
		want string               // The diagnostic prefix.
	}{
		{name: "identifier", tz: tsicsparser.Timezone{TZID: "Test\nZone"}, want: "<error creating table:"},
		{name: "display name", tz: tsicsparser.Timezone{TZID: "Test", Rules: []tsicsparser.TimezoneRule{{TZName: "Test\nZone"}}}, want: "<error rendering timezone TZName:"},
	}
	// Verify that each invalid cell is reported.
	for _, tt := range tests {
		// Run the check with the cell name in the test output.
		t.Run(tt.name, func(t *testing.T) {
			// Render the table containing the invalid cell.
			got := tt.tz.String()
			// Require a diagnostic identifying the affected table or row.
			if !strings.HasPrefix(got, tt.want) {
				// Report the unexpected output.
				t.Errorf("Timezone.String() = %q; want prefix %q", got, tt.want)
			}
		})
	}
}

// TestRuleTypeString checks the names of recognized and unknown observance types.
func TestRuleTypeString(t *testing.T) {
	// Include both defined values and the fallback label.
	tests := []struct {
		value tsicsparser.RuleType // The value to render.
		want  string               // The expected name.
	}{
		{value: tsicsparser.Standard, want: "STANDARD"},
		{value: tsicsparser.Daylight, want: "DAYLIGHT"},
		{value: tsicsparser.RuleType(99), want: "<unknown>"},
	}
	// Check the rendered name for each value.
	for _, tt := range tests {
		// Compare the result with the expected name.
		if got := tt.value.String(); got != tt.want {
			// Report the label mismatch.
			t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "RuleType.String", Actual: got, Want: tt.want}))
		}
	}
}
