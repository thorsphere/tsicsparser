// Package tsicsparser is a minimalist parser for economic calendars.
// It extracts events timezone-safely from ICS (RFC 5545) streams into
// clean UTC Go types.
//
// The entry point is Parse, which reads an ICS stream from any io.Reader
// and returns a fully populated Calendar, including its product
// identifier, declared timezones, and events with all times converted
// to UTC.
//
// Package contents:
//
//   - parse.go          Parse: the public entry point.
//   - scanner.go        ICSScanner: line reading with RFC 5545 §3.1
//     line folding/unfolding, UTF-8 BOM stripping, and text unescaping.
//   - parse_calendar.go Calendar, ProdId: VCALENDAR-level parsing
//     (PRODID, VERSION, CALSCALE, METHOD, NAME) with a two-pass design
//     so VEVENTs may reference VTIMEZONEs declared later in the stream.
//   - parse_event.go    Event: VEVENT parsing (UID, SUMMARY, LOCATION,
//     DTSTART, DTEND, DURATION, RRULE) with RFC 5545 §3.6.1 validation;
//     nested sub-components such as VALARM are consumed and discarded.
//   - parse_timezone.go Timezone, TimezoneRule, Timezones: VTIMEZONE
//     parsing including DAYLIGHT/STANDARD transition rules.
//   - parse_rrule.go    RRule: parsing and syntactic validation of
//     recurrence rules (RFC 5545 §3.3.10).
//   - parse_duration.go parseDuration: RFC 5545 §3.3.6 duration
//     values (e.g. "PT1H30M", "P1DT2H", "P7W") with overflow protection.
//   - parse_property.go content-line primitives: key/value splitting,
//     parameter parsing (e.g. TZID), and DATE/DATE-TIME value parsing.
//   - convert_utc.go    convertToUTC: local-to-UTC conversion driven
//     by the calendar's own VTIMEZONE rules (no host tz database).
//
// Copyright (c) 2026 thorsphere.
// All Rights Reserved. Use is governed by the Functional Source License v1.1
// (FSL-1.1-ALv2) that can be found in the LICENSE file.
package tsicsparser

// Import necessary packages for ICS parsing and error handling.
import "io" // Import the io package for I/O primitives.

// ParseCalendar reads ICS data from r and returns the parsed calendar,
// including its product identifier, timezones, and events.
// It handles line folding according to the ICS specification.
// Name is the name of the source calendar being scanned.
func Parse(r io.Reader, name string) (*Calendar, error) {
	// Create a new ICSScanner to read from the provided io.Reader.
	scanner := NewICSScanner(r, name)
	// Call the parseCalendar function to parse the calendar data from the scanner.
	return parseCalendar(scanner)
}
