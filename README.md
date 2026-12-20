# tsicsparser

[![PkgGoDev](https://pkg.go.dev/badge/mod/github.com/thorsphere/tsicsparser)](https://pkg.go.dev/mod/github.com/thorsphere/tsicsparser)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/tsicsparser)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/tsicsparser)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/tsicsparser)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/tsicsparser/badge)](https://www.codefactor.io/repository/github/thorsphere/tsicsparser)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/tsicsparser)

---

**tsicsparser** is a Go library that reads economic-calendar iCalendar (`.ics`) streams and returns events with UTC timestamps. It supports a subset of RFC 5545 and uses embedded timezone rules rather than the host timezone database.

---

## Features

- **Stream-based API**: use `Parse` to extract supported fields from the first `VCALENDAR`, or `NewICSScanner` to read unfolded lines without parsing components.
- **UTC conversion**: converts `DTSTART` and `DTEND` with a `TZID` using the calendar's embedded `VTIMEZONE` rules. A referenced timezone may appear after the event.
- **Supported iCalendar features**:
  - Line folding/unfolding per §3.1, with UTF-8 BOM stripping.
  - Positive event `DURATION` values (e.g. `PT1H30M`, `P1DT2H`, `P7W`), with overflow protection. Weeks must stand alone, and specifying hours and seconds together requires an explicit minute component (e.g. `PT1H0M2S`).
    For all-day events (`DTSTART;VALUE=DATE`), use a day or week duration such as `P1D` or `P2W`; time components are rejected even if they add up to whole days (e.g. use `P1D` instead of `PT24H`).
  - All-day events (`VALUE=DATE`), normalized to midnight UTC with an exclusive `End`.
  - `DTSTART` is required. If given, `DTEND` must match the value type of `DTSTART`, be strictly later, and not appear alongside `DURATION`.
  - Basic event `RRULE` syntax checks: no repeated parts, a required `FREQ`, positive `COUNT`/`INTERVAL` values, and mutually exclusive `UNTIL` and `COUNT`.
  - Nested sub-components such as `VALARM` are consumed and discarded safely.
- **Structured output**: inspect the returned `Calendar` and its events directly, or use `Calendar.String()` for a debug table.
- **Typed parsing errors**: parser diagnostics use [`tserr`](https://pkg.go.dev/github.com/thorsphere/tserr). I/O errors from the reader can be returned unchanged.

---

## Getting Started

### Prerequisites

- Go **1.27.5** or newer, as declared in [`go.mod`](go.mod).

### Installation

```bash
go get github.com/thorsphere/tsicsparser
```

---

## Usage

`Parse(r io.Reader, name string) (*Calendar, error)` reads from `r`. The caller opens and closes the input; `name` labels the source in errors and is not a path the library opens. `Parse` returns the first complete `VCALENDAR` without validating trailing content. It may read ahead, so don't call it repeatedly on the same reader to parse concatenated calendars.

```go
package main

import (
    "fmt"
    "os"

    "github.com/thorsphere/tsicsparser"
)

func main() {
    f, err := os.Open("calendar.ics")
    if err != nil {
        panic(err)
    }
    defer f.Close()

    cal, err := tsicsparser.Parse(f, "calendar.ics")
    if err != nil {
        panic(err)
    }

    fmt.Print(cal.String())
}
```

  Use `testdata/cal.ics` as the input path to try the example below.

### Key types

| Type | Description |
| --- | --- |
| `Calendar` | Top-level result: `ProdId`, `Version`, `Calscale`, `Method`, `Name`, `Timezones`, `Events`. |
| `Event` | `Uid`, `Summary`, `Location`, `Start`/`End` (UTC), `RRule` (unfolded text), `AllDay`. |
| `Timezones` / `Timezone` | Declared `VTIMEZONE` blocks; `Timezones.Lookup(tzid)` resolves a TZID. |
| `TimezoneRule` | A `STANDARD` or `DAYLIGHT` transition rule with offsets, `TZName`, and optional `RRule`. |
| `RRule` | Structured recurrence rule for a timezone observance, distinct from the `Event.RRule` string. |
| `ProdId` | Parsed `PRODID` (`Registered`, `Organisation`, `Product`, `Language`). |

### Event end times

An explicit `DTEND` must be later than `DTSTART`, and a `DURATION` must be positive. To specify an end, supply one of these properties, not both. If both are absent, `End` equals `Start` for timed events and defaults to the next midnight UTC (exclusive) for all-day events.

### Notes on recurring events

`Event.RRule` preserves the unfolded property value, without the property name or parameters. The parser checks basic syntax but does not expand event recurrences. `Start` and `End` describe the occurrence specified by `DTSTART`. For a recurrence that must keep the same local wall-clock time across offset changes, retain the original local `DTSTART` and `TZID` from the input; `Event` does not expose them.

---

## Example

This example uses [cal.ics](testdata/cal.ics). Its calendar-level `SUMMARY` supplies the display name because `NAME` is absent.
<br>
<details>
  <summary>See the ICS stream</summary>
  
```ics
BEGIN:VCALENDAR
PRODID:-//Thorsphere//ICS Parser//EN
VERSION:2.0
CALSCALE:GREGORIAN
METHOD:PUBLISH
SUMMARY:Test file
BEGIN:VTIMEZONE
TZID:US-Eastern
BEGIN:DAYLIGHT
TZOFFSETFROM:-0500
TZOFFSETTO:-0400
DTSTART:20070311T020000
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=2SU
TZNAME:EDT
END:DAYLIGHT
BEGIN:STANDARD
TZOFFSETFROM:-0400
TZOFFSETTO:-0500
DTSTART:20071104T020000
RRULE:FREQ=YEARLY;BYMONTH=11;BYDAY=1SU
TZNAME:EST
END:STANDARD
END:VTIMEZONE


BEGIN:VEVENT
SEQUENCE:1
CLASS:PUBLIC
UID:f89911a7-b3e1-475b-9b35-972f1562d6c8
DTSTART;TZID=US-Eastern:20200102T100000
SUMMARY:Test event 1
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
END:VEVENT
BEGIN:VEVENT
SEQUENCE:1
CLASS:PUBLIC
UID:7a3a1dd7-156f-4781-9643-b2dd122320e6
DTSTART;TZID=US-Eastern:20200103T100000
SUMMARY:Test event 2
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
END:VEVENT
BEGIN:VEVENT
SEQUENCE:1
CLASS:PUBLIC
UID:a2b89d4e-90dc-40eb-81ee-3b89f5c8f305
DTSTART;TZID=US-Eastern:20200715T100000
SUMMARY:Test event 3
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
END:VEVENT
BEGIN:VEVENT

SEQUENCE:1
CLASS:PUBLIC
UID:fabdad6b-078d-4ea6-a4a8-62717d96d504
DURATION:PT15M
DTSTART;TZID=US-Eastern:20200715T100000
SUMMARY:Test event 4
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
END:VEVENT
BEGIN:VEVENT
SEQUENCE:1
CLASS:PUBLIC
UID:33df1a43-4342-4fcb-ae9a-ce02947c107f
DURATION:PT15M
DTSTART;TZID=US-Eastern:20250101T120000
SUMMARY:Test event with alarm
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
BEGIN:VALARM
ACTION:DISPLAY
TRIGGER:-PT15M
DESCRIPTION:Reminder
END:VALARM
END:VEVENT
BEGIN:VTODO
UID:a2b85f70-511e-4b9d-a490-5204973df3ab
SUMMARY:A todo
END:VTODO
BEGIN:VEVENT
SEQUENCE:1
CLASS:PUBLIC
UID:7fbb0f90-0933-49aa-b76f-273e4445ce3e
DTSTART;TZID=US-Eastern:20250106T090000
DURATION:PT30M
RRULE:FREQ=WEEKLY;BYDAY=MO,WE;COUNT=10
SUMMARY:Test recurring event
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
END:VEVENT
BEGIN:VEVENT
SEQUENCE:1
CLASS:PUBLIC
UID:a6ebd88c-4610-479a-a78e-2387b3e95ed7
DTSTART;TZID=US-Eastern:20250303T090000
DURATION:PT45M
RRULE:FREQ=WEEKLY;BYDAY=MO;UNTIL=20250401T000000Z
SUMMARY:Test recurring event with until
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
END:VEVENT
BEGIN:VEVENT
SEQUENCE:1
CLASS:PUBLIC
UID:4a9e5256-ee32-426d-b53e-c2594d096601
DTSTART;VALUE=DATE:20250301
SUMMARY:Test all-day event
LOCATION:Washington\, DC
TRANSP:TRANSPARENT
CATEGORIES:IMPORTANT, THORSPHERE
END:VEVENT

END:VCALENDAR
```
</details>
<br>

`Parse` returns a `*Calendar`. Calling `cal.String()` produces the debug output in [cal.golden](testdata/cal.golden).

<details>
<summary>See the `Calendar` in string form</summary>

```text
  ┌────────────┬─────────────┐
  │  Calendar  │  VCALENDAR  │
  ├────────────┼─────────────┤
  │  Version   │  2.0        │
  │  Calscale  │  GREGORIAN  │
  │  Method    │  PUBLISH    │
  │  Name      │  Test file  │
  └────────────┴─────────────┘
  ┌────────────────┬──────────────┐
  │  ProdID        │  Value       │
  ├────────────────┼──────────────┤
  │  Registered    │  false       │
  │  Organisation  │  Thorsphere  │
  │  Product       │  ICS Parser  │
  │  Language      │  EN          │
  └────────────────┴──────────────┘
  ┌─────────────────┬────────────────────────┐
  │  Timezone ID    │  US-Eastern            │
  ├─────────────────┼────────────────────────┤
  │  Rule Type      │  DAYLIGHT              │
  │  DTStart        │  2007-03-11T02:00:00Z  │
  │  TZOffsetFrom   │  -18000                │
  │  TZOffsetTo     │  -14400                │
  │  TZName         │  EDT                   │
  │  RRule Freq     │  YEARLY                │
  │  RRule ByMonth  │  3                     │
  │  RRule ByDay    │  2SU                   │
  ├─────────────────┼────────────────────────┤
  │  Rule Type      │  STANDARD              │
  │  DTStart        │  2007-11-04T02:00:00Z  │
  │  TZOffsetFrom   │  -14400                │
  │  TZOffsetTo     │  -18000                │
  │  TZName         │  EST                   │
  │  RRule Freq     │  YEARLY                │
  │  RRule ByMonth  │  11                    │
  │  RRule ByDay    │  1SU                   │
  └─────────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  f89911a7-b3e1-475b-9  │
  │            │  b35-972f1562d6c8      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test event 1          │
  │  Location  │  Washington, DC        │
  │  Start     │  2020-01-02T15:00:00Z  │
  │  End       │  2020-01-02T15:00:00Z  │
  └────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  7a3a1dd7-156f-4781-9  │
  │            │  643-b2dd122320e6      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test event 2          │
  │  Location  │  Washington, DC        │
  │  Start     │  2020-01-03T15:00:00Z  │
  │  End       │  2020-01-03T15:00:00Z  │
  └────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  a2b89d4e-90dc-40eb-8  │
  │            │  1ee-3b89f5c8f305      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test event 3          │
  │  Location  │  Washington, DC        │
  │  Start     │  2020-07-15T14:00:00Z  │
  │  End       │  2020-07-15T14:00:00Z  │
  └────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  fabdad6b-078d-4ea6-a  │
  │            │  4a8-62717d96d504      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test event 4          │
  │  Location  │  Washington, DC        │
  │  Start     │  2020-07-15T14:00:00Z  │
  │  End       │  2020-07-15T14:15:00Z  │
  └────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  33df1a43-4342-4fcb-a  │
  │            │  e9a-ce02947c107f      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test event with       │
  │            │  alarm                 │
  │  Location  │  Washington, DC        │
  │  Start     │  2025-01-01T17:00:00Z  │
  │  End       │  2025-01-01T17:15:00Z  │
  └────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  7fbb0f90-0933-49aa-b  │
  │            │  76f-273e4445ce3e      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test recurring event  │
  │  Location  │  Washington, DC        │
  │  Start     │  2025-01-06T14:00:00Z  │
  │  End       │  2025-01-06T14:30:00Z  │
  │  RRule     │  FREQ=WEEKLY;BYDAY=MO  │
  │            │  ,WE;COUNT=10          │
  └────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  a6ebd88c-4610-479a-a  │
  │            │  78e-2387b3e95ed7      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test recurring event  │
  │            │  with until            │
  │  Location  │  Washington, DC        │
  │  Start     │  2025-03-03T14:00:00Z  │
  │  End       │  2025-03-03T14:45:00Z  │
  │  RRule     │  FREQ=WEEKLY;BYDAY=MO  │
  │            │  ;UNTIL=20250401T0000  │
  │            │  00Z                   │
  └────────────┴────────────────────────┘
  ┌────────────┬────────────────────────┐
  │  UID       │  4a9e5256-ee32-426d-b  │
  │            │  53e-c2594d096601      │
  ├────────────┼────────────────────────┤
  │  Summary   │  Test all-day event    │
  │  Location  │  Washington, DC        │
  │  Start     │  2025-03-01T00:00:00Z  │
  │  End       │  2025-03-02T00:00:00Z  │
  │  AllDay    │  true                  │
  └────────────┴────────────────────────┘
```
</details>
<br>

The event `Start` and `End` rows show UTC instants converted using the embedded `US-Eastern` rules. In contrast, a timezone rule's `DTStart` row represents a local transition time stored in `time.UTC`; its printed `Z` does not mean the transition occurred at that UTC instant.

---

## Known Limitations

This package is deliberately minimal. The following limitations are by design or not yet implemented:

### Recurrence

- **Event recurrence validation is limited.** For example, the parser does not validate `BY*` values or check `UNTIL` against `DTSTART`.
- **`RDATE`, `EXDATE`, and `RECURRENCE-ID` are ignored.** Additional dates and exclusions are not applied. An override supplied as a separate `VEVENT` can still appear as a standalone event; it is not linked to the series.
- **Timezone `RRULE`s support only a subset** of RFC 5545: `FREQ=YEARLY`, a single ordinal `BYDAY`, and an optional single `BYMONTH` (e.g. `FREQ=YEARLY;BYMONTH=3;BYDAY=2SU`). If `BYMONTH` is omitted, the parser uses the `DTSTART` month. Other parts, including `UNTIL`, `BYMONTHDAY`, and `INTERVAL`, cause a parse error instead of being ignored. This restriction does not apply to event rules.

### Components & properties

- **Only `VEVENT` and `VTIMEZONE` are extracted.** Well-formed unsupported components (`VTODO`, `VJOURNAL`, `VFREEBUSY`, ...) are consumed and discarded. Mismatched `BEGIN` and `END` markers are rejected even inside skipped components.
- **Nested sub-components such as `VALARM` are discarded** — alarms are not modeled.
- **Only a subset of event properties is captured**: `UID`, `SUMMARY`, `LOCATION`, `DTSTART`, `DTEND`, `DURATION`, and `RRULE`. Everything else (`DESCRIPTION`, `CATEGORIES`, `ATTENDEE`, `ORGANIZER`, `CLASS`, `TRANSP`, ...) is ignored.
- **Property parameters do not hide supported values.** For example, `SUMMARY;LANGUAGE=en:Rates` yields `Summary: "Rates"`; `LANGUAGE` and `ALTREP` are not exposed. Parameterized `RRULE` properties undergo the same validation as bare `RRULE` properties.
- **Calendar display names use `NAME`.** Parameters such as `LANGUAGE` are accepted but not exposed. A legacy calendar-level `SUMMARY` supplies a fallback only if `NAME` is absent.
- **Nested `VCALENDAR` components are rejected.**
- **`PRODID` uses a structured subset.** This parser expects the `+//Organisation//Product//Language` or `-//Organisation//Product//Language` form, although RFC 5545 permits other text values.

### Timezone handling

- **No host timezone database fallback.** For a local date-time such as `DTSTART;TZID=US-Eastern:20250106T090000`, the same calendar must declare the `TZID` in a `VTIMEZONE`; otherwise parsing fails with a `NotFound` error. Use `DTSTART:20250106T140000Z` for a UTC date-time or `DTSTART;VALUE=DATE:20250106` for an all-day date, both without a `TZID`.
- **Embedded timezone definitions must be unambiguous.** Each `VTIMEZONE` requires one nonempty `TZID` (unique within the calendar, with case-sensitive matching) and at least one `STANDARD` or `DAYLIGHT` observance. Each observance requires exactly one local `DTSTART` (without `TZID` or `Z`), one `TZOFFSETFROM`, and one `TZOFFSETTO`. Offsets accept `±HHMM` and `±HHMMSS`; zero must be written as `+0000` or `+000000`. Inputs that previously relied on missing fields or duplicate definitions must supply complete observances and unique IDs.
- **Floating times are rejected.** A `DATE-TIME` without a `Zulu` suffix or `TZID` parameter is an error, since it cannot be converted to UTC.
- **Conversion uses at most one `DAYLIGHT` and one `STANDARD` rule per timezone.** All observances are retained, but only the last of each type is used for conversion. The selected pair must have reciprocal offsets: each rule's `TZOFFSETTO` must match the other rule's `TZOFFSETFROM`.
- **Historical transitions are approximated.** A lone observance supplies its `TZOFFSETTO` year-round. For a pair, both transitions must be computable in the local year being converted, even if it precedes the observance's `DTSTART`; a fifth-weekday rule, for example, can have no occurrence in that year. An observance without an `RRULE` in such a pair repeats the `DTSTART` month and day rather than taking effect only once.
- **Daylight-saving boundaries follow RFC 5545 §3.3.5 for a supported rule pair.** Skipped local times use the offset before the clock advances, and repeated local times resolve to their first occurrence. For example, `02:30` in the US Eastern spring-forward gap resolves to `07:30Z` rather than `06:30Z` as in earlier versions. Use a `Z` suffix to specify an exact UTC instant, including the second occurrence of a repeated local time.
- **Day and week durations use fixed elapsed time.** For timed events, `P1D` and `P1W` add 24 hours and seven 24-hour days to the UTC start, respectively. Across an offset change, use an explicit `DTEND` if the event must end at a particular local wall time.
- **All-day events are normalized to midnight UTC.** Per RFC 5545, `DATE` values are floating; this package treats them as UTC, which may shift the calendar day for non-UTC viewers.

### Input & scale

- **Two-pass event parsing.** Event bodies in the first calendar are buffered until its timezone definitions are available. There is no incremental event API.
- **10 MiB (10,485,760 bytes) per unfolded content line.** The limit excludes the leading UTF-8 BOM, line endings, and the single space or tab removed from each continuation. Oversized lines cause an error rather than being truncated. This is not a total input size limit.

## Reading unfolded lines

For line-by-line processing, call `NewICSScanner(r, name)`, loop while `Scan()` returns `true`, and read each line with `Text()`. Check `Err()` after the loop. The scanner accepts CRLF and LF line endings, strips a leading UTF-8 BOM, and unfolds continuations without validating calendar components or decoding escapes. For example, `Text()` returns `LOCATION:Washington\, DC` instead of `LOCATION:Washington, DC`.

`Parse` decodes supported RFC 5545 `TEXT` property values once, after unfolding, without applying `TEXT` decoding to parameters or other value types.

---

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/tsicsparser) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Ftsicsparser) — Dependency analysis
- [Contributing](CONTRIBUTING.md) — Where to report bugs, suggest features, and ask questions
- [Security policy](SECURITY.md) — How to report a vulnerability privately

---

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*
