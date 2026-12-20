// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package tsicsparser is a minimalist parser for economic calendars.
// It extracts events timezone-safely from ICS (RFC 5545) streams into
// clean UTC Go types.
//
// The entry point is Parse, which reads an ICS stream from any io.Reader
// and returns its first Calendar with the supported metadata, declared
// timezones, and events with all times converted to UTC.
//
// Package contents:
//
//   - parse.go          Parse: the public entry point.
//   - scanner.go        ICSScanner: line reading with RFC 5545 §3.1
//     line unfolding and UTF-8 BOM stripping, leaving escapes intact.
//   - parse_calendar.go Calendar, ProdId: VCALENDAR-level parsing
//     (PRODID, VERSION, CALSCALE, METHOD, NAME) with a two-pass design
//     so VEVENTs may reference VTIMEZONEs declared later in the calendar.
//     NAME, including a parameterized or empty value, takes precedence
//     over a legacy calendar-level SUMMARY.
//   - parse_event.go    Event: VEVENT parsing (UID, SUMMARY, LOCATION,
//     DTSTART, DTEND, DURATION, RRULE). An explicit DTEND must match
//     DTSTART's value type and be later than DTSTART. An explicit DURATION
//     must be positive and, for DATE DTSTART, use day or week syntax.
//     Without either end property, timed events end at their start and
//     all-day events end at the next midnight UTC. Supported properties
//     are recognized with or without parameters; nested sub-components
//     such as VALARM are consumed and discarded.
//   - parse_timezone.go Timezone, TimezoneRule, Timezones: VTIMEZONE
//     parsing with unique, nonempty TZIDs and at least one complete
//     DAYLIGHT or STANDARD observance per timezone. An observance requires
//     a local DTSTART and both offsets, in ±HHMM or ±HHMMSS form.
//   - parse_rrule.go    RRule: parsing and syntactic validation of
//     recurrence rules (RFC 5545 §3.3.10).
//   - parse_duration.go parseDuration: RFC 5545 §3.3.6 duration
//     values (e.g. "PT1H30M", "P1DT2H", "P7W") with overflow protection.
//   - parse_property.go content-line primitives: key/value splitting,
//     parameter parsing (e.g. TZID), TEXT unescaping, and date parsing.
//   - convert_utc.go    convertToUTC: local-to-UTC conversion driven
//     by the calendar's own VTIMEZONE rules (no host tz database). For a
//     supported rule pair, skipped wall times use the pre-transition offset
//     and repeated wall times resolve to their first occurrence (RFC 5545 §3.3.5).
package tsicsparser

// Import necessary packages for ICS parsing and error handling.
import "io" // Import the io package for I/O primitives.

// Parse returns the first complete VCALENDAR in r, including its product
// identifier, timezones, and events, or an error if it cannot be parsed.
// A nil reader returns an error. Parse does not validate trailing content,
// but it may read beyond the closing marker, so r is not guaranteed to be
// positioned at the next calendar. Parse neither opens nor closes r;
// name is a source label, not a filename to open.
func Parse(r io.Reader, name string) (*Calendar, error) {
	// Create a new ICSScanner to read from the provided io.Reader.
	scanner := NewICSScanner(r, name)
	// Call the parseCalendar function to parse the calendar data from the scanner.
	return parseCalendar(scanner)
}
