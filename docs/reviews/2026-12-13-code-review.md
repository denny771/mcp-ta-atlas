# Code review of `main`, 2026-12-13

Reviewed: the whole server at `ef4cb4d` (`cmd/`, `internal/` non-test code, the calendar data, the India generator script,
the test workflow) against `docs/spec/server-spec.md`. This is a correctness review by reading the code, not a security
review. Findings were not reproduced with tests
unless stated.

**Result:** 10 findings: 3 important, 7 minor. No crash and no wrong indicator formula found.

**Status:** 1 to 8 and 10 are fixed (for 10, part by adding fields and part by changing the spec). 9 is open: it needs
NSE's circulars.

## Important

### 1. `as_of` loses the requested day outside calendar coverage
`internal/bars/bars.go:193`. A past date's bar is treated as still forming when the calendar does not cover it (India before
2015 or from 2027, US before 2000 or from 2028), because `as_of` also drops the provider's session times. `as_of=2012-03-15`
for `RELIANCE.NS` ends at 14 March. Weeks and months are cut the same way. Before coverage starts there is not even a
`calendar_unknown` warning.
**Fix:** when the `as_of` date is before the real today, count that day's bar as complete.

### 2. A bad unfinished bar blocks the whole series
`internal/bars/bars.go:74`. The quality gate runs before unfinished bars are removed. One broken live row fails every
analysis, although the answer would not have used it.
**Fix:** do not block on a row that is still forming and will be left out.

### 3. A broken last bar can pass as an old one
`internal/bars/bars.go:63`. "Latest" means the last raw row. After the close, Yahoo's quote stamped at the close is skipped,
so a broken final bar before it is only dropped with a warning and the analysis ends one bar early. A trailing holiday
placeholder in daily data does the same.
**Fix:** decide "latest" after the skipped rows are removed.

## Minor

4. `internal/service/symbol.go:46`: a crypto ticker such as `BTC-USD` is accepted as a US stock. Weekday intraday bars
   from 16:00 are dropped and 4h buckets are wrong. **Fix:** refuse instrument types other than equity, ETF and index.
5. `internal/service/service.go:160`: provider warnings are counted over all rows, so later rows leak into an `as_of`
   answer. **Fix:** count or filter them after the cut.
6. `internal/service/service.go:87`: data fetched just before the open is cached for 15 minutes, so `include_forming`
   can miss today's bar. **Fix:** let the entry expire at the next open.
7. `internal/tools/analysis.go:357`: the volume ratio compares short bars (the last US hourly bar is 30 minutes; the second
   4h bar is short) with full ones. **Fix:** compare like bars, or give no value with the reason.
8. `internal/indicators/indicators.go:362`: OBV restarts after a bar with unknown volume, and nothing says so.
   **Fix:** add a warning with the restart date.
9. `internal/calendar/india_overrides.txt:10`: **unconfirmed.** `get_market_status` answers `holiday_or_weekend` for
   2023-11-12 and 2026-11-08, likely Diwali Muhurat sessions: the list has one for every year from 2017 to 2025 except
   2023. The weekend dates 2015-02-28, 2020-02-01 and 2024-03-02 may also have traded. Yahoo has no rows for any of them,
   so price data is unaffected. **Fix:** check NSE circulars and add the days that traded.
10. `internal/tools/data.go:179`: the code lacks things the spec promises: `truncated`, `first` and `last` on series
    output; `fetched_at` outside `get_ohlcv`; `session_date` on `get_ohlcv` bars; `currency` in symbol matches;
    `suggestions`, `supported`, `provider` and `covered_until` on errors; `as_of_adjustment` as a field rather than a
    warning. **Fix:** add them or change the spec.

## Already tracked

The 15-minute completeness delay for US intraday data ([#23](https://github.com/denny771/mcp-ta-atlas/issues/23)), India
2027 holidays ([#21](https://github.com/denny771/mcp-ta-atlas/issues/21)), live-market checks
([#22](https://github.com/denny771/mcp-ta-atlas/issues/22)) and missing tests
([#25](https://github.com/denny771/mcp-ta-atlas/issues/25)).
