// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser_test

// Import necessary packages for testing and ICS parsing.
import (
	"errors"         // Import the errors package for error handling.
	"io"             // Import the io package for composing input readers.
	"strings"        // Import the strings package for string manipulation.
	"testing"        // Import the testing package for writing test cases.
	"testing/iotest" // Import the iotest package for short and failing reads.

	"github.com/thorsphere/tserr"       // Import the tserr package for error handling.
	"github.com/thorsphere/tsfio"       // Import the tsfio package for file handling utilities.
	"github.com/thorsphere/tsicsparser" // Import the tsicsparser package to test the ICSScanner.
)

// faultyReader provides bytes followed by a persistent read error.
type faultyReader struct {
	data []byte // The data to be read.
	err  error  // The error to be returned on subsequent reads.
	pos  int    // The current position in the data.
}

// Read returns available bytes in p, or the configured error once they are exhausted.
func (r *faultyReader) Read(p []byte) (int, error) {
	// If we have reached the end of the data, return the error.
	if r.pos >= len(r.data) {
		return 0, r.err
	}
	// Copy the data from the current position to the end of the buffer.
	n := copy(p, r.data[r.pos:])
	// Advance the position by the number of bytes read.
	r.pos += n
	// Return the number of bytes read and nil to indicate success.
	return n, nil
}

// TestICSScanner tests the ICSScanner by reading a sample ICS file and comparing the output
// against a golden file. It ensures that the scanner correctly handles line folding and
// produces the expected output.
func TestICSScanner(t *testing.T) {
	// Define the path to the ICS file that will be used for testing.
	fn := "testdata/scanner.ics"
	// Open the ICS file for reading using the tsfio package, which provides file handling utilities.
	f, e := tsfio.OpenFile(tsfio.Filename(fn))
	// If there is an error opening the file, we report it and stop the test.
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: fn, Err: e}))
	}
	// Ensure the file is closed after the test completes to avoid resource leaks.
	t.Cleanup(func() {
		// Check for an error while closing the fixture.
		if err := f.Close(); err != nil {
			// Report the unexpected close error.
			t.Error(tserr.Op(&tserr.OpArgs{Op: "Close", Fn: fn, Err: err}))
		}
	})
	// Create a new ICSScanner to read from the opened file.
	s := tsicsparser.NewICSScanner(f, fn)
	// Use a strings.Builder to efficiently build the output string from the scanned lines.
	b := strings.Builder{}
	// Scan through the ICS file, appending each line to the builder.
	for s.Scan() {
		// Append the unfolded line; Builder writes never return an error.
		b.WriteString(s.Text())
		// Separate the unfolded lines in the golden output.
		b.WriteByte('\n')
	}
	// Check for any errors that occurred during scanning and report them.
	if err := s.Err(); err != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "Scan", Fn: fn, Err: err}))
	}
	// Evaluate the output against the golden file to ensure correctness.
	if err := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: "scanner", Data: b.String()}); err != nil {
		t.Fatal(err)
	}
}

// TestICSScannerPreservesEscapes checks that unfolding never decodes values or parameters.
func TestICSScannerPreservesEscapes(t *testing.T) {
	// Cover an escape split by a fold and a quoted parameter with literal backslashes.
	tests := []struct {
		name  string // The subtest name.
		input string // The physical input lines.
		want  string // The unfolded content line.
	}{
		{name: "escape crosses fold", input: "SUMMARY:one\\\r\n\tnTwo\r\n", want: `SUMMARY:one\nTwo`},
		{name: "quoted parameter", input: `X-PROP;X-LABEL="C:\new;folder":a\,b` + "\n", want: `X-PROP;X-LABEL="C:\new;folder":a\,b`},
	}
	// Scan each content line independently.
	for _, tt := range tests {
		// Run the named scanner case.
		t.Run(tt.name, func(t *testing.T) {
			// Construct a scanner over the physical lines.
			s := tsicsparser.NewICSScanner(strings.NewReader(tt.input), tt.name)
			// Require the scanner to produce a content line.
			if !s.Scan() {
				// Report a missing line with any scanner error.
				t.Fatalf("Scan returned false: %v", s.Err())
			}
			// Check the raw unfolded line.
			if got := s.Text(); got != tt.want {
				// Report a change to the content or its escapes.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "line", Want: tt.want, Actual: got}))
			}
			// Verify that folding did not produce an extra line.
			if s.Scan() {
				// Report the extra content.
				t.Errorf("unexpected second content line %q", s.Text())
			}
			// Check for a scanning error after reading the input.
			if err := s.Err(); err != nil {
				// Report the unexpected scanning error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Scan", Err: err}))
			}
		})
	}
}

// TestICSScannerStream checks line handling when the input arrives one byte at a time.
func TestICSScannerStream(t *testing.T) {
	// Cover BOM handling, lookahead, and the bytes surrounding each fold.
	tests := []struct {
		name  string   // The subtest name.
		input string   // The physical input bytes.
		want  []string // The expected unfolded lines.
	}{
		{name: "empty"},
		{name: "BOM only", input: "\xef\xbb\xbf"},
		{name: "BOM before blank line", input: "\xef\xbb\xbf\r\n", want: []string{""}},
		{name: "partial BOM", input: "\xef\xbb", want: []string{"\xef\xbb"}},
		{name: "BOM after first line", input: "X:first\n\xef\xbb\xbfX:second", want: []string{"X:first", "\xef\xbb\xbfX:second"}},
		{name: "folded UTF-8 and whitespace", input: "\xef\xbb\xbfX:caf\xc3\r\n \xa9\n\t extra\r\n\r\nX:last", want: []string{"X:café extra", "", "X:last"}},
		{name: "empty continuation", input: "\n \n\t\nX:last", want: []string{"", "X:last"}},
		{name: "extra carriage return", input: "X:value\r\r\n", want: []string{"X:value\r"}},
	}
	// Run each case with physical reads split at every byte.
	for _, tt := range tests {
		// Report failures under the stream scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Construct a scanner whose reads can split a BOM or a line ending.
			s := tsicsparser.NewICSScanner(iotest.OneByteReader(strings.NewReader(tt.input)), tt.name)
			// Check each expected content line in sequence.
			for i, want := range tt.want {
				// Require a token even when the expected line is empty.
				if !s.Scan() {
					// Report where scanning terminated early.
					t.Fatalf("line %d: Scan returned false: %v", i+1, s.Err())
				}
				// Compare the token without normalizing its bytes.
				if got := s.Text(); got != want {
					// Report differences in the content line.
					t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "line", Want: want, Actual: got}))
				}
			}
			// Require the scanner to stop after the expected tokens.
			if s.Scan() {
				// Report unexpected trailing content, including an empty token.
				t.Errorf("unexpected extra line %q", s.Text())
			}
			// Require a clean EOF.
			if err := s.Err(); err != nil {
				// Report the unexpected scanning error.
				t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Scan", Err: err}))
			}
		})
	}
}

// TestICSScannerUnfoldedLimit checks that the scanner enforces the byte limit without yielding partial lines.
func TestICSScannerUnfoldedLimit(t *testing.T) {
	// Use the documented limit and a two-byte character to distinguish bytes from runes.
	const limit = 10 * 1024 * 1024
	// Build a continuation with exactly one KiB of content after unfolding.
	fold := "\t" + strings.Repeat("é", 512) + "\r\n"
	// Build a folded property with exactly 10 MiB of content, including its property name.
	exact := "X:" + strings.Repeat("a", 1022) + "\r\n" + strings.Repeat(fold, limit/1024-1)
	// Build a single physical line of exactly the same content length.
	physical := "X:" + strings.Repeat("a", limit-2)
	// Cover both forms at and above the cap, including a continuation too large to tokenize.
	tests := []struct {
		name    string // The subtest name.
		input   string // The physical lines making up one property.
		wantErr bool   // Whether the property exceeds the cap.
	}{
		{name: "folded exact with empty continuation", input: exact + " \n"},
		{name: "folded one byte over", input: exact + " x\n", wantErr: true},
		{name: "unfolded exact with BOM and CRLF", input: "\xef\xbb\xbf" + physical + "\r\n"},
		{name: "unfolded one byte over", input: physical + "x\n", wantErr: true},
		{name: "physical continuation over buffer", input: "X:prefix\n " + physical + "xxxxxxxx\n", wantErr: true},
	}
	// Check the first token, the scanner status, and any following tokens.
	for _, tt := range tests {
		// Report failures under the relevant boundary case.
		t.Run(tt.name, func(t *testing.T) {
			// Supply a following property to verify that scanning stops only on errors.
			r := io.MultiReader(strings.NewReader(tt.input), strings.NewReader("X:next\n"))
			// Scan the property with the default limit.
			s := tsicsparser.NewICSScanner(r, tt.name)
			// Read the first token, if accepted.
			ok := s.Scan()
			// Check that an oversized property is rejected without publishing any bytes.
			if tt.wantErr {
				// Reject success or a partially published token.
				if ok || s.Text() != "" {
					// Report only the length, not the oversized property itself.
					t.Fatalf("Scan = %t, token length = %d; want false and no token", ok, len(s.Text()))
				}
				// Require an unfolded-line error that reports the configured byte limit.
				if err := s.Err(); err == nil || !strings.Contains(err.Error(), "unfolded content line") || !strings.Contains(err.Error(), "10485760 bytes") {
					// Report a missing or misleading error.
					t.Errorf("Err() = %v; want unfolded content line limit error", err)
				}
				// Check that scanning does not resume after the error.
				if s.Scan() {
					// Report unexpected recovery.
					t.Error("Scan resumed after exceeding the limit")
				}
				// The scanner is done after the error.
				return
			}
			// Require a complete property at the exact byte limit.
			if !ok || len(s.Text()) != limit {
				// Report an incorrect boundary decision.
				t.Fatalf("Scan = %t, token length = %d, error = %v; want a %d-byte token", ok, len(s.Text()), s.Err(), limit)
			}
			// Require the next property to remain available.
			if !s.Scan() || s.Text() != "X:next" {
				// Report broken lookahead without printing a large token.
				t.Fatalf("expected X:next after the limit-sized line; scanner error: %v", s.Err())
			}
			// Check that accepting a line at the limit did not set an error.
			if err := s.Err(); err != nil {
				// Report the unexpected scanning error.
				t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Scan", Err: err}))
			}
		})
	}
}

// TestParseUnfoldedLimit checks that Parse applies the same limit when it collects and reparses event lines.
func TestParseUnfoldedLimit(t *testing.T) {
	// Start a valid event with a SUMMARY property whose first line is 1024 bytes.
	header := "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//Example//Calendar//EN\nBEGIN:VEVENT\nDTSTART:20250101T120000Z\nSUMMARY:" + strings.Repeat("x", 1024-len("SUMMARY:")) + "\n"
	// Use folded lines to reach the documented 10 MiB limit.
	folds := strings.Repeat(" "+strings.Repeat("x", 1024)+"\n", 10*1024-1)
	// Check both the exact limit and a continuation that takes the line over it.
	tests := []struct {
		name         string // The subtest name.
		continuation string // Additional folded content.
		wantErr      bool   // Whether Parse should reject the event.
	}{
		{name: "at limit"},
		{name: "over limit", continuation: " x\n", wantErr: true},
	}
	// Parse each calendar independently.
	for _, tt := range tests {
		// Report failures under the relevant boundary case.
		t.Run(tt.name, func(t *testing.T) {
			// Complete the calendar after the last continuation.
			r := io.MultiReader(strings.NewReader(header), strings.NewReader(folds), strings.NewReader(tt.continuation+"END:VEVENT\nEND:VCALENDAR\n"))
			// Parse the calendar through the public API.
			cal, err := tsicsparser.Parse(r, tt.name)
			// Check that oversized event properties surface the scanner error.
			if tt.wantErr {
				// Check that no calendar or structural error masks the size limit.
				if cal != nil || err == nil || !strings.Contains(err.Error(), "unfolded content line") {
					// Report the result without printing the calendar contents.
					t.Errorf("Parse returned a calendar: %t, error: %v; want unfolded content line limit error", cal != nil, err)
				}
				// There is no event to inspect in the rejected case.
				return
			}
			// Require the exact-limit event to parse successfully on the second pass.
			if err != nil {
				// Report the unexpected parser error.
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Parse", Err: err}))
			}
			// Check that the complete summary was retained.
			if cal == nil || len(cal.Events) != 1 || len(cal.Events[0].Summary) != 10*1024*1024-len("SUMMARY:") {
				// Report missing or truncated event data.
				t.Error("Parse did not retain the complete limit-sized summary")
			}
		})
	}
}

// TestICSScannerReadError checks that scanning stops on the first read failure.
func TestICSScannerReadError(t *testing.T) {
	// Cover a failure during BOM detection and one after a complete folded line.
	tests := []struct {
		name   string // The subtest name.
		prefix string // The bytes returned before the timeout.
		want   string // The token returned before scanning stops.
	}{
		{name: "during BOM detection", prefix: "\xef", want: "\xef"},
		{name: "after folded line", prefix: "X:one\n two\n", want: "X:onetwo"},
	}
	// Check that neither read failure is lost while scanning ahead.
	for _, tt := range tests {
		// Report failures under the read scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Keep the prefix in a separate reader so it is returned on the first read.
			r := io.MultiReader(strings.NewReader(tt.prefix), strings.NewReader("X:later\n"))
			// Inject a one-off failure on the second read and leave more input available.
			s := tsicsparser.NewICSScanner(iotest.TimeoutReader(r), tt.name)
			// Require the available bytes to be returned before scanning stops.
			if !s.Scan() {
				// Report a premature stop and its error.
				t.Fatalf("Scan returned false: %v", s.Err())
			}
			// Compare the token preceding the failure.
			if got := s.Text(); got != tt.want {
				// Report missing or unexpected bytes.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "line", Want: tt.want, Actual: got}))
			}
			// Require a permanent stop after the read failure.
			if s.Scan() {
				// Report input that was read past the failure.
				t.Errorf("Scan read past the timeout: %q", s.Text())
			}
			// Check the original error identity rather than its message.
			if err := s.Err(); !errors.Is(err, iotest.ErrTimeout) {
				// Report a masked or replaced timeout.
				t.Error(tserr.UnexpectedError(&tserr.UnexpectedErrorArgs{Expected: iotest.ErrTimeout, Actual: err}))
			}
		})
	}
}

// TestICSScannerWithoutInput checks scanners that have no reader to scan.
func TestICSScannerWithoutInput(t *testing.T) {
	// Distinguish an empty zero value from an invalid reader argument.
	tests := []struct {
		name    string                  // The subtest name.
		scanner *tsicsparser.ICSScanner // The scanner to inspect.
		wantErr bool                    // Whether Err should report a problem.
	}{
		{name: "zero value", scanner: &tsicsparser.ICSScanner{}},
		{name: "nil reader", scanner: tsicsparser.NewICSScanner(nil, "nil reader"), wantErr: true},
	}
	// Check both cases without calling into an absent reader.
	for _, tt := range tests {
		// Report failures under the initialization scenario.
		t.Run(tt.name, func(t *testing.T) {
			// Neither scanner should produce a token.
			if tt.scanner.Scan() {
				// Report the unexpected token.
				t.Errorf("unexpected line %q", tt.scanner.Text())
			}
			// Read the scanner status after it stops.
			err := tt.scanner.Err()
			// Check that the nil reader is reported.
			if tt.wantErr && err == nil {
				// Report the missing error.
				t.Error(tserr.NilFailed("Err"))
			}
			// Check that the zero value is not an error.
			if !tt.wantErr && err != nil {
				// Report the unexpected error.
				t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "Scan", Err: err}))
			}
		})
	}
}

// TestScanNil tests the behavior of the ICSScanner when it is nil.
// It ensures that calling Scan on a nil ICSScanner returns false, as expected.
func TestScanNil(t *testing.T) {
	// Test the behavior of the ICSScanner when it is nil.
	var s *tsicsparser.ICSScanner
	// Call Scan on a nil ICSScanner and check that it returns false.
	if s.Scan() {
		t.Fatal(tserr.NilFailed("Scan"))
	}
}

// TestTextNil tests the behavior of the ICSScanner when it is nil.
// It ensures that calling Text on a nil ICSScanner returns an empty string, as expected.
func TestTextNil(t *testing.T) {
	// Test the behavior of the ICSScanner when it is nil.
	var s *tsicsparser.ICSScanner
	// Call Text on a nil ICSScanner and check that it returns an empty string.
	if s.Text() != "" {
		t.Fatal(tserr.NilFailed("Text"))
	}
}

// TestReadLineNil tests the behavior of the ICSScanner when it is nil.
// It ensures that calling readLine on a nil ICSScanner returns an empty string and false, as expected.
func TestReadLineNil(t *testing.T) {
	// Test the behavior of the ICSScanner when it is nil.
	var s *tsicsparser.ICSScanner
	// Call readLine on a nil ICSScanner and check that it returns an empty string and false.
	str, b := s.ExportReadLine()
	// If str is not empty, the test has failed.
	if str != "" {
		t.Fatal(tserr.Return(&tserr.ReturnArgs{Op: "readLine", Actual: str, Want: ""}))
	}
	// If b is true, the test has failed.
	if b {
		t.Fatal(tserr.Return(&tserr.ReturnArgs{Op: "readLine", Actual: "true", Want: "false"}))
	}
}

// TestErrNil tests the behavior of the ICSScanner when it is nil.
// It ensures that calling Err on a nil ICSScanner returns an error, as expected.
func TestErrNil(t *testing.T) {
	// Test the behavior of the ICSScanner when it is nil.
	var s *tsicsparser.ICSScanner
	// Call Err on a nil ICSScanner and check that it returns an error.
	if s.Err() == nil {
		t.Fatal(tserr.NilFailed("Err"))
	}
}

// TestParseCalScannerErr tests that an I/O error from the
// scanner is surfaced, not masked by "Unexpected end of input".
func TestParseCalScannerErr(t *testing.T) {
	// A valid calendar header up to the point where the reader fails.
	head := "BEGIN:VCALENDAR\nVERSION:2.0\nPRODID:+//Thorsphere//tsicsparser//en\n"
	// Create a new ICSScanner to read from a faulty reader.
	s := tsicsparser.NewICSScanner(
		&faultyReader{data: []byte(head), err: errors.New("disk read failed")},
		"test")
	// Call ParseCalendar on the faulty scanner and check that it
	// returns an error.
	_, err := tsicsparser.ParseCalendar(s)
	// If there is no error, the test has failed.
	if err == nil {
		t.Fatal(tserr.NilFailed("scanner I/O error should surface"))
	}
	// The error must be the I/O error, not the structural
	// "Unexpected end of input while parsing calendar".
	if !strings.Contains(err.Error(), "disk read failed") {
		t.Fatal(tserr.UnexpectedError(&tserr.UnexpectedErrorArgs{Expected: errors.New("scanner I/O error"), Actual: err}))
	}
}

// TestParseEventScannerErr tests that an I/O error from the
// scanner is surfaced by parseEvent, not masked by the
// "NotFound END:VEVENT" structural error returned when the stream
// ends before the component close.
func TestParseEventScannerErr(t *testing.T) {
	// A valid event header up to the point where the reader fails.
	// BEGIN:VEVENT is consumed by the caller (mirroring parseCalendar),
	// so the body starts at DTSTART.
	head := "DTSTART:20250101T120000Z\nSUMMARY:Test\n"
	// Create a new ICSScanner to read from a faulty reader.
	s := tsicsparser.NewICSScanner(
		&faultyReader{data: []byte(head), err: errors.New("disk read failed")},
		"test")
	// Call ParseEvent on the faulty scanner and check that it
	// returns an error.
	_, err := tsicsparser.ParseEvent(s, nil)
	// If there is no error, the test has failed.
	if err == nil {
		t.Fatal(tserr.NilFailed("scanner I/O error should surface"))
	}
	// The error must be the I/O error, not the structural
	// "NotFound END:VEVENT".
	if !strings.Contains(err.Error(), "disk read failed") {
		t.Fatal(tserr.UnexpectedError(&tserr.UnexpectedErrorArgs{Expected: errors.New("scanner I/O error"), Actual: err}))
	}
}

// TestParseTimezoneScannerErr tests that an I/O error from the
// scanner is surfaced by parseTimezone, not masked by the
// "NotFound END:VTIMEZONE" structural error returned when the stream
// ends before the component close.
func TestParseTimezoneScannerErr(t *testing.T) {
	// A valid VTIMEZONE header up to the point where the reader fails.
	// BEGIN:VTIMEZONE is consumed by the caller (mirroring parseCalendar),
	// so the body starts at TZID.
	head := "TZID:US-Eastern\nBEGIN:STANDARD\nDTSTART:19701101T020000\n"
	// Create a new ICSScanner to read from a faulty reader.
	s := tsicsparser.NewICSScanner(
		&faultyReader{data: []byte(head), err: errors.New("disk read failed")},
		"test")
	// Call ParseTimezone on the faulty scanner and check that it
	// returns an error.
	_, err := tsicsparser.ParseTimezone(s)
	// If there is no error, the test has failed.
	if err == nil {
		t.Fatal(tserr.NilFailed("scanner I/O error should surface"))
	}
	// The error must be the I/O error, not the structural
	// "NotFound END:VTIMEZONE".
	if !strings.Contains(err.Error(), "disk read failed") {
		t.Fatal(tserr.UnexpectedError(&tserr.UnexpectedErrorArgs{Expected: errors.New("scanner I/O error"), Actual: err}))
	}
}

// TestCollectRawBlockScannerErr tests that an I/O error from the
// scanner is surfaced by collectRawBlock, not masked by the
// "NotFound END:<block>" structural error returned when the stream
// ends before the block close.
func TestCollectRawBlockScannerErr(t *testing.T) {
	// A valid VEVENT body up to the point where the reader fails.
	// BEGIN:VEVENT is consumed by the caller (mirroring parseCalendar),
	// so the body starts at DTSTART.
	head := "DTSTART:20250101T120000Z\nSUMMARY:Test\n"
	// Create a new ICSScanner to read from a faulty reader.
	s := tsicsparser.NewICSScanner(
		&faultyReader{data: []byte(head), err: errors.New("disk read failed")},
		"test")
	// Call CollectRawBlock on the faulty scanner and check that it
	// returns an error.
	_, err := tsicsparser.CollectRawBlock(s, "VEVENT")
	// If there is no error, the test has failed.
	if err == nil {
		t.Fatal(tserr.NilFailed("scanner I/O error should surface"))
	}
	// The error must be the I/O error, not the structural
	// "NotFound END:VEVENT".
	if !strings.Contains(err.Error(), "disk read failed") {
		t.Fatal(tserr.UnexpectedError(&tserr.UnexpectedErrorArgs{Expected: errors.New("scanner I/O error"), Actual: err}))
	}
}
