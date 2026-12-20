// Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsicsparser

// Import necessary packages for ICS parsing and error handling.
import (
	"bufio"   // Import the bufio package for buffered I/O operations.
	"io"      // Import the io package for I/O primitives.
	"strings" // Import the strings package for string manipulation.

	"github.com/thorsphere/tserr" // Import the tserr package for error handling.
)

// maxUnfoldedLineSize is the maximum content-line length in bytes after unfolding.
const maxUnfoldedLineSize = 10 * 1024 * 1024

// maxBufferSize is the physical-line buffer ceiling, including space for a
// UTF-8 BOM, a fold marker, and CRLF so framing does not count against the limit.
const maxBufferSize = maxUnfoldedLineSize + 3 + 1 + 2

// ICSScanner reads unfolded iCalendar content lines. The zero value yields no
// lines and no error; use NewICSScanner to read from an input stream.
// It accepts CRLF or LF line endings and rejects content lines longer than
// 10 MiB after unfolding, without returning a truncated line.
type ICSScanner struct {
	scanner      *bufio.Scanner // The underlying bufio.Scanner that reads from the input stream.
	name         string         // The name of the ICS file or source being scanned.
	currentLine  string         // The current line that has been scanned and is returned by Text().
	nextLine     string         // The next line that has been scanned and is ready to be processed.
	hasLooked    bool           // A flag indicating whether we have looked ahead to the next line.
	currentErr   error          // Any error that occurred during scanning.
	overlongFold bool           // Whether the physical buffer filled while reading a continuation.
}

// NewICSScanner returns a scanner for r that skips a leading UTF-8 BOM. The
// name identifies the source. If r is nil, the scanner reports an error.
func NewICSScanner(r io.Reader, name string) *ICSScanner {
	// Reject a nil reader rather than passing it to bufio.Scanner.
	if r == nil {
		// Return a stopped scanner with an error available through Err.
		return &ICSScanner{name: name, currentErr: tserr.NilPtr()}
	}
	// Let bufio.Scanner own all input reads and their errors.
	scanner := bufio.NewScanner(r)
	// Keep the split function's lookahead status on the returned scanner.
	s := &ICSScanner{scanner: scanner, name: name}
	// Strip a BOM only at the start of the input.
	first := true
	// Use the standard line splitter after handling the BOM prefix.
	scanner.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		// Later physical lines must not lose any bytes beyond their line endings.
		if !first {
			// Split a regular CRLF or LF line.
			advance, token, err := bufio.ScanLines(data, atEOF)
			// At the buffer ceiling a missing terminator will cause a physical-line error.
			if advance == 0 && len(data) == maxBufferSize {
				// Record whether the oversized physical line belongs to the current content line.
				s.overlongFold = data[0] == ' ' || data[0] == '\t'
			}
			// Return the standard split result.
			return advance, token, err
		}
		// Spell the UTF-8 BOM as bytes so it need not be valid text on a short read.
		const bom = "\xef\xbb\xbf"
		// Wait only if the bytes received so far could be a partial BOM.
		if !atEOF && len(data) < len(bom) && string(data) == bom[:len(data)] {
			// Request more bytes without consuming the partial prefix.
			return 0, nil, nil
		}
		// Keep the input intact unless it starts with a complete BOM.
		skip := 0
		// Check for the complete prefix once enough input is available.
		if len(data) >= len(bom) && string(data[:len(bom)]) == bom {
			// Exclude the BOM from the first physical line.
			skip = len(bom)
		}
		// Split the first line, excluding any BOM.
		advance, token, err := bufio.ScanLines(data[skip:], atEOF)
		// Keep the prefix buffered while the first physical line is incomplete.
		if advance == 0 && !atEOF {
			// Request more input without committing to a new stream position.
			return 0, token, err
		}
		// Commit the first split, including a stream that contains only a BOM.
		first = false
		// Account for the skipped bytes without including them in the token.
		return skip + advance, token, err
	})
	// Preallocate 64 KiB for physical lines.
	buf := make([]byte, 0, 64*1024)
	// Allow the buffer to grow for long physical lines.
	scanner.Buffer(buf, maxBufferSize)
	// Return the initialized scanner.
	return s
}

// Scan advances to the next unfolded content line and reports whether one was
// read. It removes exactly one leading space or tab from each continuation.
// It reads ahead to find continuations and may have an error to report even
// after returning a line.
// After Scan returns false, call Err to distinguish EOF from a scanning error.
func (s *ICSScanner) Scan() bool {
	// Stop if the scanner is absent or a previous read failed.
	if s == nil || s.currentErr != nil {
		// No line can be delivered in either case.
		return false
	}
	// Start with the next physical line, which may already be buffered as lookahead.
	line, ok := s.readLine()
	// Stop if no physical line is available.
	if !ok {
		// Nothing was read for this content line.
		return false
	}
	// Count only the bytes returned by the splitter, without the BOM or line ending.
	size := len(line)
	// Reject an oversized first physical line without reading ahead.
	if size > maxUnfoldedLineSize {
		// Record the limit error without publishing the oversized line.
		s.currentErr = tserr.TooLarge(&tserr.TooLargeArgs{F: "unfolded content line", Actual: int64(size), MaxBytes: maxUnfoldedLineSize})
		// No content line is available.
		return false
	}
	// Allocate a builder only if a continuation is found.
	var unfolded strings.Builder
	// Track whether the first physical line has been copied into the builder.
	folded := false
	// Read ahead until the next content line or the end of the available input.
	for {
		// Read one physical line beyond the accumulated content.
		next, ok := s.readLine()
		// Stop unfolding at EOF or a read error.
		if !ok {
			// A continuation that exceeds the physical buffer also exceeds the unfolded limit.
			if s.overlongFold && s.currentErr == bufio.ErrTooLong {
				// Report the unfolded limit using the bytes already seen as a lower bound.
				s.currentErr = tserr.TooLarge(&tserr.TooLargeArgs{F: "unfolded content line prefix", Actual: int64(size) + maxBufferSize - 1, MaxBytes: maxUnfoldedLineSize})
				// Do not publish the partial content line.
				return false
			}
			break
		}
		// Save the next non-continuation, including a blank physical line.
		if next == "" || (next[0] != ' ' && next[0] != '\t') {
			// Buffer the line for the next Scan call.
			s.nextLine = next
			// Mark the lookahead as present even if it is empty.
			s.hasLooked = true
			// The current content line is complete.
			break
		}
		// Include the continuation bytes but not its first space or tab.
		size += len(next) - 1
		// Stop before copying any bytes from the continuation that crosses the limit.
		if size > maxUnfoldedLineSize {
			// Record the size reached so far without publishing the incomplete line.
			s.currentErr = tserr.TooLarge(&tserr.TooLargeArgs{F: "unfolded content line", Actual: int64(size), MaxBytes: maxUnfoldedLineSize})
			// No content line is available.
			return false
		}
		// Copy the first physical line only when a fold is present.
		if !folded {
			// Append the first line; strings.Builder.WriteString always returns nil.
			unfolded.WriteString(line)
			// Keep subsequent continuations from copying the first line again.
			folded = true
		}
		// Append the continuation after removing exactly its first whitespace byte.
		unfolded.WriteString(next[1:])
	}
	// Use the assembled text only if at least one continuation was consumed.
	if folded {
		// Replace the original physical line with the unfolded content.
		line = unfolded.String()
	}
	// Publish the content line for Text.
	s.currentLine = line
	// Return true to indicate that we have successfully scanned a line.
	return true
}

// Text returns the current unfolded content line with escape sequences intact.
func (s *ICSScanner) Text() string {
	// If the scanner is nil, we cannot return any text, so we return an empty string.
	if s == nil {
		return ""
	}
	// Return the unfolded line without interpreting content escapes.
	return s.currentLine
}

// Err returns the first scanning error, if any, or an error for a nil receiver.
func (s *ICSScanner) Err() error {
	// Report a nil receiver as an error.
	if s == nil {
		return tserr.NilPtr()
	}
	// Return the current error that occurred during scanning, if any.
	return s.currentErr
}

// readLine returns the next physical line and reports whether one was read.
func (s *ICSScanner) readLine() (string, bool) {
	// A nil or uninitialized scanner has no physical lines.
	if s == nil || s.scanner == nil {
		// Report that no line was read.
		return "", false
	}
	// Serve buffered lookahead before reading from the input.
	if s.hasLooked {
		// Keep the line while clearing the lookahead slot.
		line := s.nextLine
		// Release the buffered string and mark the slot empty.
		s.nextLine, s.hasLooked = "", false
		// Return the buffered physical line.
		return line, true
	}
	// If we haven't looked ahead, we read the next line from the scanner.
	if s.scanner.Scan() {
		// The line splitter already removed the line ending; preserve the remaining bytes.
		return s.scanner.Text(), true
	}
	// If we cannot read the next line, we check if there was an error during scanning.
	if err := s.scanner.Err(); err != nil {
		// If there is an error, we return the error.
		s.currentErr = err
	}
	// If we cannot read the next line, we return an empty string and
	// false to indicate that we cannot continue scanning.
	return "", false
}
