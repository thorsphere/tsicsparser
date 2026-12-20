// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import the necessary packages for testing, time handling, and custom error handling.
import (
	"testing" // For writing test cases.
	"time"    // For handling time durations.

	"github.com/thorsphere/tserr"       // For error handling.
	"github.com/thorsphere/tsicsparser" // For testing the tsicsparser package.
)

// TestParseDuration verifies that valid RFC 5545 duration forms and in-range
// boundary values produce the expected time.Duration values.
func TestParseDuration(t *testing.T) {
	// maxWholeSeconds is the greatest whole-second magnitude that fits in time.Duration.
	const maxWholeSeconds = 9223372036 * time.Second
	// Define a test case for each duration form.
	tests := []struct {
		input string        // The iCalendar duration to parse.
		want  time.Duration // The expected fixed-length duration.
	}{
		{"PT0M", 0},
		{"PT1H30M", 1*time.Hour + 30*time.Minute},
		{"P1DT2H", 24*time.Hour + 2*time.Hour},
		{"P2W", 2 * 7 * 24 * time.Hour},
		{"P1D", 24 * time.Hour},
		{"PT45S", 45 * time.Second},
		{"PT1M", time.Minute},
		{"PT1H", time.Hour},
		{"-PT1H", -1 * time.Hour},
		{"+PT15M", 15 * time.Minute},
		{"P1DT1H1M1S", 24*time.Hour + time.Hour + time.Minute + time.Second},
		{"PT1H0M2S", time.Hour + 2*time.Second},
		{"PT01M02S", time.Minute + 2*time.Second},
		{"P1DT2S", 24*time.Hour + 2*time.Second},
		{"P0W", 0},
		{"PT9223372036S", maxWholeSeconds},
		{"-PT9223372036S", -maxWholeSeconds},
		{"P106751DT23H47M16S", maxWholeSeconds},
	}
	// Loop through the tests and check if the duration matches the expected value.
	for _, tt := range tests {
		// Call the parseDuration function with the test input.
		dur, err := tsicsparser.ParseDuration(tt.input)
		// If there is an error parsing the duration, report it and continue to the next test case.
		if err != nil {
			// Identify the valid input that was rejected.
			t.Errorf("ParseDuration(%q): %v", tt.input, tserr.NilExpected(&tserr.NilExpectedArgs{Op: "ParseDuration", Err: err}))
			// Avoid reporting a second failure for the same input.
			continue
		}
		// Check if the parsed duration matches the expected value.
		if dur != tt.want {
			// If the duration does not match, report an error with details.
			t.Errorf("ParseDuration(%q) = %v, want %v", tt.input, dur, tt.want)
		}
	}
}

// TestParseDurationErr verifies that malformed and overflowing durations return
// an error and no partial duration.
func TestParseDurationErr(t *testing.T) {
	// Define invalid duration strings that should be rejected.
	invalid := []string{
		"",                       // empty
		"P",                      // no components
		"PT",                     // no components
		"-P",                     // no components
		"PD",                     // no digits
		"P1",                     // no unit
		"1H",                     // missing 'P'
		"PT1X",                   // invalid unit
		"P1H",                    // 'H' before 'T'
		"PT1D",                   // 'D' in time section
		"P1DT",                   // empty time section after days
		"PTT1H",                  // consecutive time separators
		"PT1HT2M",                // repeated time separator after hours
		"P1WT1H",                 // weeks mixed with time
		"P1W2D",                  // weeks mixed with days
		"P1D2W",                  // days mixed with weeks
		"P1D2D",                  // repeated days
		"PT1H2H",                 // repeated hours
		"PT1M2M",                 // repeated minutes
		"PT1S2S",                 // repeated seconds
		"PT1M2H",                 // out-of-order hours
		"PT1S2M",                 // out-of-order minutes
		"PT1H2S",                 // missing minutes between hours and seconds
		"PT1.5S",                 // fractional seconds
		"PT9223372036854775808S", // component number overflow
		"PT9223372037S",          // component multiplication overflow
		"-PT9223372037S",         // negative duration overflow
		"P99999999W",             // week multiplication overflow
		"P106751DT23H47M17S",     // cumulative overflow
	}
	// Loop through the invalid inputs and check that they return an error.
	for _, in := range invalid {
		// Capture both results to check the failure contract.
		dur, err := tsicsparser.ParseDuration(in)
		// Require an error for each invalid input.
		if err == nil {
			// If no error is returned for an invalid input, report a failure.
			t.Errorf("ParseDuration(%q): %v", in, tserr.NilFailed("ParseDuration"))
		}
		// Reject a partially accumulated duration on failure.
		if dur != 0 {
			// Identify the input that returned a partial value.
			t.Errorf("ParseDuration(%q) = %v, want 0 on error", in, dur)
		}
	}
}
