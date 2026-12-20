// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import packages for parsing, date handling, and rendering timezones.
import (
	"fmt"     // Import fmt to format errors and table cells.
	"strings" // Import strings to build output and detect UTC suffixes.
	"time"    // Import time to parse and format dates.

	"github.com/thorsphere/tserr"   // Import tserr to report invalid timezone data.
	"github.com/thorsphere/tstable" // Import tstable to render timezone tables.
)

// RuleType identifies whether an observance is standard or daylight time. Its zero value is Standard.
type RuleType int

const (
	Standard RuleType = iota // The STANDARD observance type.
	Daylight                 // The DAYLIGHT observance type.
)

// TimezoneRule represents a single timezone observance (DAYLIGHT or STANDARD).
type TimezoneRule struct {
	Type         RuleType  // The observance type.
	DTStart      time.Time // The local onset from DTSTART, with wall-clock fields stored in time.UTC.
	TZOffsetFrom int       // The offset in seconds before the transition.
	TZOffsetTo   int       // The offset in seconds after the transition.
	TZName       string    // The last display name, or empty if none was supplied.
	RRule        *RRule    // The recurrence pattern, or nil if not supplied.
}

// Timezone represents a timezone with its identifier and associated rules.
type Timezone struct {
	TZID  string         // Timezone identifier, e.g., "US-Eastern"
	Rules []TimezoneRule // List of rules for the timezone, including standard and daylight saving time rules
}

// Timezones is the set of VTIMEZONE components declared in a VCALENDAR.
// RFC 5545 §3.6.5 permits multiple VTIMEZONE blocks per calendar; each
// is keyed by its TZID. Lookup resolves the TZID referenced by a
// DTSTART/DTEND parameter to the matching Timezone.
type Timezones []Timezone

// Lookup returns the first Timezone whose TZID exactly matches tzid, or a
// tserr.NotFound error if none matches. Matching is case-sensitive.
func (tzs Timezones) Lookup(tzid string) (Timezone, error) {
	// Iterate through the list of Timezones to find a matching TZID.
	for i := range tzs {
		// Check if the TZID of the current Timezone matches the requested tzid.
		if tzs[i].TZID == tzid {
			// If a matching TZID is found, return the corresponding Timezone and a nil error.
			return tzs[i], nil
		}
	}
	// If no matching TZID is found, return a tserr.NotFound error with a descriptive message.
	return Timezone{}, tserr.NotFound(fmt.Sprintf("timezone not found: %s", tzid))
}

// String renders every VTIMEZONE in declaration order.
func (tzs Timezones) String() string {
	// Use a strings.Builder to efficiently build the output string.
	var sb strings.Builder
	// Iterate through the list of Timezones and append their string representations to the builder.
	for i := range tzs {
		// Append the current timezone; strings.Builder.WriteString always succeeds.
		sb.WriteString(tzs[i].String())
	}
	// Return the concatenated string representation of all Timezones.
	return sb.String()
}

// parseTimezone returns the timezone declared in scanner after BEGIN:VTIMEZONE,
// or an error if its identifier or observances are missing or invalid.
func parseTimezone(scanner *ICSScanner) (Timezone, error) {
	// Collect the timezone identifier and observances in declaration order.
	var tz Timezone
	// Read the component through its closing marker.
	for scanner.Scan() {
		// Read the unfolded content line.
		line := scanner.Text()
		// Ignore blank lines between properties.
		if line == "" {
			// Advance to the next content line.
			continue
		}
		// Separate the value from the property name and parameters.
		parts, err := splitKeyValue(line)
		// Stop if the content line is malformed.
		if err != nil {
			// Preserve the content-line diagnostic.
			return Timezone{}, err
		}
		// Recognize properties even when they carry parameters.
		key, _, err := splitKeyParams(parts.Key)
		// Stop if the parameters are malformed.
		if err != nil {
			// Preserve the parameter diagnostic.
			return Timezone{}, err
		}
		// Dispatch properties and component delimiters at the timezone level.
		switch key {
		case "TZID":
			// Reject a second identifier rather than replacing the first.
			if tz.TZID != "" {
				// Report the duplicate property.
				return Timezone{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "TZID", Detail: "already set in VTIMEZONE"})
			}
			// Decode the TEXT property, not the TZID parameter that references it.
			tz.TZID = unescapeText(parts.Value)
			// Do not treat an empty identifier as either a valid ID or an absent property.
			if tz.TZID == "" {
				// Report the empty property.
				return Timezone{}, tserr.Empty("TZID")
			}
		case "BEGIN":
			// Reject parameters on the component marker.
			if parts.Key != key {
				// Report the invalid opener.
				return Timezone{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VTIMEZONE", Value: line, Detail: "component marker cannot have parameters"})
			}
			// Identify the observance to parse.
			var ruleType RuleType
			// Require a supported observance component.
			switch parts.Value {
			case "DAYLIGHT":
				// Select the daylight observance type.
				ruleType = Daylight
			case "STANDARD":
				// Select the standard observance type.
				ruleType = Standard
			default:
				// Report the unsupported component start.
				return Timezone{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VTIMEZONE", Value: line, Detail: "unexpected component start"})
			}
			// Consume and validate the entire observance before appending it.
			rule, err := parseTimezoneRule(scanner, ruleType)
			// Do not keep an incomplete or malformed rule.
			if err != nil {
				// Propagate the observance diagnostic.
				return Timezone{}, err
			}
			// Retain the validated rule in declaration order.
			tz.Rules = append(tz.Rules, rule)
		case "END":
			// Require the exact closing marker with no parameters.
			if parts.Key != key || parts.Value != "VTIMEZONE" {
				// Report the unmatched closing marker.
				return Timezone{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VTIMEZONE", Value: line, Detail: "expected END:VTIMEZONE"})
			}
			// Require a TZID and at least one observance, as in RFC 5545 §3.6.5.
			if tz.TZID == "" {
				// Report the absent identifier.
				return Timezone{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VTIMEZONE", Detail: "missing required TZID"})
			}
			// Reject a timezone that cannot supply any offset.
			if len(tz.Rules) == 0 {
				// Report the absent observances.
				return Timezone{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "VTIMEZONE", Value: tz.TZID, Detail: "missing STANDARD or DAYLIGHT observance"})
			}
			// Return a complete timezone.
			return tz, nil
		case "DTSTART", "TZOFFSETFROM", "TZOFFSETTO", "TZNAME", "RRULE":
			// Do not accept observance properties at timezone scope.
			return Timezone{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: key, Value: parts.Value, Detail: "must be inside a STANDARD or DAYLIGHT observance"})
		}
	}
	// Prefer a scanner error over a missing closing marker.
	if err := scanner.Err(); err != nil {
		// Preserve the underlying scan error.
		return Timezone{}, err
	}
	// Report a truncated timezone component.
	return Timezone{}, tserr.NotFound("END:VTIMEZONE")
}

// parseTimezoneRule returns the observance declared in scanner after its opening
// marker, or an error if the marker does not close or a property is invalid.
func parseTimezoneRule(scanner *ICSScanner, ruleType RuleType) (TimezoneRule, error) {
	// Record the type and its corresponding component name.
	rule := TimezoneRule{Type: ruleType}
	// Use the name to validate and report the closing marker.
	component := ruleType.String()
	// Track singleton properties independently of their Go zero values.
	seen := make(map[string]struct{})
	// Read through the end of this observance.
	for scanner.Scan() {
		// Read the unfolded content line.
		line := scanner.Text()
		// Ignore blank lines between properties.
		if line == "" {
			// Advance to the next content line.
			continue
		}
		// Separate the value from the property name and parameters.
		parts, err := splitKeyValue(line)
		// Stop if the content line is malformed.
		if err != nil {
			// Preserve the content-line diagnostic.
			return TimezoneRule{}, err
		}
		// Recognize the property by its base name.
		key, params, err := splitKeyParams(parts.Key)
		// Stop if the parameters are malformed.
		if err != nil {
			// Preserve the parameter diagnostic.
			return TimezoneRule{}, err
		}
		// Handle delimiters and properties that are not singletons.
		switch key {
		case "BEGIN":
			// An observance cannot contain another component.
			return TimezoneRule{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: component, Value: line, Detail: "nested component is not permitted"})
		case "END":
			// Match the opening component and reject parameters on the marker.
			if parts.Key != key || parts.Value != component {
				// Report the mismatched marker and the expected one.
				return TimezoneRule{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: component, Value: line, Detail: "expected END:" + component})
			}
			// Check the required properties in a deterministic order.
			for _, required := range [...]string{"DTSTART", "TZOFFSETFROM", "TZOFFSETTO"} {
				// Check presence separately from the parsed values.
				if _, ok := seen[required]; !ok {
					// Report the first missing property.
					return TimezoneRule{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: component, Detail: "missing required " + required})
				}
			}
			// Return a complete observance.
			return rule, nil
		case "TZID":
			// Only the enclosing VTIMEZONE may declare an identifier.
			return TimezoneRule{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: key, Value: parts.Value, Detail: "must be declared on VTIMEZONE, not inside an observance"})
		case "TZNAME":
			// RFC 5545 permits multiple display names; retain the last one.
			rule.TZName = unescapeText(parts.Value)
			// Continue without applying the singleton check.
			continue
		case "DTSTART", "TZOFFSETFROM", "TZOFFSETTO", "RRULE":
			// Reject repetitions, including those with different parameters.
			if _, duplicate := seen[key]; duplicate {
				// Report the duplicated property.
				return TimezoneRule{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: key, Detail: "already set in timezone observance"})
			}
			// Record the property even when its decoded value is zero.
			seen[key] = struct{}{}
		default:
			// Ignore properties outside the supported subset.
			continue
		}
		// Decode the singleton property using its value type.
		switch key {
		case "DTSTART":
			// Reject non-DATE-TIME value types and references to another timezone.
			valueType, explicit := params["VALUE"]
			// Any TZID parameter is invalid on an observance onset.
			_, hasTZID := params["TZID"]
			// An observance onset is a local wall time, not an event time.
			if hasTZID || (explicit && valueType != "DATE-TIME") {
				// Report the required form.
				return TimezoneRule{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: key, Value: line, Detail: "expected a local DATE-TIME without TZID"})
			}
			// Parse the date and check that it is not UTC.
			onset, isUTC, err := parseICSDateTime(parts.Value)
			// Stop if the date-time is malformed.
			if err != nil {
				// Include the name of the property being parsed.
				return TimezoneRule{}, tserr.Op(&tserr.OpArgs{Op: key, Err: err})
			}
			// Reject a UTC suffix rather than treating it as wall time.
			if isUTC {
				// Report the required local form.
				return TimezoneRule{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: key, Value: parts.Value, Detail: "expected a local DATE-TIME without a Z suffix"})
			}
			// Store the local date and time fields.
			rule.DTStart = onset
		case "TZOFFSETFROM", "TZOFFSETTO":
			// Decode the signed offset in seconds.
			offset, err := parseOffset(parts.Value)
			// Stop if the offset is invalid.
			if err != nil {
				// Include the name of the property being parsed.
				return TimezoneRule{}, tserr.Op(&tserr.OpArgs{Op: key, Err: err})
			}
			// Keep the pre-transition and post-transition offsets separate.
			if key == "TZOFFSETFROM" {
				// Store the offset before the transition.
				rule.TZOffsetFrom = offset
			} else {
				// Store the offset after the transition.
				rule.TZOffsetTo = offset
			}
		case "RRULE":
			// Parse and store the supported recurrence pattern.
			rule.RRule, err = parseRRule(parts.Value)
			// Stop if the rule cannot be used for timezone conversion.
			if err != nil {
				// Preserve the recurrence diagnostic.
				return TimezoneRule{}, err
			}
		}
	}
	// Prefer a scanner error over a missing closing marker.
	if err := scanner.Err(); err != nil {
		// Preserve the underlying scan error.
		return TimezoneRule{}, err
	}
	// Report a truncated observance.
	return TimezoneRule{}, tserr.NotFound("END:" + component)
}

// parseOffset returns the offset in seconds encoded by s in ±HHMM[SS] form,
// or an error if s is not a valid RFC 5545 UTC-OFFSET.
func parseOffset(s string) (int, error) {
	// Require a sign and two or three two-digit fields.
	if len(s) != 5 && len(s) != 7 {
		// Report the supported widths.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "UTC offset", Value: s, Detail: "expected ±HHMM or ±HHMMSS"})
	}
	// Check the mandatory sign before decoding the fields.
	if s[0] != '+' && s[0] != '-' {
		// Report the missing or invalid sign.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "UTC offset", Value: s, Detail: "expected '+' or '-' sign"})
	}
	// Reject whitespace and signs within the numeric fields.
	for i := 1; i < len(s); i++ {
		// Require ASCII decimal digits at every numeric position.
		if s[i] < '0' || s[i] > '9' {
			// Report the invalid numeric field.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "UTC offset", Value: s, Detail: "expected ASCII digits after the sign"})
		}
	}
	// Decode the mandatory hour and minute fields.
	hours := int(s[1]-'0')*10 + int(s[2]-'0')
	// Decode minutes separately so out-of-range fields cannot normalize.
	minutes := int(s[3]-'0')*10 + int(s[4]-'0')
	// Default to whole minutes when the seconds field is absent.
	seconds := 0
	// Read the optional seconds field if present.
	if len(s) == 7 {
		// Decode both digits of the field.
		seconds = int(s[5]-'0')*10 + int(s[6]-'0')
	}
	// Apply the field limits, including the offset-specific ban on second 60.
	if hours > 23 || minutes > 59 || seconds > 59 {
		// Reject overflowing fields rather than treating them as a different offset.
		return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "UTC offset", Value: s, Detail: "hours must be 00–23 and minutes and seconds must be 00–59"})
	}
	// Combine the validated fields before applying the sign.
	offset := hours*3600 + minutes*60 + seconds
	// Check the negative form separately because negative zero is forbidden.
	if s[0] == '-' {
		// Reject negative zero in either supported width.
		if offset == 0 {
			// Report the invalid representation of zero.
			return 0, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "UTC offset", Value: s, Detail: "negative zero is not permitted"})
		}
		// Return the negative offset in seconds.
		return -offset, nil
	}
	// Return the nonnegative offset in seconds.
	return offset, nil
}

// parseICSDateTime returns the date and time fields in s, whether s has a UTC
// suffix, and an error if s is invalid. It uses time.UTC to store the fields
// even when they represent local wall time rather than a UTC instant.
func parseICSDateTime(s string) (time.Time, bool, error) {
	// Use the local date-time layout unless the value has an explicit UTC suffix.
	layout := "20060102T150405"
	// Record whether the input specifies UTC.
	isUTC := strings.HasSuffix(s, "Z")
	// Match the literal suffix for a UTC date-time.
	if isUTC {
		// Extend the layout without selecting a host timezone.
		layout += "Z"
	}
	// Parse the fields without consulting the host timezone database.
	t, err := time.Parse(layout, s)
	// Reject a malformed date-time.
	if err != nil {
		// Return no parsed value or suffix flag on error.
		return time.Time{}, false, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "DATE-TIME", Value: s, Detail: err.Error()})
	}
	// Return the fields and their UTC interpretation flag separately.
	return t, isUTC, nil
}

// String returns a string representation of the RuleType (either "STANDARD" or "DAYLIGHT").
func (rt RuleType) String() string {
	// Use a switch statement to return the string representation of the RuleType.
	switch rt {
	// If the RuleType is Standard, return "STANDARD".
	case Standard:
		return "STANDARD"
	// If the RuleType is Daylight, return "DAYLIGHT".
	case Daylight:
		return "DAYLIGHT"
	// If the RuleType is unknown, return "<unknown>".
	default:
		return "<unknown>"
	}
}

// String returns a table with the timezone identifier and its observances, or a
// diagnostic if a cell cannot be rendered.
func (tz Timezone) String() string {
	// Create the table with the timezone identifier in its header.
	tbl, err := tstable.New([]string{"Timezone ID", tz.TZID})
	// Do not attempt to add rows if the table could not be created.
	if err != nil {
		// Report the header error without changing the String signature.
		return fmt.Sprintf("<error creating table: %v>", err)
	}
	// Render manually constructed timezones with no rules explicitly.
	if len(tz.Rules) == 0 {
		// Add the empty state as a single row.
		if err := tbl.AddRow([]string{"Rules", "<none>"}); err != nil {
			// Report the row error rather than returning a partial table.
			return fmt.Sprintf("<error rendering timezone: %v>", err)
		}
		// Return the table containing the empty state.
		return tbl.String()
	}
	// Render rules in declaration order.
	for i, rule := range tz.Rules {
		// Separate adjacent rules, but leave the first rule at the top.
		if i > 0 {
			// Mark the end of the previous rule.
			if err := tbl.AddSeparator(); err != nil {
				// Report the separator error rather than returning a partial table.
				return fmt.Sprintf("<error rendering timezone: %v>", err)
			}
		}
		// Assemble rows common to every observance.
		rows := [][]string{
			{"Rule Type", rule.Type.String()},
			{"DTStart", rule.DTStart.Format(time.RFC3339)},
			{"TZOffsetFrom", fmt.Sprintf("%+d", rule.TZOffsetFrom)},
			{"TZOffsetTo", fmt.Sprintf("%+d", rule.TZOffsetTo)},
			{"TZName", rule.TZName},
		}
		// Add recurrence details only when a rule was supplied.
		if rule.RRule != nil {
			// Preserve the frequency, month, and weekday display order.
			rows = append(rows,
				[]string{"RRule Freq", rule.RRule.Freq},
				[]string{"RRule ByMonth", fmt.Sprintf("%d", rule.RRule.ByMonth)},
				[]string{"RRule ByDay", rule.RRule.ByDay},
			)
		}
		// Add the rows in display order.
		for _, row := range rows {
			// Detect cells rejected by the table library.
			if err := tbl.AddRow(row); err != nil {
				// Identify the row instead of silently omitting it.
				return fmt.Sprintf("<error rendering timezone %s: %v>", row[0], err)
			}
		}
	}
	// Return the completed table.
	return tbl.String()
}
