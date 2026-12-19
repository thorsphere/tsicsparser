// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import packages for parsing rule parts and reporting errors.
import (
	"strconv" // Import the strconv package to parse month numbers.
	"strings" // Import the strings package to split recurrence rules.

	"github.com/thorsphere/tserr" // Import the tserr package to report invalid rules.
)

// RRule represents a supported yearly timezone transition rule.
// The zero value does not describe a valid rule.
type RRule struct {
	Freq    string // Freq is YEARLY for a supported transition rule.
	ByMonth int    // ByMonth is 1–12, or 0 to use the DTSTART month.
	ByDay   string // ByDay is a single ordinal weekday, such as "1SU" or "-1SU".
}

// parseRRule returns the yearly timezone transition rule encoded in s, or an error
// if s contains invalid values or parts other than FREQ, BYMONTH, and BYDAY.
func parseRRule(s string) (*RRule, error) {
	// Keep the zero month as the sentinel for the DTSTART fallback.
	var rrule RRule
	// Validate the parts represented by RRule and reject any others.
	err := walkRRule(s, func(name, value string) error {
		// Interpret only the fields used by timezone conversion.
		switch name {
		case "FREQ":
			// Reject frequencies that would otherwise be evaluated as yearly.
			if value != "YEARLY" {
				// Explain the supported frequency.
				return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE FREQ", Value: value, Detail: "timezone rules require YEARLY"})
			}
			// Record the supported frequency.
			rrule.Freq = value
		case "BYMONTH":
			// Parse one unsigned month rather than an RFC BYMONTH list.
			month, err := strconv.ParseUint(value, 10, 8)
			// Reject invalid months, including explicit zero, which means omission internally.
			if err != nil || len(value) > 2 || month < 1 || month > 12 {
				// Report the single-month subset.
				return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE BYMONTH", Value: value, Detail: "expected a single month from 1 to 12"})
			}
			// Record the validated month.
			rrule.ByMonth = int(month)
		case "BYDAY":
			// Parse one ordinal weekday using the same parser as timezone conversion.
			ordinal, _, err := parseByDay(value)
			// Propagate invalid weekday or ordinal syntax.
			if err != nil {
				// Keep the weekday parser's error details.
				return err
			}
			// Count the ordinal digits and weekday letters without an optional sign.
			unsigned := strings.TrimLeft(value, "+-")
			// Reject ordinals that cannot identify any weekday in a single month.
			if len(unsigned) > 4 || ordinal == 0 || ordinal < -5 || ordinal > 5 {
				// Report the supported ordinal range.
				return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE BYDAY", Value: value, Detail: "expected one weekday with an ordinal from -5 to -1 or 1 to 5"})
			}
			// Preserve the weekday as written.
			rrule.ByDay = value
		default:
			// Reject unsupported parts rather than computing transitions without them.
			return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE part", Value: name, Detail: "unsupported in timezone rules"})
		}
		// Continue to the next part.
		return nil
	})
	// Do not return a partially parsed rule on error.
	if err != nil {
		// Propagate the offending part's error.
		return nil, err
	}
	// Require the fields that determine the supported transition pattern.
	if rrule.Freq == "" || rrule.ByDay == "" {
		// Explain which fields must be supplied.
		return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE", Detail: "timezone rules require FREQ and BYDAY"})
	}
	// Return the validated transition pattern.
	return &rrule, nil
}

// validateRRule returns an error if s fails basic event RRULE syntax checks.
// It checks FREQ, UNTIL, COUNT, and INTERVAL without validating BY* values or
// checking whether the rule is consistent with DTSTART.
func validateRRule(s string) error {
	// Track the required frequency and mutually exclusive end conditions.
	var hasFreq, hasUntil, hasCount bool
	// Validate each supported value without transforming it.
	err := walkRRule(s, func(name, value string) error {
		// Leave BY* and unknown values to the caller that expands the rule.
		switch name {
		case "FREQ":
			// Recognize the seven RFC 5545 frequencies.
			switch value {
			case "SECONDLY", "MINUTELY", "HOURLY", "DAILY", "WEEKLY", "MONTHLY", "YEARLY":
				// Record the valid frequency.
				hasFreq = true
			default:
				// Reject any unrecognized frequency.
				return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE FREQ", Value: value, Detail: "unrecognized frequency"})
			}
		case "UNTIL":
			// Accept a DATE-TIME or a date-only value.
			if _, _, err := parseICSDateTime(value); err != nil {
				// Try the date-only form if DATE-TIME parsing fails.
				if _, err := parseICSDate(value); err != nil {
					// Reject values that match neither form.
					return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE UNTIL", Value: value, Detail: "expected DATE or DATE-TIME"})
				}
			}
			// Record the presence of a valid end date.
			hasUntil = true
		case "COUNT", "INTERVAL":
			// Require a positive decimal integer without imposing a machine-sized limit.
			if !isPositiveRRuleInteger(value) {
				// Report which numeric rule part is invalid.
				return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE " + name, Value: value, Detail: "expected a positive decimal integer"})
			}
			// Record whether the numeric part sets an occurrence limit.
			hasCount = hasCount || name == "COUNT"
		}
		// Continue checking the remaining parts.
		return nil
	})
	// Stop when a part fails syntax or value validation.
	if err != nil {
		// Propagate the offending part's error.
		return err
	}
	// Require exactly one FREQ; the walker already rejects duplicates.
	if !hasFreq {
		// Report the missing frequency.
		return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE", Detail: "missing required FREQ"})
	}
	// Reject rules with two competing end conditions.
	if hasUntil && hasCount {
		// Report the mutually exclusive parts.
		return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE", Detail: "must not contain both UNTIL and COUNT"})
	}
	// Accept the original rule without expanding it.
	return nil
}

// walkRRule returns an error for malformed or repeated parts in s, or the first
// error returned by visit for a part.
func walkRRule(s string, visit func(name, value string) error) error {
	// Distinguish an empty rule from a malformed part in a nonempty rule.
	if s == "" {
		// Report that no rule was provided.
		return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE", Detail: "empty RRULE"})
	}
	// Track names already visited; RFC 5545 allows each part at most once.
	seen := make(map[string]struct{})
	// Visit parts in input order without allocating a slice of them.
	for part := range strings.SplitSeq(s, ";") {
		// Split the part at its name/value delimiter.
		name, value, ok := strings.Cut(part, "=")
		// Require one delimiter and a nonempty name and value.
		if !ok || name == "" || value == "" || strings.Contains(value, "=") {
			// Report the malformed part.
			return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE part", Value: part, Detail: "expected name=value"})
		}
		// Check for a previous part with the same name.
		if _, duplicate := seen[name]; duplicate {
			// Report the repeated part before it can override a value.
			return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "RRULE part", Value: name, Detail: "duplicate part"})
		}
		// Record this name before visiting the next part.
		seen[name] = struct{}{}
		// Apply the event or timezone checks for this part.
		if err := visit(name, value); err != nil {
			// Preserve the specific validation error.
			return err
		}
	}
	// Confirm that each part was visited successfully.
	return nil
}

// isPositiveRRuleInteger reports whether s contains only ASCII digits and at
// least one nonzero digit.
func isPositiveRRuleInteger(s string) bool {
	// Track whether the digits encode a nonzero value.
	var nonzero bool
	// Inspect every byte without converting the number.
	for i := range len(s) {
		// Read the next candidate digit.
		digit := s[i]
		// Reject anything other than ASCII decimal digits.
		if digit < '0' || digit > '9' {
			// Reject signs, whitespace, and nondecimal input.
			return false
		}
		// Record whether any digit makes the integer positive.
		nonzero = nonzero || digit != '0'
	}
	// Reject both the empty string and all-zero values.
	return nonzero
}
