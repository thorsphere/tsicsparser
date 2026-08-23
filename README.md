# tsicsparser

[![PkgGoDev](https://pkg.go.dev/badge/mod/github.com/thorsphere/tsicsparser)](https://pkg.go.dev/mod/github.com/thorsphere/tsicsparser)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/tsicsparser)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/tsicsparser)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/tsicsparser)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/tsicsparser/badge)](https://www.codefactor.io/repository/github/thorsphere/tsicsparser)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/tsicsparser)

---

**tsicsparser** is a minimalist Go parser for economic calendars. Extracts events timezone-safely from ICS streams into clean UTC Go types.

---

## Features

- **Single-function API**: `Parse(r io.Reader, name string)` turns any ICS stream into a fully-populated `Calendar`.
- **Timezone-safe UTC conversion**: parses `VTIMEZONE` components (including `DAYLIGHT`/`STANDARD` transition rules and their `RRULE`s) and resolves `TZID` parameters on `DTSTART`/`DTEND` to convert every event into UTC `time.Time` values.
- **Ordering-independent**: a two-pass parser buffers `VEVENT` blocks, so events may reference a `TZID` whose `VTIMEZONE` appears later in the stream.
- **RFC 5545 compliant details**:
  - Line folding/unfolding per §3.1, with UTF-8 BOM stripping.
  - `DURATION` values per §3.3.6 (e.g. `PT1H30M`, `P1DT2H`, `P7W`, signed durations), with overflow protection.
  - All-day events (`VALUE=DATE`), normalized to midnight UTC with an exclusive `End`.
  - `DTSTART`/`DTEND` value-type matching and required-`DTSTART` validation per §3.6.1.
  - `RRULE` syntactic validation per §3.3.10 (`FREQ` required; `UNTIL` and `COUNT` are mutually exclusive).
  - Nested sub-components such as `VALARM` are consumed and discarded safely.
- **Structured output**: `Calendar`, `Event`, `Timezone`, `TimezoneRule`, `ProdId`, and `RRule` types, all with `String()` renderers for easy debugging and logging.
- **Robust error handling**: descriptive, typed errors via [`tserr`](https://pkg.go.dev/github.com/thorsphere/tserr), so failures are easy to classify and report.
- **Zero external runtime dependencies beyond the thorsphere toolchain**: no heavyweight calendar framework, no database, just parsing.

---

## Getting Started

### Prerequisites

- Go **1.26.1** or newer.

### Installation

```bash
go get github.com/thorsphere/tsicsparser
```

---

## Usage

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

    fmt.Println("Calendar:", cal.Name)
    fmt.Print(cal.String())
}
```

### Key types

| Type | Description |
| --- | --- |
| `Calendar` | Top-level result: `ProdId`, `Version`, `Calscale`, `Method`, `Name`, `Timezones`, `Events`. |
| `Event` | `Uid`, `Summary`, `Location`, `Start`/`End` (UTC), `RRule` (raw), `AllDay`. |
| `Timezones` / `Timezone` | Declared `VTIMEZONE` blocks; `Timezones.Lookup(tzid)` resolves a TZID. |
| `TimezoneRule` | A `STANDARD` or `DAYLIGHT` transition rule with offsets, `TZName`, and optional `RRule`. |
| `ProdId` | Parsed `PRODID` (`Registered`, `Organisation`, `Product`, `Language`). |

### Notes on recurring events

`Event.RRule` holds the raw RFC 5545 §3.3.10 recurrence rule **verbatim** — it is *not* expanded. `Start` and `End` describe only the first occurrence (`DTSTART`); recurrence expansion is the caller's responsibility.


---

## Example

Given this ICS stream from [cal.ics](cal.ics)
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
DURATION:PT0M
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
DURATION:PT0M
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

`tsicsparser.Parse` returns a `Calendar` in string form as in [cal.golden](testdata/cal.golden)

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
  │  Summary   │  Test recurring        │
  │            │  event                 │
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
  │  Summary   │  Test recurring        │
  │            │  event with until      │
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

The local time in `US-Eastern` is correctly converted to `UTC` using the calendar's own `VTIMEZONE` rules. There is no reliance on the host system's timezone database.

---

## Known Limitations

This package is deliberately minimal. The following limitations are by design or not yet implemented:

### Recurrence

- **`RRULE` is never expanded.** `Event.RRule` stores the raw rule verbatim; `Start`/`End` describe only the first occurrence. Recurrence expansion is the caller's responsibility.
- **`RDATE`, `EXDATE`, and `RECURRENCE-ID` are ignored.** Exception dates and additional occurrence dates defined via these properties are not reflected in the output.
- **Timezone `RRULE`s support only a subset** of RFC 5545: `FREQ`, `BYMONTH`, and `BYDAY` (e.g. `FREQ=YEARLY;BYMONTH=3;BYDAY=2SU`). Other parts are accepted syntactically but not interpreted.

### Components & properties

- **Only `VEVENT` and `VTIMEZONE` are extracted.** Other top-level components (`VTODO`, `VJOURNAL`, `VFREEBUSY`, ...) are consumed and silently discarded.
- **Nested sub-components such as `VALARM` are discarded** — alarms are not modeled.
- **Only a subset of event properties is captured**: `UID`, `SUMMARY`, `LOCATION`, `DTSTART`, `DTEND`, `DURATION`, and `RRULE`. Everything else (`DESCRIPTION`, `CATEGORIES`, `ATTENDEE`, `ORGANIZER`, `CLASS`, `TRANSP`, ...) is ignored.
- **A single `VCALENDAR` per stream.** Nested or repeated `BEGIN:VCALENDAR` blocks are rejected as invalid.

### Timezone handling

- **No host timezone database fallback.** A `TZID` referenced by `DTSTART`/`DTEND` must be declared by a `VTIMEZONE` in the same calendar; otherwise parsing fails with a `NotFound` error.
- **Floating times are rejected.** A `DATE-TIME` without a `Zulu` suffix or `TZID` parameter is an error, since it cannot be converted to UTC.
- **At most one `DAYLIGHT` and one `STANDARD` rule are used per timezone.** If a `VTIMEZONE` declares multiple rule pairs (e.g. for historical offset changes), only the last of each type is consulted.
- **Historical transitions are approximated.** Transition times are computed from the rule's `RRULE` for the event's year; dates before the rule's first effective `DTSTART` may resolve to an incorrect offset.
- **All-day events are normalized to midnight UTC.** Per RFC 5545, `DATE` values are floating; this package treats them as UTC, which may shift the calendar day for non-UTC viewers.

### Input & scale

- **Whole-stream parsing.** The calendar is fully buffered (two-pass) before events are resolved; there is no streaming/incremental API.
- **10 MB maximum line size** (after unfolding). Longer lines cause a scan error.
- **Text unescaping is applied to every content line**, not only to text-typed properties, which may alter values containing RFC 5545 escape sequences in non-text fields.

---

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/tsicsparser) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Ftsicsparser) — Dependency analysis

---

## ⚖️ License & Commercial Usage

Copyright (c) 2026 thorsphere. All rights reserved.

This project is licensed under the **Functional Source License v1.1 (FSL-1.1-ALv2)**. 

* The use, modification, and redistribution of this Go package is completely free for private, educational, non-commercial, and internal purposes. 
* If you are a company or institution looking to use this package in a commercial product, service, or business environment, you must secure a commercial license.
* Each version of this software automatically converts to the fully open-source Apache License, Version 2.0 on the second anniversary of its release.

For full details, please see the [LICENSE](LICENSE.md) file.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss support options, please reach out directly:

* 📩 **Contact:** business at thorsphere dot com
* 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*
