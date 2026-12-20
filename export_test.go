// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// ParseTimezone and the aliases below expose parser internals to external tests.
var (
	ParseTimezone       = parseTimezone       // Parse a VTIMEZONE component.
	ParseProdId         = parseProdID         // Parse a calendar product identifier.
	ParseWeekday        = parseWeekday        // Decode a two-letter weekday.
	ParseByDay          = parseByDay          // Decode a BYDAY ordinal and weekday.
	NthWeekday          = nthWeekday          // Find the day of month described by BYDAY.
	SplitKeyParams      = splitKeyParams      // Separate a property name from its parameters.
	SplitKeyValue       = splitKeyValue       // Separate the raw property key and value.
	UnescapeText        = unescapeText        // Decode a TEXT property value.
	TransitionTime      = transitionTime      // Compute a timezone rule's local transition time.
	ConvertToUTC        = convertToUTC        // Resolve a local time to its UTC instant.
	ParseDuration       = parseDuration       // Decode a fixed-length iCalendar duration.
	ParseDTValue        = parseDTValue        // Decode a date or date-time as a UTC instant.
	ParseEvent          = parseEvent          // Parse a VEVENT component.
	ParseCalendar       = parseCalendar       // Parse the first complete VCALENDAR component.
	CollectRawBlock     = collectRawBlock     // Collect nonempty unfolded lines from a component.
	ParseBufferedEvents = parseBufferedEvents // Append buffered events to a calendar in input order.
	ParseICSDate        = parseICSDate        // Decode a date as midnight UTC.
	ParseOffset         = parseOffset         // Decode a UTC offset into seconds.
	ParseRRule          = parseRRule          // Parse a timezone transition rule.
	ValidateRRule       = validateRRule       // Check event recurrence rule syntax.
)

// ExportReadLine returns the next physical line from s and reports whether one was read.
func (s *ICSScanner) ExportReadLine() (string, bool) {
	// Forward the physical line and read status to the external test.
	return s.readLine()
}
