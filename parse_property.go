// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import packages for property parsing and error reporting.
import (
	"strings" // For string manipulation.
	"time"    // For time operations.

	"github.com/thorsphere/tserr" // For error handling.
)

// textEscapes maps RFC 5545 TEXT escape sequences to their decoded characters.
var textEscapes = strings.NewReplacer(
	`\,`, ",", // Escaped comma.
	`\;`, ";", // Escaped semicolon.
	`\\`, `\`, // Escaped backslash.
	`\n`, "\n", // Escaped newline.
	`\N`, "\n", // Alternate escaped newline.
)

// unescapeText returns the decoded RFC 5545 TEXT property value.
// Apply it once to the value after unfolding and splitting the content line.
// It leaves unrecognized escape sequences unchanged; do not use it on parameters.
func unescapeText(value string) string {
	// Decode recognized sequences in one pass so a literal backslash stays literal.
	return textEscapes.Replace(value)
}

// splitKeyParams returns the property name and its parameters, or an error
// if a parameter lacks an equals sign. Per RFC 5545 §3.2, semicolons inside
// quoted parameter values are not separators. A single quoted value is
// unwrapped; comma-separated lists are retained as raw strings.
func splitKeyParams(key string) (string, map[string]string, error) {
	// Separate the property name, which cannot contain a quoted value.
	keyBase, rest, more := strings.Cut(key, ";")
	// Initialize the parameter map even when the property has no parameters.
	params := make(map[string]string)
	// Consume one parameter at a time, including empty segments so they can be rejected.
	for more {
		// Isolate the next parameter without splitting semicolons in quoted values.
		param, remaining, found := cutUnquoted(rest, ';')
		// Retain the rest for the next iteration.
		rest, more = remaining, found
		// Separate the parameter name from the raw value at the first equals sign.
		name, value, ok := strings.Cut(param, "=")
		// Reject a parameter without a name/value separator.
		if !ok {
			// Report the offending parameter.
			return keyBase, nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "property parameter", Value: param, Detail: "expected name=value"})
		}
		// Strip quotes only when one quoted value occupies the entire string.
		if len(value) >= 2 && value[0] == '"' && strings.IndexByte(value[1:], '"') == len(value)-2 {
			// Store the scalar value without its enclosing quotes.
			value = value[1 : len(value)-1]
		}
		// Store the value under its original parameter name.
		params[name] = value
	}
	// Return the base key and the map of parameters.
	return keyBase, params, nil
}

// parseICSDate returns the date represented by s at midnight UTC, or an
// error if s is not an RFC 5545 DATE. DATE values do not specify a time zone.
func parseICSDate(s string) (time.Time, error) {
	// time.Parse returns UTC when the layout has no zone indicator,
	// and the date-only layout has no time components, so the result
	// is midnight UTC by construction.
	t, err := time.Parse("20060102", s)
	// If there is an error during parsing, return a zero time.Time value and
	// an error indicating invalid format.
	if err != nil {
		return time.Time{}, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "date", Value: s, Detail: err.Error()})
	}
	// Return the parsed time.Time value and a nil error, indicating successful parsing.
	return t, nil
}

// splitKeyValue returns the raw property key and value from line, or an
// error if no colon occurs outside quoted parameter values.
func splitKeyValue(line string) (*keyValue, error) {
	// Separate the key from the value without treating quoted colons as delimiters.
	key, value, ok := cutUnquoted(line, ':')
	// Reject lines without a property value separator.
	if !ok {
		// Report the malformed content line.
		return nil, tserr.InvalidFormat(&tserr.InvalidFormatArgs{F: "property line", Value: line, Detail: "missing ':' separator"})
	}
	// Return the raw key and value without interpreting the value's contents.
	return &keyValue{Key: key, Value: value}, nil
}

// cutUnquoted returns the strings before and after the first sep outside
// double quotes, and reports whether such a separator was found in s.
func cutUnquoted(s string, sep byte) (string, string, bool) {
	// Start outside a quoted parameter value.
	quoted := false
	// Inspect bytes up to the separator; quote and separator bytes are ASCII.
	for i := 0; i < len(s); i++ {
		// Distinguish quotes from candidate separators.
		switch s[i] {
		case '"':
			// Toggle whether the current byte is inside a quoted value.
			quoted = !quoted
		case sep:
			// Only separators outside quotes split the string.
			if !quoted {
				// Return the slices on either side of the separator.
				return s[:i], s[i+1:], true
			}
		}
	}
	// Without a separator, the entire input is the part before it.
	return s, "", false
}
