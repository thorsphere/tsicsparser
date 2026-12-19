// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import packages for testing recurrence parsing and reporting failures.
import (
	"testing" // Import the testing package for table-driven subtests.

	"github.com/thorsphere/tserr"       // Import the tserr package for error assertions.
	"github.com/thorsphere/tsicsparser" // Import the tsicsparser package for test-only recurrence aliases.
)

// TestParseRRule checks supported and rejected timezone transition patterns.
func TestParseRRule(t *testing.T) {
	// Define accepted patterns, invalid values, and unsupported parts.
	tests := []struct {
		name string             // The subtest name.
		rule string             // The input recurrence rule.
		want *tsicsparser.RRule // The expected rule, or nil if parsing must fail.
	}{
		{name: "explicit month", rule: "BYMONTH=03;FREQ=YEARLY;BYDAY=+2SU", want: &tsicsparser.RRule{Freq: "YEARLY", ByMonth: 3, ByDay: "+2SU"}},
		{name: "omitted month", rule: "FREQ=YEARLY;BYDAY=-1SU", want: &tsicsparser.RRule{Freq: "YEARLY", ByDay: "-1SU"}},
		{name: "unsupported UNTIL", rule: "FREQ=YEARLY;BYMONTH=3;BYDAY=2SU;UNTIL=20250309T070000Z"},
		{name: "unsupported BYMONTHDAY", rule: "FREQ=YEARLY;BYMONTH=3;BYDAY=2SU;BYMONTHDAY=8,9,10"},
		{name: "unsupported INTERVAL", rule: "FREQ=YEARLY;BYMONTH=3;BYDAY=2SU;INTERVAL=2"},
		{name: "unsupported extension", rule: "FREQ=YEARLY;BYMONTH=3;BYDAY=2SU;X-EXAMPLE=hello"},
		{name: "missing frequency", rule: "BYMONTH=3;BYDAY=2SU"},
		{name: "missing weekday", rule: "FREQ=YEARLY;BYMONTH=3"},
		{name: "non-yearly frequency", rule: "FREQ=MONTHLY;BYMONTH=3;BYDAY=2SU"},
		{name: "duplicate month", rule: "FREQ=YEARLY;BYMONTH=3;BYMONTH=4;BYDAY=2SU"},
		{name: "zero month", rule: "FREQ=YEARLY;BYMONTH=0;BYDAY=2SU"},
		{name: "month out of range", rule: "FREQ=YEARLY;BYMONTH=13;BYDAY=2SU"},
		{name: "month list", rule: "FREQ=YEARLY;BYMONTH=3,4;BYDAY=2SU"},
		{name: "signed month", rule: "FREQ=YEARLY;BYMONTH=+3;BYDAY=2SU"},
		{name: "month too many digits", rule: "FREQ=YEARLY;BYMONTH=003;BYDAY=2SU"},
		{name: "weekday list", rule: "FREQ=YEARLY;BYDAY=2MO,2SU"},
		{name: "weekday without ordinal", rule: "FREQ=YEARLY;BYDAY=SU"},
		{name: "weekday ordinal out of range", rule: "FREQ=YEARLY;BYDAY=-6SU"},
		{name: "weekday ordinal too many digits", rule: "FREQ=YEARLY;BYDAY=002SU"},
		{name: "unknown weekday", rule: "FREQ=YEARLY;BYDAY=2ZZ"},
	}
	// Exercise each supported pattern and rejection path.
	for _, tt := range tests {
		// Run each case with its own failure context.
		t.Run(tt.name, func(t *testing.T) {
			// Parse the timezone rule without requiring a full calendar.
			got, err := tsicsparser.ParseRRule(tt.rule)
			// Check error cases without dereferencing the result.
			if tt.want == nil {
				// Require an error for unsupported rules.
				if err == nil {
					// Report unexpected success.
					t.Error(tserr.NilFailed("ParseRRule"))
				}
				// Ensure failures discard partial results.
				if got != nil {
					// Report any partially parsed value.
					t.Errorf("ParseRRule(%q) = %+v; want nil", tt.rule, got)
				}
				// Skip successful result assertions for this case.
				return
			}
			// Require successful parsing for supported patterns.
			if err != nil {
				// Report the unexpected error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseRRule", Err: err}))
			}
			// Compare every parsed field, guarding against a nil result.
			if got == nil || *got != *tt.want {
				// Report the difference from the expected rule.
				t.Errorf("ParseRRule(%q) = %+v; want %+v", tt.rule, got, tt.want)
			}
		})
	}
}

// TestValidateRRule checks event syntax without expanding recurrence rules.
func TestValidateRRule(t *testing.T) {
	// Cover shared rule structure and the event-specific value checks.
	tests := []struct {
		name    string // The subtest name.
		rule    string // The input recurrence rule.
		wantErr bool   // Whether validation must fail.
	}{
		{name: "date until", rule: "UNTIL=20250401;FREQ=DAILY"},
		{name: "local datetime until", rule: "FREQ=DAILY;UNTIL=20250401T120000"},
		{name: "positive numeric parts", rule: "FREQ=WEEKLY;BYDAY=MO,WE;COUNT=0010;INTERVAL=2"},
		{name: "month day filter", rule: "FREQ=YEARLY;BYMONTH=3;BYMONTHDAY=8,9,10"},
		{name: "large count", rule: "FREQ=DAILY;COUNT=18446744073709551616"},
		{name: "unknown event part", rule: "FREQ=DAILY;X-EXAMPLE=hello"},
		{name: "duplicate frequency", rule: "FREQ=WEEKLY;FREQ=DAILY", wantErr: true},
		{name: "duplicate BYDAY", rule: "FREQ=WEEKLY;BYDAY=MO;BYDAY=TU", wantErr: true},
		{name: "empty name", rule: "FREQ=DAILY;=value", wantErr: true},
		{name: "empty value", rule: "FREQ=DAILY;BYDAY=", wantErr: true},
		{name: "extra delimiter", rule: "FREQ=DAILY;BYDAY=MO=TU", wantErr: true},
		{name: "trailing semicolon", rule: "FREQ=DAILY;", wantErr: true},
		{name: "zero count", rule: "FREQ=DAILY;COUNT=00", wantErr: true},
		{name: "signed count", rule: "FREQ=DAILY;COUNT=-1", wantErr: true},
		{name: "nonnumeric count", rule: "FREQ=DAILY;COUNT=two", wantErr: true},
		{name: "fractional interval", rule: "FREQ=DAILY;INTERVAL=1.5", wantErr: true},
	}
	// Check whether each rule is accepted without interpreting its BY* parts.
	for _, tt := range tests {
		// Run each case with its own failure context.
		t.Run(tt.name, func(t *testing.T) {
			// Validate the event rule directly.
			err := tsicsparser.ValidateRRule(tt.rule)
			// Require an error for invalid rules.
			if tt.wantErr && err == nil {
				// Report unexpected success.
				t.Error(tserr.NilFailed("ValidateRRule"))
			}
			// Require valid rules to pass.
			if !tt.wantErr && err != nil {
				// Report the unexpected error.
				t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ValidateRRule", Err: err}))
			}
		})
	}
}
