// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import packages for component parsing, error reporting, and table rendering.
import (
	"fmt"     // Import the fmt package to format diagnostics.
	"strconv" // Import the strconv package to render booleans and quote unprintable values.
	"strings" // Import the strings package to split content and assemble output.

	"github.com/thorsphere/tserr"   // Import the tserr package for parser diagnostics.
	"github.com/thorsphere/tstable" // Import the tstable package for table rendering.
)

// Calendar represents a calendar with events.
type Calendar struct {
	ProdId    ProdId    // Prodid is the product identifier for the calendar.
	Version   string    // Version is the version of the calendar format.
	Calscale  string    // Calscale is the calendar scale used (e.g., "GREGORIAN").
	Method    string    // Method is the method used for the calendar (e.g., "PUBLISH").
	Name      string    // Name is the calendar display name (RFC 7986 NAME property).
	Timezones Timezones // All VTIMEZONE components declared in the calendar.
	Events    []Event   // Events is a slice of Event structs representing the events in the calendar.
}

// ProdId represents the structured product identifier for the calendar.
type ProdId struct {
	Registered   bool   // Registered indicates whether the product identifier is registered.
	Organisation string // Organization is the name of the organization associated with the product identifier.
	Product      string // Product is the name of the product associated with the product identifier.
	Language     string // Language is the ISO 639-1 language code associated with the product identifier.
}

// keyValue is a simple struct that holds a key-value pair.
type keyValue struct {
	Key   string // The key of the key-value pair.
	Value string // The value of the key-value pair.
}

// parseCalendar returns the first complete VCALENDAR from scanner or an error.
// Events may reference timezone definitions declared later in that calendar.
func parseCalendar(scanner *ICSScanner) (*Calendar, error) {
	// Create a new Calendar struct to hold the parsed calendar information.
	var cal Calendar
	// Track exact decoded timezone identifiers to reject conflicting declarations.
	tzids := make(map[string]struct{})
	// Initialize a flag to indicate whether we have started parsing the calendar.
	calStarted := false
	// NAME takes precedence over a legacy SUMMARY even when explicitly empty.
	nameSet := false
	// rawEvents holds the raw line slices of each VEVENT block seen
	// during pass 1 (the lines between BEGIN:VEVENT and END:VEVENT,
	// exclusive). They are parsed in pass 2 via parseBufferedEvents.
	var rawEvents [][]string
	// Scan through the input stream to read the calendar header information.
	for scanner.Scan() {
		// Read the current line from the scanner.
		line := scanner.Text()
		// Ignore empty lines.
		if len(line) == 0 {
			continue
		}
		// Split the line at the property value separator.
		parts, err := splitKeyValue(line)
		// If there is an error while splitting the line, return the error.
		if err != nil {
			return nil, err
		}
		// Separate the base name from any property parameters.
		key, _, hasParams := strings.Cut(parts.Key, ";")
		// If we have not yet started parsing the calendar and
		// the current line indicates the beginning of a calendar,
		// set the calStarted flag to true and continue to the next line.
		if !calStarted {
			// Check if the current line indicates the beginning of a calendar.
			if key == "BEGIN" && parts.Value == "VCALENDAR" {
				// The opening marker must be bare even when scanning a preamble.
				if hasParams {
					// Report the malformed calendar opener.
					return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Value: line, Detail: "component marker cannot have parameters"})
				}
				// Set the calStarted flag to true to indicate that we have started parsing the calendar.
				calStarted = true
			}
			// Continue to the next line in the input stream.
			continue
		}
		// Component delimiters require a name and cannot carry parameters.
		if key == "BEGIN" || key == "END" {
			// Reject malformed delimiters before dispatching them.
			if hasParams || parts.Value == "" {
				// Report the invalid calendar component boundary.
				return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Value: line, Detail: "component marker requires a name and no parameters"})
			}
		} else if hasParams {
			// Check parameter syntax without interpreting the values.
			if _, _, err := splitKeyParams(parts.Key); err != nil {
				// Return the malformed property parameter diagnostic.
				return nil, err
			}
		}
		// Dispatch supported properties and components by name.
		switch key {
		case "PRODID": // If the key is "PRODID", we need to parse the product identifier information.
			// Decode the TEXT value before parsing the product identifier.
			prodID, err := parseProdID(unescapeText(parts.Value))
			// If there is an error while parsing the PRODID field, return the error.
			if err != nil {
				return nil, err
			}
			// Set the ProdId field in the Calendar struct to the parsed product identifier.
			cal.ProdId = prodID
		case "VERSION": // If the key is "VERSION", set the Version field in the Calendar struct.
			cal.Version = parts.Value
		case "CALSCALE": // If the key is "CALSCALE", set the Calscale field in the Calendar struct.
			cal.Calscale = parts.Value
		case "METHOD": // If the key is "METHOD", set the Method field in the Calendar struct.
			cal.Method = parts.Value
		case "NAME": // RFC 7986 calendar display name; the standard
			// calendar-level descriptive property. Takes precedence over
			// the non-conformant SUMMARY alias handled below.
			cal.Name = unescapeText(parts.Value)
			// Record the presence of NAME independently of its value.
			nameSet = true
		case "SUMMARY": // Non-conformant at VCALENDAR level: SUMMARY is a
			// component property (VEVENT/VTODO/etc.) per RFC 5545, not a
			// calendar property. Some real-world calendars place it at the VCALENDAR level
			// anyway. Tolerate it by populating Name, but only if the
			// standard NAME property has not already been set, so a
			// conformant NAME always wins over the legacy SUMMARY.
			if !nameSet && cal.Name == "" {
				// Decode the legacy calendar display name as TEXT.
				cal.Name = unescapeText(parts.Value)
			}
		case "BEGIN": // If the key is "BEGIN", we need to handle the beginning of a new component.
			switch parts.Value {
			case "VCALENDAR":
				// Reject a second calendar opened before the first closes.
				return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Value: line, Detail: "nested VCALENDAR is not permitted"})
			case "VEVENT": // If the value is "VEVENT", we are starting a new event component.
				// Pass 1: do not parse yet — buffer the raw lines so the
				// event can be resolved against cal.Timezones in pass 2
				// regardless of where its VTIMEZONE appears in the stream.
				raw, err := collectRawBlock(scanner, "VEVENT")
				// If there is an error while parsing the event, return the error.
				if err != nil {
					return nil, err
				}
				// Append the raw lines of the event component to the rawEvents slice for later parsing.
				rawEvents = append(rawEvents, raw)
			case "VTIMEZONE": // If the value is "VTIMEZONE", we are starting a new timezone component.
				// Call the parseTimezone function to parse the timezone component and add it to the Calendar struct.
				timezone, err := parseTimezone(scanner)
				// If there is an error while parsing the timezone, return the error.
				if err != nil {
					return nil, err
				}
				// Require a unique TZID for every VTIMEZONE in the calendar.
				if _, duplicate := tzids[timezone.TZID]; duplicate {
					// Report the duplicate before buffered events resolve their references.
					return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "TZID", Value: timezone.TZID, Detail: "duplicate timezone identifier in VCALENDAR"})
				}
				// Reserve the decoded identifier for this declaration.
				tzids[timezone.TZID] = struct{}{}
				// Append the parsed timezone to the Timezones slice in the Calendar struct.
				cal.Timezones = append(cal.Timezones, timezone)
			default:
				// Unknown sub-component (e.g. VTODO, VJOURNAL, VFREEBUSY).
				// This package only extracts VEVENT and VTIMEZONE, but
				// RFC 5545 calendars may legitimately contain other
				// components. Consume the entire block — BEGIN through
				// its matching END — so its body and close tag are
				// skipped cleanly rather than being misparsed as
				// calendar-level properties and then rejected as an
				// unexpected END. collectRawBlock propagates structural
				// errors (mismatched END, EOF) so a malformed sub-component
				// still surfaces, but a well-formed one is silently ignored.
				if _, err := collectRawBlock(scanner, parts.Value); err != nil {
					return nil, err
				}
				continue
			}
		case "END": // If the key is "END", we need to handle the end of a component.
			switch parts.Value {
			case "VEVENT": // If the value is "VEVENT", we have reached the end of an event component.
				return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Value: "END:VEVENT", Detail: "missing matching BEGIN:VEVENT"})
			case "VTIMEZONE": // If the value is "VTIMEZONE", we have reached the end of a timezone component.
				return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Value: "END:VTIMEZONE", Detail: "missing matching BEGIN:VTIMEZONE"})
			case "VCALENDAR": // If the value is "VCALENDAR", we have reached the end of the calendar component.
				// Pass 2: all VTIMEZONE blocks have been collected. Parse the buffered VEVENT blocks now.
				if err := parseBufferedEvents(&cal, rawEvents); err != nil {
					// If there is an error while parsing the buffered events, return the error.
					return nil, err
				}
				// RFC 5545 §3.6: PRODID and VERSION are mandatory. Validate
				// after all properties are collected, before returning.
				if err := cal.validateRequiredFields(); err != nil {
					return nil, err
				}
				// Return the parsed Calendar struct and nil error to indicate successful parsing.
				return &cal, nil
			default:
				// If we encounter an unexpected END key, return an error indicating invalid format.
				return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Value: "END:" + parts.Value, Detail: "unexpected component end"})
			}
		default:
			// Skip unsupported calendar properties, including X- extensions.
			continue
		}
	}
	// The scanner loop has exited. If it exited because of an I/O error
	// or a line exceeding the scanner's buffer limit, scanner.Err()
	// holds that error; surface it before any structural diagnosis so
	// the caller sees the real cause rather than a misleading
	// "Unexpected end of input". This mirrors parseEvent and
	// parseTimezone, which both check scanner.Err() immediately after
	// their scan loops.
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	// If we reach here and calStarted is false, it means we have reached the end of the input stream
	// without finding the "BEGIN:VCALENDAR" keyword.
	if !calStarted {
		return nil, tserr.NotFound("BEGIN:VCALENDAR")
	}
	// EOF without END:VCALENDAR. Parse buffered events first so any
	// event-level error surfaces before the missing-close error.
	if err := parseBufferedEvents(&cal, rawEvents); err != nil {
		return nil, err
	}
	// Even on a truncated stream, surface the missing-required-field
	// error if applicable — it is often the more actionable diagnosis
	// than "Unexpected end of input", and it matches the END:VCALENDAR
	// path's ordering (events first, then required-field check).
	if err := cal.validateRequiredFields(); err != nil {
		return nil, err
	}
	// If we reach here, it means we have reached the end of the input stream
	// without finding the "END:VCALENDAR" keyword.
	return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Detail: "unexpected end of input while parsing calendar"})
}

// collectRawBlock returns the nonempty unfolded lines after the consumed
// BEGIN for block and before its matching END. Nested markers are retained
// in the returned lines. A malformed or unclosed component returns an error.
func collectRawBlock(scanner *ICSScanner, block string) ([]string, error) {
	// Initialize a slice to hold the raw lines of the block.
	var lines []string
	// Track the component names in opening order for matching END markers.
	open := []string{block}
	// Scan through the input stream to read the lines of the block until we find the matching END:<block> line.
	for scanner.Scan() {
		// Read the current line from the scanner.
		line := scanner.Text()
		// Ignore empty lines.
		if len(line) == 0 {
			continue
		}
		// Split the line at the property value separator.
		parts, err := splitKeyValue(line)
		// If there is an error while splitting the line, return the error.
		if err != nil {
			return nil, err
		}
		// Recognize component markers without interpreting ordinary properties.
		key, _, hasParams := strings.Cut(parts.Key, ";")
		// Check marker syntax and match each END to the innermost opening component.
		if key == "BEGIN" || key == "END" {
			// Identify the component that is currently open.
			current := open[len(open)-1]
			// BEGIN and END must have a component name and cannot have parameters.
			if hasParams || parts.Value == "" {
				// Report the malformed marker in the context of its enclosing component.
				return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: current, Value: line, Detail: "component marker requires a name and no parameters"})
			}
			// An opener adds a nested component; a closer must match the current one.
			if key == "BEGIN" {
				// A calendar cannot be nested even inside an unsupported component.
				if parts.Value == "VCALENDAR" {
					// Reject the nested calendar.
					return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: current, Value: line, Detail: "nested VCALENDAR is not permitted"})
				}
				// Track the nested component name for its eventual END.
				open = append(open, parts.Value)
			} else {
				// Reject an END for any other component, even at a nested level.
				if parts.Value != current {
					// Report the marker required by the innermost open component.
					return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: current, Value: line, Detail: "expected END:" + current})
				}
				// Remove the matching component from the stack.
				open = open[:len(open)-1]
				// The matching outer END is consumed but not retained.
				if len(open) == 0 {
					// Return the contents of block without its own closing marker.
					return lines, nil
				}
			}
		}
		// Append the current line to the lines slice to collect the raw lines of the block.
		lines = append(lines, line)
	}
	// If we reach here, it means we have reached the end of the input stream
	if err := scanner.Err(); err != nil {
		// If there is an error while scanning the input stream, return the error.
		return nil, err
	}
	// Report the innermost component that still needs its closing marker.
	return nil, tserr.NotFound("END:" + open[len(open)-1])
}

// parseBufferedEvents appends rawEvents to cal in input order, resolving times
// using cal.Timezones. It stops and returns the first event parsing error.
func parseBufferedEvents(cal *Calendar, rawEvents [][]string) error {
	// Iterate over each raw event block collected during pass 1.
	for _, raw := range rawEvents {
		// Reconstruct the raw event block by joining the lines with newline characters and appending "END:VEVENT" to indicate the end of the event component.
		body := strings.Join(raw, "\n") + "\nEND:VEVENT"
		// Create a new ICSScanner for the raw event block, specifying "VEVENT" as the component type.
		s := NewICSScanner(strings.NewReader(body), "VEVENT")
		// Parse the event using the parseEvent function, passing in the scanner and the calendar's timezone.
		event, err := parseEvent(s, cal.Timezones)
		// If there is an error while parsing the event, return the error.
		if err != nil {
			return err
		}
		// Append the parsed event to the Events slice in the Calendar struct.
		cal.Events = append(cal.Events, event)
	}
	// If we reach here, it means all buffered events have been successfully parsed and added to the Calendar struct.
	return nil
}

// parseProdID returns the structured identifier represented by value, or an
// error if the identifier does not have the expected //-delimited form.
func parseProdID(value string) (ProdId, error) {
	// Split the value of the PRODID field into its components using "//" as the delimiter.
	parts := strings.SplitN(value, "//", 4)
	// If the number of components is less than 4, return an error indicating invalid format.
	if len(parts) < 4 {
		return ProdId{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "PRODID", Value: value, Detail: "expected at least four components"})
	}
	// Check if the first component is either "+" or "-", indicating whether the product identifier is registered.
	if parts[0] != "+" && parts[0] != "-" {
		return ProdId{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "PRODID", Value: value, Detail: fmt.Sprintf("unexpected first component %q", parts[0])})
	}
	// Create a new ProdId struct and populate its fields based on the parsed components. The first
	// component indicates whether the product identifier is registered (if it starts with "+"),
	// the second component is the organization, the third component is the product,
	// and the fourth component is the language.
	return ProdId{
		Registered:   parts[0] == "+",
		Organisation: parts[1],
		Product:      parts[2],
		Language:     parts[3],
	}, nil
}

// String returns a table representation of the product identifier.
// Non-printable values are shown as quoted Go string literals.
func (prodID ProdId) String() string {
	// Render all fields of the structured product identifier.
	return renderCalendarTable([2]string{"ProdID", "Value"}, [][2]string{
		{"Registered", strconv.FormatBool(prodID.Registered)},
		{"Organisation", prodID.Organisation},
		{"Product", prodID.Product},
		{"Language", prodID.Language},
	})
}

// String returns a table representation of the calendar metadata, product
// identifier, timezones, and events. Non-printable metadata values are quoted.
func (cal Calendar) String() string {
	// Create a new strings.Builder to efficiently build the string representation of the calendar.
	var sb strings.Builder
	// Append the calendar metadata table; strings.Builder.WriteString always succeeds.
	sb.WriteString(renderCalendarTable([2]string{"Calendar", "VCALENDAR"}, [][2]string{
		{"Version", cal.Version},
		{"Calscale", cal.Calscale},
		{"Method", cal.Method},
		{"Name", cal.Name},
	}))
	// Append the string representation of the product identifier to the string builder.
	sb.WriteString(cal.ProdId.String())
	// Append the string representation of the timezone to the string builder.
	sb.WriteString(cal.Timezones.String())
	// Iterate over each event in the calendar and append its string representation to the string builder.
	for _, event := range cal.Events {
		sb.WriteString(event.String())
	}
	// Return the string representation of the calendar, including its product identifier, timezone, and events.
	return sb.String()
}

// renderCalendarTable returns a two-column table, quoting non-printable values
// so a decoded newline or other character does not silently drop a row.
func renderCalendarTable(header [2]string, rows [][2]string) string {
	// Create the table with the requested headers.
	tbl, err := tstable.New(header[:])
	// Report an invalid header in the rendered output.
	if err != nil {
		// Retain the diagnostic from table creation.
		return fmt.Sprintf("<error creating table: %v>", err)
	}
	// Render fields in declaration order.
	for _, row := range rows {
		// Keep printable values unchanged for the normal display and golden output.
		if err := tbl.AddRow(row[:]); err != nil {
			// The labels and row widths are fixed; escape the offending field value.
			row[1] = strconv.Quote(row[1])
			// Retry with a printable representation of the original value.
			if err := tbl.AddRow(row[:]); err != nil {
				// Report an unexpected rendering failure instead of dropping a row.
				return fmt.Sprintf("<error rendering table row %q: %v>", row[0], err)
			}
		}
	}
	// Return the full table once all rows have been added.
	return tbl.String()
}

// validateRequiredFields returns an error if cal lacks PRODID or VERSION.
func (cal Calendar) validateRequiredFields() error {
	// Treat a product identifier without any descriptive fields as missing.
	if cal.ProdId.Organisation == "" && cal.ProdId.Product == "" && cal.ProdId.Language == "" {
		// Report the missing product identifier.
		return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Detail: "missing required PRODID"})
	}
	// Treat an empty version as missing without checking the version number.
	if cal.Version == "" {
		// Report the missing version.
		return tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VCALENDAR", Detail: "missing required VERSION"})
	}
	// Both required fields are present.
	return nil
}
