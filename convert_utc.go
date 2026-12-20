// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import packages for date arithmetic, weekday parsing, and error reporting.
import (
	"fmt"     // Import fmt to format error details.
	"strconv" // Import strconv to parse weekday ordinals.
	"strings" // Import strings to normalize weekday abbreviations.
	"time"    // Import time to calculate dates and apply UTC offsets.

	"github.com/thorsphere/tserr" // Import tserr to report invalid timezone data.
)

// convertToUTC returns the UTC instant for localTime, whose wall-clock fields
// are stored in time.UTC, using the last observance of each type in tz.
// It returns an error if tzid does not identify tz or if the selected rules
// cannot provide an offset. A single selected rule supplies its TZOffsetTo
// unconditionally; a pair must agree on the offsets before and after each
// transition. For a pair, RFC 5545 §3.3.5 resolves skipped times using the
// offset before the jump and repeated times to their first occurrence.
// Coincident transitions use the daylight offset all year.
func convertToUTC(localTime time.Time, tzid string, tz Timezone) (time.Time, error) {
	// Return an error if the TZID is empty.
	if tzid == "" {
		return localTime, tserr.Empty("TZID")
	}
	// Return an error if the TZID does not match the timezone's TZID.
	if tzid != tz.TZID {
		return localTime, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "TZID", Value: tzid, Detail: fmt.Sprintf("TZID mismatch: %s != %s", tzid, tz.TZID)})
	}
	// Return an error if the timezone has no rules.
	if len(tz.Rules) == 0 {
		return localTime, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "timezone", Value: tzid, Detail: "no rules in timezone"})
	}
	// Track the last observance of each supported type.
	var daylightRule, standardRule *TimezoneRule
	// Visit the observances in declaration order.
	for i := range tz.Rules {
		// Reference the current observance without copying it.
		rule := &tz.Rules[i]
		// Ignore unrecognized observance types.
		switch rule.Type {
		case Daylight:
			// Replace any previously selected daylight observance.
			daylightRule = rule
		case Standard:
			// Replace any previously selected standard observance.
			standardRule = rule
		}
	}
	// A single observance is treated as a fixed offset.
	switch {
	case daylightRule == nil && standardRule == nil:
		// Reject a timezone with no recognized observance.
		return localTime, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "timezone", Value: tzid, Detail: "no daylight and no standard rule in timezone"})
	case daylightRule == nil:
		// Use standard time year-round.
		return localTime.Add(-time.Duration(standardRule.TZOffsetTo) * time.Second), nil
	case standardRule == nil:
		// Use daylight time year-round.
		return localTime.Add(-time.Duration(daylightRule.TZOffsetTo) * time.Second), nil
	}
	// Check that the daylight transition starts from the standard offset.
	if daylightRule.TZOffsetFrom != standardRule.TZOffsetTo {
		// Report the inconsistent offset pair.
		return localTime, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "timezone offsets", Value: tzid, Detail: fmt.Sprintf("DAYLIGHT TZOffsetFrom (%d) != STANDARD TZOffsetTo (%d)", daylightRule.TZOffsetFrom, standardRule.TZOffsetTo)})
	}
	// Check that the standard transition starts from the daylight offset.
	if standardRule.TZOffsetFrom != daylightRule.TZOffsetTo {
		// Report the inconsistent offset pair.
		return localTime, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "timezone offsets", Value: tzid, Detail: fmt.Sprintf("STANDARD TZOffsetFrom (%d) != DAYLIGHT TZOffsetTo (%d)", standardRule.TZOffsetFrom, daylightRule.TZOffsetTo)})
	}
	// Evaluate both transitions in the event's local calendar year.
	year := localTime.Year()
	// Find the daylight transition in that year.
	daylight, err := transitionTime(*daylightRule, year)
	// Check whether the daylight recurrence can provide a date.
	if err != nil {
		// Propagate the transition error.
		return localTime, err
	}
	// Find the standard transition in that year.
	standard, err := transitionTime(*standardRule, year)
	// Check whether the standard recurrence can provide a date.
	if err != nil {
		// Propagate the transition error.
		return localTime, err
	}
	// Start with the ordering typical of the northern hemisphere.
	first, second := daylight, standard
	// Keep each offset paired with its transition.
	firstOffset, secondOffset := daylightRule.TZOffsetTo, standardRule.TZOffsetTo
	// Reverse the order if standard comes first, including ties for compatibility.
	if !daylight.Before(standard) {
		// Put the standard transition first.
		first, second = standard, daylight
		// Put the standard offset first as well.
		firstOffset, secondOffset = secondOffset, firstOffset
	}

	// The second offset applies both before the first transition and from the second onward.
	offset := secondOffset
	// The first offset applies only in the half-open interval between transitions.
	if !localTime.Before(first) && localTime.Before(second) {
		// Use the offset in effect after the first transition.
		offset = firstOffset
	}

	// In a reciprocal pair, only the observance with the larger TZOffsetTo can advance the clock.
	forward, forwardRule, backwardRule := daylight, daylightRule, standardRule
	// Check for a forward jump into standard time rather than daylight time.
	if standardRule.TZOffsetTo > daylightRule.TZOffsetTo {
		// Use the standard transition as the possible gap start.
		forward, forwardRule, backwardRule = standard, standardRule, daylightRule
	}
	// Compute the size of the gap from the actual offset change.
	gap := time.Duration(forwardRule.TZOffsetTo-forwardRule.TZOffsetFrom) * time.Second
	// Leave equal offsets and coincident transitions unchanged.
	if gap > 0 && !daylight.Equal(standard) {
		// For this wall time to be skipped, a gap must start in (localTime-gap, localTime].
		lowerBound := localTime.Add(-gap)
		// Check the preceding year only if its gap could reach this wall time.
		if forward.After(localTime) && lowerBound.Year() < year {
			// The pattern may have no occurrence in the preceding year, such as a fifth weekday.
			previous, err := transitionTime(*forwardRule, year-1)
			// Use only a preceding transition whose gap extends past this wall time.
			if err == nil && previous.After(lowerBound) {
				// Check whether the preceding transition also coincided with the opposite rule.
				opposite, err := transitionTime(*backwardRule, year-1)
				// A missing opposite occurrence cannot cancel the forward gap.
				if err != nil || !previous.Equal(opposite) {
					// Include the gap that carries over from the preceding year.
					forward = previous
				}
			}
		}
		// Use the old offset within the gap, but not at its first valid time afterward.
		if forward.After(lowerBound) && !forward.After(localTime) {
			// Interpret the skipped local time using the offset before the jump.
			offset = forwardRule.TZOffsetFrom
		}
	}

	// Apply the offset to convert local time to UTC.
	return localTime.Add(-time.Duration(offset) * time.Second), nil
}

// transitionTime returns rule's local transition in year, or an error if the
// date does not exist. It preserves the time of day from DTSTART. When RRULE
// is absent it repeats DTSTART's month and day for compatibility, rather than
// treating DTSTART as a one-time transition as RFC 5545 specifies.
func transitionTime(rule TimezoneRule, year int) (time.Time, error) {
	// Use the DTSTART date as a template when no RRULE is present.
	if rule.RRule == nil {
		// Check whether DTSTART already falls in the requested year.
		if year == rule.DTStart.Year() {
			// Return the original value without rebuilding the date.
			return rule.DTStart, nil
		}
		// Rebuild the date in the requested year at the same wall time.
		result := time.Date(year,
			rule.DTStart.Month(),
			rule.DTStart.Day(),
			rule.DTStart.Hour(),
			rule.DTStart.Minute(),
			rule.DTStart.Second(),
			rule.DTStart.Nanosecond(),
			time.UTC)
		// Detect normalization of February 29 into March in a non-leap year.
		if result.Month() != rule.DTStart.Month() {
			// Reject the missing date rather than returning the normalized date.
			return time.Time{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{
				F: "fixed transition", Value: rule.DTStart.Format("2006-01-02"),
				Detail: fmt.Sprintf("does not exist in year %d (day %d of %s out of bounds)", year, rule.DTStart.Day(), rule.DTStart.Month()),
			})
		}
		// Return the transition in the requested year.
		return result, nil
	}
	// Determine the month from the RRULE's ByMonth field.
	month := time.Month(rule.RRule.ByMonth)
	// If the RRULE's BYMONTH is missing (0), fall back to the month from DTSTART.
	// This preserves the library's legacy interpretation of an omitted BYMONTH.
	if month == 0 {
		month = rule.DTStart.Month()
	}
	// Compute the day-of-month for the Nth occurrence of the weekday in that month.
	day, err := nthWeekday(year, month, rule.RRule.ByDay)
	// If the Nth occurrence is out of bounds, return an error.
	if err != nil {
		return time.Time{}, err
	}
	// Preserve the complete wall-clock time, including any fractional second.
	return time.Date(year, month, day,
		rule.DTStart.Hour(), rule.DTStart.Minute(), rule.DTStart.Second(), rule.DTStart.Nanosecond(), time.UTC), nil
}

// nthWeekday returns the day of month in year and month described by byDay,
// or an error if byDay does not identify a single occurrence in that month.
// The ordinal counts from the start ("2SU") or the end ("-1SU") of the month.
func nthWeekday(year int, month time.Month, byDay string) (int, error) {
	// Reject a month that time.Date would normalize into another year.
	if month < time.January || month > time.December {
		// Report the out-of-range month number.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "BYMONTH", Value: strconv.Itoa(int(month)), Detail: "expected a month from 1 to 12"})
	}
	// Parse the ordinal and weekday abbreviation from the BYDAY value.
	ordinal, wd, err := parseByDay(byDay)
	// If there is an error parsing the BYDAY value, return zero and the error.
	if err != nil {
		// Preserve the parser's error detail.
		return 0, err
	}
	// Reject a weekday with no usable ordinal.
	if ordinal == 0 {
		// A timezone rule must select a single occurrence in the month.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "BYDAY", Value: byDay, Detail: "expected a nonzero weekday ordinal inside VTIMEZONE"})
	}
	// Reject impossible ordinals before multiplying them by seven.
	if ordinal < -5 || ordinal > 5 {
		// A month contains at most five occurrences of any weekday.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "BYDAY", Value: byDay, Detail: "weekday ordinal must be between -5 and 5"})
	}

	// Find the last day of the requested month.
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	// Record the month's length for the reverse count and the bounds check.
	lastDay := last.Day()
	// Hold the computed day of month until it can be checked.
	var day int
	// Count positive ordinals forward from the start of the month.
	if ordinal > 0 {
		// Anchor the count on the first day of the month.
		first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
		// Find the first occurrence of wd.
		offset := (int(wd) - int(first.Weekday()) + 7) % 7
		// Advance by one week for each additional occurrence.
		day = 1 + offset + (ordinal-1)*7
	} else {
		// Count negative ordinals backward from the end of the month.
		offset := (int(last.Weekday()) - int(wd) + 7) % 7
		// Move back by one week for each additional occurrence.
		day = lastDay - offset + (ordinal+1)*7
	}
	// Reject an occurrence that would fall outside the requested month.
	if day < 1 || day > lastDay {
		// Report the nonexistent occurrence without normalizing it.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "BYDAY", Value: byDay, Detail: fmt.Sprintf("occurrence %d out of bounds for %s %d", ordinal, month, year)})
	}
	// Return the valid day of month.
	return day, nil
}

// parseByDay returns the ordinal and weekday in byDay, or an error for an
// unrecognized weekday or a malformed ordinal prefix. A bare weekday returns
// ordinal zero. On error the ordinal is zero and the weekday is meaningful
// only if its abbreviation parsed successfully.
func parseByDay(byDay string) (int, time.Weekday, error) {
	// Require at least two bytes for the weekday abbreviation.
	if len(byDay) < 2 {
		// Reject the short input before slicing it.
		return 0, 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "BYDAY", Value: byDay, Detail: "missing two-letter weekday"})
	}
	// Parse the weekday abbreviation.
	wd, err := parseWeekday(byDay[len(byDay)-2:])
	// Stop if the abbreviation is not recognized.
	if err != nil {
		// Return zero values with the weekday error.
		return 0, 0, err
	}
	// A bare weekday has no ordinal to parse.
	if len(byDay) == 2 {
		// Return zero for the omitted ordinal.
		return 0, wd, nil
	}
	// Take everything before the weekday as the ordinal prefix.
	prefix := byDay[:len(byDay)-2]
	// Parse the signed ordinal.
	ordinal, err := strconv.Atoi(prefix)
	// Reject malformed or out-of-range integers.
	if err != nil {
		// Preserve the parsed weekday even though the ordinal is unavailable.
		return 0, wd, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "BYDAY", Value: byDay, Detail: fmt.Sprintf("invalid ordinal prefix: %s", prefix)})
	}
	// Return the parsed ordinal and weekday.
	return ordinal, wd, nil
}

// parseWeekday returns the weekday encoded by the case-insensitive two-letter
// abbreviation s, or an error if s is not recognized.
func parseWeekday(s string) (time.Weekday, error) {
	// Switch on the weekday string to determine the corresponding time.Weekday.
	switch strings.ToUpper(s) {
	case "SU":
		// Resolve Sunday.
		return time.Sunday, nil
	case "MO":
		// Resolve Monday.
		return time.Monday, nil
	case "TU":
		// Resolve Tuesday.
		return time.Tuesday, nil
	case "WE":
		// Resolve Wednesday.
		return time.Wednesday, nil
	case "TH":
		// Resolve Thursday.
		return time.Thursday, nil
	case "FR":
		// Resolve Friday.
		return time.Friday, nil
	case "SA":
		// Resolve Saturday.
		return time.Saturday, nil
	default:
		// Reject unknown abbreviations.
		return -1, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "weekday", Value: s, Detail: "unrecognized weekday code"})
	}
}
