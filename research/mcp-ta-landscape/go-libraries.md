# Go libraries for the server: data, calendars, indicators

> Date: 2026-12-12. Read from GitHub only; **nothing was installed, built or run**, and no live Yahoo request was made.
> Stars and dates are as of that day. This is a survey of GitHub repository search results, not a complete census.

## Summary

| Need | Option | Verdict |
|---|---|---|
| Indicators | TA-Lib's official Go module | Use it, after testing |
| Yahoo data | plain Go client first; wnjoon/go-yfinance as the fallback candidate | go-yfinance imitates a browser (see below) |
| Exchange calendars | none good enough for India | Write our own small package |

## Indicators: `ta-lib.github.io/go`

Source: [TA-Lib/ta-lib](https://github.com/TA-Lib/ta-lib), folder `ta_codegen/output/go` (BSD-3-Clause).

- Its README says it is pure Go with no C library to install; `go.mod` lists no dependencies, and `rsi.go` and `ema.go` do not
  import C. That keeps a single-file, cross-compiled binary possible.
- Batch and streaming. Streaming takes one closed bar at a time.
- Warm-up can be set per function (`SetUnstablePeriod`, referred to in `rsi.go`).
- Tagged `v0.8.4`, released 2026-12-04, so it is very new. **Test it against golden values from the Python wrapper first.**

## Yahoo data: `wnjoon/go-yfinance`

[Repository](https://github.com/wnjoon/go-yfinance): Apache-2.0, 32 stars, created 2025-12-18, v1.8.0 (2026-11-04), a port of
Python `yfinance`. Read at commit `c979868`.

Has:
- History with intervals from 1m to 3mo, optional split and dividend adjustment, and a port of `yfinance`'s data repair
  (`pkg/ticker/history.go`, `pkg/repair/`).
- Exchange time zone and regular trading sessions in the history metadata (`pkg/models/history.go`, `ChartMeta`;
  `GetHistoryMetadata` in `pkg/ticker/ticker.go`).
- A distinct rate-limit error (`pkg/client/errors.go`).

Catches:
- **It imitates a Chrome TLS fingerprint** to talk to Yahoo (`pkg/client/client.go`, via CycleTLS). That is a way around
  Yahoo's bot detection, which the [Tier B notes](repos/tier-b-part2.md) marked as something not to copy. Its README says users
  must comply with Yahoo's terms and that Yahoo may block them. **Decided 2026-12-12: try a plain, honest Go client first**; consider imitation only if Yahoo refuses it, and only with the
  maintainer's approval (`.agents/DECISIONS.md` D9).
- This is not specific to Go. Python `yfinance`, which the report recommended as the primary source, prefers `curl_cffi` with
  `impersonate="chrome"` and falls back to a plain client with a warning
  ([`yfinance/_http.py`](https://github.com/ranaroussi/yfinance/blob/main/yfinance/_http.py), commit `8bbe069`).
- One author wrote 244 of the listed contributions; the next has 2.
- `History` takes no `context.Context` (`pkg/ticker/history.go:52`). Calls can be time-limited (`WithTimeout`,
  `pkg/client/client.go:42`) but not cancelled.
- Bar times are returned in UTC (`history.go:411`). Convert with the exchange time zone before deciding which day or week a
  bar belongs to.

Other options, not read: [markcheno/go-quote](https://github.com/markcheno/go-quote) (a quote downloader, pushed 2026-08-20),
[piquette/finance-go](https://github.com/piquette/finance-go) (791 stars, but last pushed 2023-08-07).

## Exchange calendars

[scmhub/calendar](https://github.com/scmhub/calendar) (MIT, 12 stars, last commit 2025-03-05) is the closest, and is **not enough**:

- The Bombay entry has **no holidays** (`exchanges.go`, `XBOM`, marked `//TODO: add holidays`) and opens at 09:00; the regular
  session opens at 09:15.
- There is no NSE entry (`registry.go` registers only `xbom` for India).
- The US entry has holidays and early closes, but no 2025 one-off closure: NYSE shut on 2025-01-09, which
  `exchange_calendars` lists (`exchange_calendars/us_holidays.py:376`).

Suggested instead: a small calendar package of our own, with data embedded in the binary.

- Generate it from [gerrymanoim/exchange_calendars](https://github.com/gerrymanoim/exchange_calendars) (Python, Apache-2.0), which
  has `XNYS` and `XBOM` (09:15 to 15:30).
- Carry over its special weekend sessions as well as its holidays. `XBOM` marks Saturday sessions such as 2024-01-20 and
  2025-02-01 (`exchange_calendar_xbom.py`, `special_weekmasks`); without them a real bar looks like a non-trading day.
- It has no `XNSE`. Using BSE dates for NSE is an **assumption** to check against NSE's published holiday list.
- Its `XBOM` holiday list **ends at 2026-12-25**, so 2027 India holidays must be added from the exchange's published list.
- Outside the covered dates the server should say the calendar is unknown, not guess.

## Not checked

- Whether Yahoo accepts requests from the Go library today, from India or elsewhere.
- Whether a plain Go `net/http` client, with no imitation, can read Yahoo's chart endpoint.
- General Go holiday libraries (the searches used exchange, market and trading wording).
- Fallback providers in Go (Alpaca, Twelve Data, NSE). Stooq is not one: `_raw/providers.md` found it behind a bot check.
- `Knowckx/tradeday` (China and US trading days), and calendars for other markets.
