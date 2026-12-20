// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import necessary packages for ICS parsing and error handling.
import (
	"fmt"     // For formatting error messages.
	"strings" // For detecting time components in DURATION values.
	"time"    // For time operations.

	"github.com/thorsphere/tserr"   // For error handling.
	"github.com/thorsphere/tstable" // For creating table-like string representations of events.
)

// Event represents a calendar event's first occurrence, with times in UTC.
type Event struct {
	Uid      string    // Uid is the unique identifier for the event.
	Summary  string    // Summary is the title or description of the event.
	Location string    // Location is the location where the event takes place.
	Start    time.Time // Start is the start time of the event in UTC.
	End      time.Time // End is the exclusive end time of the event in UTC.
	// RRule holds the raw RFC 5545 §3.3.10 recurrence rule (e.g.
	// "FREQ=WEEKLY;BYDAY=MO,WE") if the event is recurring, or "" if it
	// is a single occurrence.
	//
	// IMPORTANT: the rule is stored verbatim and NOT expanded. Start and
	// End describe only the FIRST occurrence (DTSTART). Callers must not
	// treat a recurring event as a one-off; recurrence expansion is the
	// caller's responsibility.
	RRule string
	// AllDay is true when DTSTART was a VALUE=DATE property. Start and End
	// are then normalized to midnight UTC; End is exclusive per RFC 5545
	// §3.6.1 (a one-day event has End = Start + 24h).
	AllDay bool
}

// parseEvent returns the event following a consumed BEGIN:VEVENT in scanner,
// using tzs to resolve local times, or an error if the event cannot be parsed.
func parseEvent(scanner *ICSScanner, tzs Timezones) (Event, error) {
	// Collect the event fields independently of the property-presence state.
	var event Event
	// A valid timestamp can equal Go's zero time. A valid duration always has nonempty text.
	var (
		startSet     bool          // Whether DTSTART was supplied.
		endSet       bool          // Whether DTEND was supplied.
		endIsDate    bool          // Whether DTEND was a DATE rather than a DATE-TIME.
		duration     time.Duration // The parsed duration to apply once DTSTART is known.
		durationText string        // The original DURATION, or empty if not supplied.
	)
	// Loop through the lines of the scanner until END:VEVENT is encountered.
	for scanner.Scan() {
		// Read the next line from the scanner.
		line := scanner.Text()
		// Skip empty lines to avoid unnecessary processing.
		if len(line) == 0 {
			continue
		}
		// Split the line into key and value parts using the splitKeyValue function.
		parts, err := splitKeyValue(line)
		// If there is an error splitting the line, return an error indicating the issue.
		if err != nil {
			return Event{}, err
		}
		// Recognize component delimiters only on bare keys.
		switch parts.Key {
		case "BEGIN":
			// Skip nested components such as VALARM, but propagate malformed block errors.
			if _, err := collectRawBlock(scanner, parts.Value); err != nil {
				// Return the nested component's parsing error.
				return Event{}, err
			}
			// Resume reading event properties after the nested component.
			continue
		case "END":
			// Reject a component end that does not close the event.
			if parts.Value != "VEVENT" {
				// Identify the unexpected component end.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Value: "END:" + parts.Value, Detail: "unexpected component end"})
			}
			// Require DTSTART, even when an end property was supplied.
			if !startSet {
				// Distinguish an explicit DTEND from a missing end.
				if endSet {
					// Report the end without its required start.
					return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DTEND present without DTSTART"})
				}
				// Distinguish an explicit DURATION from a missing end.
				if durationText != "" {
					// Report the duration without its required start.
					return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DURATION present without DTSTART"})
				}
				// Report the missing start when neither end property was supplied.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "missing required DTSTART"})
			}
			// Resolve the end once both the start and end properties are known.
			switch {
			case endSet:
				// RFC 5545 §3.6.1 requires DTSTART and DTEND to have the same value type.
				if event.AllDay != endIsDate {
					// Reject a DATE paired with a DATE-TIME.
					return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DTSTART and DTEND value types must match (both DATE or both DATE-TIME)"})
				}
				// RFC 5545 §3.8.2.2 requires the explicit end to follow the start.
				if !event.End.After(event.Start) {
					// Reject equal or reversed endpoints after UTC conversion.
					return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DTEND must be later than DTSTART"})
				}
			case durationText != "":
				// RFC 5545 §3.6.1 permits only day or week syntax with a DATE DTSTART.
				if event.AllDay && strings.ContainsRune(durationText, 'T') {
					// Reject a time section even if it adds up to whole days.
					return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "DURATION", Value: durationText, Detail: "DURATION with DATE DTSTART must be dur-day or dur-week (RFC 5545 §3.6.1)"})
				}
				// RFC 5545 §3.8.2.5 requires a positive duration in VEVENT.
				if duration <= 0 {
					// Reject a zero or negative duration without changing the shared duration parser.
					return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Value: durationText, Detail: "DURATION must be positive"})
				}
				// Add the duration even if the result is Go's zero time.
				event.End = event.Start.Add(duration)
			case event.AllDay:
				// A DATE without an end spans the start day up to the next midnight.
				event.End = event.Start.AddDate(0, 0, 1)
			default:
				// A DATE-TIME without an end is a point-in-time event.
				event.End = event.Start
			}
			// Return the event after validating its closing delimiter and times.
			return event, nil
		}
		// Dispatch properties by name, without allocating a parameter map for bare keys.
		key := parts.Key
		// A nil map represents a property with no parameters.
		var params map[string]string
		// Parse parameters only when the key has a parameter separator.
		if strings.ContainsRune(key, ';') {
			// Split the key into its base name and parameters, propagating malformed syntax.
			if key, params, err = splitKeyParams(key); err != nil {
				// Return the parameter parsing error even for an unsupported property.
				return Event{}, err
			}
		}
		// Interpret supported event properties and skip the others.
		switch key {
		case "SUMMARY":
			// Decode the event title as TEXT.
			event.Summary = unescapeText(parts.Value)
		case "UID":
			// Decode the event identifier as TEXT.
			event.Uid = unescapeText(parts.Value)
		case "LOCATION":
			// Decode the event location as TEXT.
			event.Location = unescapeText(parts.Value)
		case "RRULE":
			// RRULE may appear at most once per VEVENT.
			if event.RRule != "" {
				// Reject a second RRULE, with or without parameters.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "RRULE already set"})
			}
			// Validate the recurrence rule without expanding it.
			if err := validateRRule(parts.Value); err != nil {
				// Return the recurrence validation error.
				return Event{}, err
			}
			// Preserve the validated rule text verbatim.
			event.RRule = parts.Value
		case "DTSTART", "DTEND":
			// A start can only appear once, including a start at Go's zero time.
			if key == "DTSTART" && startSet {
				// Report the duplicate start.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DTSTART already set"})
			}
			// An explicit end can only appear once.
			if key == "DTEND" && endSet {
				// Report the duplicate end.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DTEND already set; duplicate DTEND in VEVENT"})
			}
			// An explicit end and a duration must not coexist in either order.
			if key == "DTEND" && durationText != "" {
				// Report the conflicting properties.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DTEND and DURATION are mutually exclusive"})
			}
			// Determine whether the property gives a DATE or a DATE-TIME.
			isDate := params["VALUE"] == "DATE"
			// Hold the parsed time before assigning it to Start or End.
			var when time.Time
			// Parse DATE values separately from DATE-TIME values.
			if isDate {
				// RFC 5545 §3.2.20 prohibits TZID on DATE properties.
				if _, hasTZID := params["TZID"]; hasTZID {
					// Identify the property that combines incompatible parameters.
					return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: key, Value: parts.Value, Detail: "TZID must not be combined with VALUE=DATE (RFC 5545 §3.2.20)"})
				}
				// Normalize the date to midnight UTC.
				when, err = parseICSDate(parts.Value)
			} else {
				// Resolve UTC and TZID-qualified date-times using the same path.
				when, err = parseDTValue(parts.Value, params, tzs, key)
			}
			// Reject an invalid date or date-time before recording its presence.
			if err != nil {
				// Return the date parsing or conversion error.
				return Event{}, err
			}
			// Record the time and value type on the appropriate side of the event.
			if key == "DTSTART" {
				// Save the start and flag all-day events.
				event.Start, event.AllDay, startSet = when, isDate, true
			} else {
				// Save the explicit end and its type for comparison at END:VEVENT.
				event.End, endIsDate, endSet = when, isDate, true
			}
		case "DURATION":
			// Reject a duration when an explicit end was already supplied.
			if endSet {
				// Report the conflicting properties.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DTEND and DURATION are mutually exclusive"})
			}
			// Reject a second duration even if the first added zero time.
			if durationText != "" {
				// Report the duplicate duration.
				return Event{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VEVENT", Detail: "DURATION already set"})
			}
			// Parse the duration now, but wait until END:VEVENT to apply it.
			if duration, err = parseDuration(parts.Value); err != nil {
				// Return the duration parsing error.
				return Event{}, err
			}
			// Keep the original syntax for DATE validation and track presence.
			durationText = parts.Value
		}
	}
	// Check for any scanning errors that may have occurred during the parsing process.
	if err := scanner.Err(); err != nil {
		return Event{}, err
	}
	// END:VEVENT was never encountered.
	// Return an error indicating that the VEVENT component was not properly closed.
	return Event{}, tserr.NotFound("END:VEVENT")
}

// parseDTValue returns value as a UTC instant or an error. A UTC-suffixed
// value requires no conversion; a local value requires a TZID in params
// that resolves in tzs. propName identifies the property in errors about
// unsupported floating times.
func parseDTValue(value string, params map[string]string, tzs Timezones, propName string) (time.Time, error) {
	// Parse the local datetime from the value.
	localTime, isUTC, err := parseICSDateTime(value)
	// Reject an invalid date-time before interpreting its timezone.
	if err != nil {
		// Return the invalid date-time error.
		return time.Time{}, err
	}
	// If the datetime is already UTC (Zulu suffix), no conversion is needed.
	if isUTC {
		// Return the parsed UTC instant unchanged.
		return localTime, nil
	}
	// Not UTC — a TZID parameter is required to convert via the timezone rules.
	tzid, ok := params["TZID"]
	// Reject a floating time rather than consulting the host timezone.
	if !ok {
		// Identify the property that lacks a timezone.
		return time.Time{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{
			F: propName, Value: value,
			Detail: "floating time not supported: without TZID or Zulu suffix, floating times cannot be converted to UTC",
		})
	}
	// Look up the TZID in the calendar's timezone declarations.
	tz, err := tzs.Lookup(tzid)
	// If the timezone with the given TZID is not found, return an error.
	if err != nil {
		// Return the lookup error for the missing TZID.
		return time.Time{}, err
	}
	// Convert the local time to UTC using the timezone rules.
	return convertToUTC(localTime, tzid, tz)
}

// String returns a formatted string representation of the Event struct.
// It uses the tstable package to create a table-like output.
func (ev Event) String() string {
	// Create a new table with the event's UID as the title row
	tbl, err := tstable.New([]string{"UID", ev.Uid})
	// If there is an error creating the table, return an error string
	if err != nil {
		return fmt.Sprintf("<error creating table: %v>", err)
	}
	// Add rows for each field of the event
	tbl.AddRow([]string{"Summary", ev.Summary})
	tbl.AddRow([]string{"Location", ev.Location})
	tbl.AddRow([]string{"Start", ev.Start.Format(time.RFC3339)})
	tbl.AddRow([]string{"End", ev.End.Format(time.RFC3339)})
	// If the event is an all-day event, add a row for the AllDay flag
	if ev.AllDay {
		tbl.AddRow([]string{"AllDay", "true"})
	}
	// If the event has an RRule, add its value to the table
	if ev.RRule != "" {
		tbl.AddRow([]string{"RRule", ev.RRule})
	}
	// Set the multi-line flag for the second column (UID)
	tbl.SetMultiline(ev.Uid)
	// Return the formatted table as a string
	return tbl.String()
}
