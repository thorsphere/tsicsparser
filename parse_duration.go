// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import the necessary packages for formatting, mathematical operations, string conversion,
// time handling, and custom error handling.
import (
	"fmt"     // For formatting error messages
	"math"    // For the maximum int64 value.
	"strconv" // For parsing decimal component values.
	"time"    // For handling time durations.

	"github.com/thorsphere/tserr" // Custom error handling package for the project
)

// parseDuration returns the fixed-length time.Duration represented by s under
// RFC 5545 §3.3.6, with days and weeks counted as 24 hours and seven days.
// It returns an error for invalid syntax or a value outside the time.Duration range.
func parseDuration(s string) (time.Duration, error) {
	// Require input before examining the optional sign.
	if len(s) == 0 {
		// Report the missing duration.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration", Value: s, Detail: "empty duration"})
	}
	// Default to a positive duration.
	sign := time.Duration(1)
	// Preserve the source text for errors that describe the entire duration.
	original := s
	// Handle the optional sign before checking for the prefix.
	switch s[0] {
	case '+':
		// Consume the explicit positive sign.
		s = s[1:]
	case '-':
		// Apply the negative sign after accumulating the magnitude.
		sign = -1
		// Consume the explicit negative sign.
		s = s[1:]
	}
	// Require the duration prefix immediately after the optional sign.
	if len(s) == 0 || s[0] != 'P' {
		// Report the invalid prefix with the complete input.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration", Value: original, Detail: "expected 'P' prefix"})
	}
	// Consume the duration prefix.
	s = s[1:]
	// Reject a prefix with no components.
	if len(s) == 0 {
		// Report the missing component.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration", Value: original, Detail: "no components after 'P'"})
	}
	// maxDuration is the largest nonnegative magnitude; whole seconds cannot
	// represent the one extra nanosecond available on the negative side.
	const maxDuration = time.Duration(math.MaxInt64)
	// Track the unsigned total and the last accepted grammar symbol.
	var (
		dur      time.Duration // The total magnitude accumulated so far.
		previous byte          // The last unit or 'T'; zero means neither has been seen.
	)
	// Consume each component, including the time separator if present.
	for len(s) > 0 {
		// A time section may appear on its own or after a day component.
		if s[0] == 'T' {
			// Reject repeated or misplaced separators and empty time sections.
			if (previous != 0 && previous != 'D') || len(s) == 1 {
				// Report the invalid time section with the complete input.
				return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration", Value: original, Detail: "unexpected 'T' or missing time component after 'T'"})
			}
			// Expect a time component next.
			previous = 'T'
			// Consume the time separator.
			s = s[1:]
			// Start the next iteration at the first time component.
			continue
		}
		// Find the run of digits forming the next number.
		i := 0
		// Loop through the string to find the end of the number substring.
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			// Include the next digit.
			i++
		}
		// If no digits were found, return an error indicating an invalid duration format.
		if i == 0 {
			// Report the missing component number.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration component", Value: s, Detail: "expected number"})
		}
		// Parse with a fixed width so the supported range is independent of int size.
		n, err := strconv.ParseInt(s[:i], 10, 64)
		// Reject numbers outside the component integer range.
		if err != nil {
			// Report the component whose number could not be represented.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration number", Value: s[:i], Detail: err.Error()})
		}
		// Strip the number from the string for the next iteration.
		s = s[i:]
		// If the string is empty after the number, return an error indicating a missing unit.
		if len(s) == 0 {
			// Report the missing unit after the number.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration", Detail: "missing unit"})
		}
		// The next character is the unit (W, D, H, M, S).
		unit := s[0]
		// Strip the unit character from the string for the next iteration.
		s = s[1:]
		// Determine the magnitude of an accepted unit for the overflow checks.
		var unitDur time.Duration
		// Match only RFC 5545 transitions: a week stands alone, and seconds
		// following hours require an explicit minute component.
		switch {
		case unit == 'W' && previous == 0 && len(s) == 0:
			// Convert a standalone week to a fixed length.
			unitDur = 7 * 24 * time.Hour
		case unit == 'D' && previous == 0:
			// Convert a day to a fixed length.
			unitDur = 24 * time.Hour
		case unit == 'H' && previous == 'T':
			// Allow hours only at the beginning of the time section.
			unitDur = time.Hour
		case unit == 'M' && (previous == 'T' || previous == 'H'):
			// Allow minutes first or after hours.
			unitDur = time.Minute
		case unit == 'S' && (previous == 'T' || previous == 'M'):
			// Allow seconds first or after minutes.
			unitDur = time.Second
		default:
			// Report an unknown unit or one that is invalid at this position.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration unit", Value: string(unit), Detail: "unrecognized unit or invalid component order"})
		}
		// --- Overflow guards ---
		// time.Duration is an int64 of nanoseconds, so very large component
		// values (e.g. "P99999999W") would silently wrap without these checks.
		//
		// 1) n * unitDur must fit in a time.Duration. Since unitDur > 0 for
		//    every valid unit, maxDuration/unitDur is the largest n that
		//    stays in range. Comparing in time.Duration space avoids any
		//    dependence on the platform width of `int`.
		if time.Duration(n) > maxDuration/unitDur {
			// Report overflow before multiplying the component.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration component", Value: fmt.Sprintf("%d%c", n, unit), Detail: "duration overflow: exceeds maximum representable time.Duration"})
		}
		// Compute the contribution of this component to the total duration.
		contribution := time.Duration(n) * unitDur
		// 2) The running total dur + contribution must also fit. maxDuration-dur
		//    is the remaining headroom (both dur and contribution are
		//    non-negative at this point).
		if contribution > maxDuration-dur {
			// Report overflow before adding the component to the total.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "duration", Detail: "duration overflow: cumulative duration exceeds maximum representable time.Duration"})
		}
		// Accumulate the validated component.
		dur += contribution
		// Record which unit may precede the next component.
		previous = unit
	}
	// Return the parsed duration.
	return sign * dur, nil
}
