# Engineering & AI Collaboration Guidelines

## Architecture and scope

`tsicsparser` is a Go library that reads economic-calendar iCalendar (ICS)
streams and returns events with UTC timestamps. It supports a subset of RFC
5545; see the [package comment](parse.go) and [README](README.md) for usage and
limitations.

| Path | Responsibility |
| --- | --- |
| `parse.go`, `scanner.go` | Public parser and scanner entry points; UTF-8 BOM stripping and line unfolding without unescaping TEXT. |
| `parse_calendar.go` | Calendar metadata and coordination of event and timezone parsing. |
| `parse_event.go`, `parse_timezone.go` | Event fields and embedded timezone definitions. |
| `parse_property.go`, `parse_duration.go`, `parse_rrule.go` | Content-line parameters, TEXT unescaping, date/time values, durations, and recurrence rules. |
| `convert_utc.go` | Local-to-UTC conversion using embedded timezone rules. |
| `export_test.go`, `testdata/` | Test-only access to internals in `export_test.go`; ICS fixtures and golden outputs in `testdata/`. |

## API contract

- Preserve the `Parse(io.Reader, string)` and `NewICSScanner(io.Reader, string)`
  entry points and their stream-based input. The name identifies the source;
  it is not a path the library opens. `Parse` returns the first complete
  `VCALENDAR` without validating trailing content. It may read ahead and does
  not close the reader.
- Keep timezone conversion independent of the host timezone database. A
  `VEVENT` may reference a `VTIMEZONE` declared later in the calendar. Reject
  floating date-times rather than interpreting them in the host's local zone.
- Preserve end-time semantics: `DTEND` and `DURATION` are mutually exclusive.
  Without either, timed events end at their start and all-day events end at
  the next midnight UTC (exclusive).
- Keep event `RRULE` values as text after syntax checks; do not expand recurring
  events. Skip structurally valid unsupported components such as `VTODO` and
  `VALARM` without interpreting their properties.

## Quality and coding style

- **Errors:** Check every returned error and do not panic. Use the appropriate
  `tserr` constructor and wrap errors with context where appropriate.
- **Formatting:** Format Go code with `gofmt`.
- **File header:** Start every `.go` file with the thorsphere copyright notice
  and `SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0`. Follow the
  header in [`parse.go`](parse.go), including its reference to
  [`LICENSE.md`](LICENSE.md).
- **Imports:** Precede imports with a purpose comment and annotate every import
  inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Declaration comments:** Document all functions (exported or unexported),
  types, and package-level variables and constants. Start with a complete
  sentence naming the symbol, except for grouped declarations as noted below.
- **Atomic lines:** Comment every call, assignment, branch, and return,
  including defensive steps. Scaffolding such as braces needs no comment.
- **Struct fields:** Append a purpose comment to every field line, e.g.
  `ReadTimeout time.Duration // The maximum duration for reading the entire request body.`
- **Types:** State what each instance represents or provides. Explain the zero
  value when its meaning is not obvious.
- **Constants and variables:** For a group, use one doc comment plus an inline
  comment per member. A typed constant group may rely on the type's doc comment.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.

## Tests

- Add table-driven unit tests for every new feature or package function in
  the external test package `tsicsparser_test`. Use `tserr.NilFailed`,
  `tserr.NilExpected`, and `tserr.Empty` as appropriate for error assertions;
  use `tserr.EqualStr` for string mismatches and `t.Errorf` for composite values.
  When a test needs direct access to an unexported function, expose it through
  `export_test.go` rather than expanding the public API.
- Golden tests compare exact output against fixtures in `testdata/`. Update
  `.golden` files only for intentional output changes and review the diffs
  alongside the code.
- Unit tests must not require installed editors or other external binaries,
  open real network sockets, or call remote services.

## Validation

Use [`go.mod`](go.mod) as the source of truth for the minimum Go toolchain.
Run these checks from the repository root for Go changes:

- Build: `go build ./...`
- Test and verify that `tsicsparser` package coverage exceeds 85%: `go test -cover ./...`
- Vet: `go vet ./...`
- Format: `gofmt -l .` (must produce no output)

Report which checks ran, the measured `tsicsparser` package coverage, and any
failures or environment blockers.

## Changes, commits, and review

- Preserve exported signatures and observable behavior by default. In reviews,
  recommend a breaking change only when the benefit justifies the migration
  cost. Label it clearly, explain why, and give consumers migration steps.
- When changing a format or contract, update the affected code, tests,
  fixtures, Go documentation, and [README examples](README.md) together.
- Commits in this repository follow strict Conventional Commits:
  `<type>(<scope>)[!]: <imperative description>` with a header ≤72 characters,
  a mandatory parenthesized scope, a description of at least 3 characters,
  a body wrapped at 72 characters explaining what changed and why, and a
  `BREAKING CHANGE:` footer when consumers must adapt.
- AI-generated code requires human review, hardening, and an optimization pass
  before submission. This is an internal requirement.
- Follow [`CONTRIBUTING.md`](CONTRIBUTING.md) for external feedback. Use Issues
  for bug reports and feature ideas, and Discussions for questions. Direct
  code contributions via pull requests are not accepted. Report suspected
  vulnerabilities privately as described in [`SECURITY.md`](SECURITY.md).
