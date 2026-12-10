# 0008. Store recurrence rules, never occurrences

- **Status:** Accepted
- **Date:** 2026-12-08

## Context
Incomes and recurring expenses repeat weekly, monthly or yearly, every N units, possibly
forever (a freelancer is paid weekly).

## Decision
Only the rule is stored (`Recurrence`: frequency, interval, start anchor, optional inclusive
end). Occurrences are computed for the range being read, from the anchor (day clamped to the
month, so a day-31 rule doesn't drift). One occurrence can be changed or skipped with an
`OccurrenceOverride`. Editing "from date D" splits the series: the current row ends the day
before and a new row with the same `SeriesID` starts at D, taking the later overrides.

## Alternatives considered
- Materializing occurrences — needs a horizon and a job to extend open-ended series; edits
  touch many rows.

## Consequences
Listings of occurrences are computed in memory (paged after sorting, 0014). Anything per
series (tags, 0016) keys on `SeriesID`.
