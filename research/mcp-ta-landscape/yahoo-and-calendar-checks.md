# Checks before building: Yahoo's chart endpoint and India's calendar

> Date: 2026-12-12 (a Saturday, markets closed). One machine, a few dozen requests with Python, no browser imitation.
> **Go itself was not tested** (it is not installed). Price data is not committed (Yahoo is personal-use). Covers
> [issue #6](https://github.com/denny771/mcp-ta-atlas/issues/6) and parts of section 10 of the
> [spec](../../docs/spec/server-spec.md).

## 1. Does Yahoo answer a plain client?

Endpoint: `/v8/finance/chart/{symbol}` on `query1` and `query2`.

| User-Agent | Result |
|---|---|
| `mcp-ta-atlas-check/0.1` (our own name) | HTTP 200 for AAPL, `RELIANCE.NS`, `RELIANCE.BO`, `M&M.NS`, `^NSEI` |
| `Go-http-client/1.1` (Go's default) | HTTP 429 "Edge: Too Many Requests" on both hosts |

So no browser imitation was needed, but **a client must send its own User-Agent**. The requests came from Python, so Go's
TLS connection could still be treated differently. An unknown symbol returns HTTP 404.

**History limits** (`RELIANCE.NS`): `1m` 8 days (1 month refused, HTTP 422); `5m` and `15m` 60 days (`5m` for 6 months refused);
`1h` 730 days (returned bars from 2023-12-28; 5 years refused); `1d` with `period1=0` gives 7,773 daily bars.

**Traps**
- `range=max&interval=1d` returned **monthly** bars (`meta.dataGranularity` = `1mo`, 373 of them) with no error.
- Weekly bars can be anchored on the requested start: `period1` on Saturday 2022-01-01 gave weeks starting Saturday, which
  disagreed with daily data in nearly every week. Monday 2022-01-03 gave Monday weeks. Not always: `period1` on Saturday
  2026-09-05 gave Monday weeks, the first starting before `period1`.
- A `1h` request for 30 January to 3 February 2026 also returned a bar from 11 December.
- A holiday can appear as a flat daily row with zero volume (2026-01-15, an NSE holiday).

## 2. Weekly and monthly: resampled against Yahoo's own (issue #6)

Daily bars from 2022-01-01 resampled locally (ISO weeks, calendar months), against `1wk` and `1mo` requested from a Monday.
Only finished weeks and months. A price "differs" above 0.01%, volume above 1%.

| Symbol | Weeks compared | Weeks with an open/high/low/close difference | Months compared | Months with a price difference |
|---|---|---|---|---|
| AAPL, NVDA, SPY | 257 each | **0** | 59 each | **0** |
| `RELIANCE.NS` | 257 | 14 | 59 | open 7, low 1 |
| `TCS.NS` | 257 | 14 | 59 | open 7 |
| `NIFTYBEES.NS` | 257 | 17 | 59 | open 7, close 1 |

The US range includes NVDA's 10-for-1 split. The largest India weekly close difference was 3.6%; volume differed by up to 35%.

Why India differs:
- **Holiday Mondays.** 12 of 14 (RELIANCE), 12 of 14 (TCS) and 13 of 17 (NIFTYBEES) differing weeks had no Monday daily row.
  In all of them for RELIANCE and TCS, and 12 of 13 for NIFTYBEES, Yahoo's weekly open equals the previous week's close: it
  appears to build the holiday into the week as a placeholder. Here **local resampling is the correct one**.
- **Sessions the daily series lacks.** Where Yahoo's weekly volume exceeds the sum of the daily volumes, the week has trading
  that is not in the daily series: 2024-W20 and 2026-W45 (all three symbols), 2023-W45 (NIFTYBEES), and the week of
  2026-01-26 (all three). The last closes at 1347.0 for RELIANCE while Friday's daily close is 1395.4: it includes the
  [Budget session on Sunday 2026-02-01](https://www.business-standard.com/budget/news/budget-2026-bse-nse-trading-session-sunday-february-1-time-126011601035_1.html),
  which has no daily or hourly bar. 2024-W20 matches the
  [Saturday session of 2024-05-18](https://www.business-standard.com/markets/news/nse-to-run-special-trading-session-on-may-18-with-disaster-recovery-switch-124050701155_1.html);
  2026-W45 and 2023-W45 are likely Sunday Diwali Muhurat sessions (not sourced).
- **Unexplained:** one NIFTYBEES week (2024-W3) differs with equal volume.

**Conclusion:** keep resampling locally. It matched exactly for the US and is the better of the two for India holiday weeks.
It cannot include a session the daily series lacks, so the server should warn when the calendar has a session with no bar.

**4-hour bars:** Yahoo has a native `4h`, anchored at the session open. Against bars built from `1h` over three months,
`RELIANCE.NS` matched in all 118, AAPL differed in 1 of 125.

**Adjustment:** the `quote` prices and volume are already split adjusted (NVDA before 2024-06-10 shows post-split values);
`adjclose` also adjusts for dividends. Intraday responses have no `adjclose`.

## 3. India calendar: NSE against the BSE data

`exchange_calendars` XBOM (commit `eb6e13d`) against the days with a daily bar for `RELIANCE.NS`, `TCS.NS` or `NIFTYBEES.NS`,
2022-01-03 to 2026-12-11.

- 1,290 weekdays; 70 had no bar. **All 70 are XBOM holidays.** Using BSE holidays for NSE held up for this period.
- Four XBOM holidays do have a row. 2022-10-24, 2024-11-01 and 2025-10-21 have low real volume, likely Diwali Muhurat evenings
  (not sourced; NIFTYBEES on 2024-11-01 is a flat zero-volume row). 2026-01-15 is a zero-volume placeholder.
- **Special weekend sessions are a gap.** XBOM lists 2024-01-20 and 2025-02-01 but not
  [2024-05-18](https://www.business-standard.com/markets/news/nse-to-run-special-trading-session-on-may-18-with-disaster-recovery-switch-124050701155_1.html)
  or 2026-02-01. Of these four, Yahoo's daily series has only 2025-02-01. We need our own list of additions.
- **What Yahoo says about sessions:** `meta.currentTradingPeriod` has `pre`, `regular` and `post`, each with `start` and `end`
  (Unix seconds), `gmtoffset` and `timezone`. For NSE `pre` and `post` have zero length. Read on Saturday 2026-12-12 it still
  described Friday 09:15-15:30, so it gives the current or last session, not the next one. What it shows on a weekday holiday
  was not observed.
- **2027:** I found no official NSE holiday circular yet, and unofficial lists disagree on dates. India dates after
  2026-12-25 stay `unknown` until it is published.
