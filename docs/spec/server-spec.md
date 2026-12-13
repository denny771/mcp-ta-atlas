# Server specification

> Written 2026-12-12 for [issue #7](https://github.com/denny771/mcp-ta-atlas/issues/7). The first version was built from it the
> same day (`cmd/`, `internal/`). Go snippets are sketches; the code is the reference for types. Library behaviour was checked in
> [Go checks](../../research/mcp-ta-landscape/go-checks.md). Items marked **(to validate)** are assumptions. Background: [report](../../research/mcp-ta-landscape/REPORT.md),
> [Go library survey](../../research/mcp-ta-landscape/go-libraries.md),
> [Yahoo and calendar checks](../../research/mcp-ta-landscape/yahoo-and-calendar-checks.md). Decisions: `.agents/DECISIONS.md` D8 (Go), D9 (plain Yahoo client).

## 1. Goal and scope

A fast, local MCP server that gives multi-timeframe technical analysis of stocks and ETFs, computed locally from free data,
and that says plainly what it does not know.

First version:
- markets: US (NYSE, Nasdaq) and India (NSE, BSE);
- transport: stdio only;
- data: Yahoo, no API key;
- read-only: no orders, no accounts, no stored user data.

Not in the first version: screeners, pivots and support/resistance, ETF facts, chart images, alerts, backtests, HTTP transport.

## 2. Conventions every response follows

| Topic | Rule |
|---|---|
| Bar time | Start of the bar, RFC 3339 with the exchange's UTC offset. Daily and longer bars also carry `session_date` |
| Closed bars | Analysis uses complete bars only. `include_forming: true` adds the last bar and labels it |
| Adjustment | Daily and longer: split and dividend adjusted: open, high, low and close are all scaled by `adjclose/close`. Intraday: no dividend adjustment, since Yahoo sends no `adjclose`. Each series says which |
| Missing values | Absent or `null` with a reason. Never `0` |
| Smoothing | RSI, ATR, ADX: Wilder. EMA: seeded with the SMA (TA-Lib `EMAVariationSmaSeed`). Bollinger: population standard deviation **(to validate)** |
| Source | Every series names its provider and fetch time |
| Order | Oldest first |

**When is a bar complete?**
- A bar dated before today (exchange time) is complete. No calendar is needed for this.
- Today's bar is complete only if the calendar, or else the provider's session times, show the session ended plus the
  provider's delay. If neither is known, it is **not** complete.
- A weekly or monthly bar is complete once the exchange date is in a later week or month, or the calendar shows its last
  session ended.

## 3. Enums

**Intervals:** `1m`, `5m`, `15m`, `30m`, `1h`, `4h`, `1d`, `1wk`, `1mo`. `m` always means minutes; a month is `1mo`.

| Interval | Built from | History from Yahoo (checked 2026-12-12) |
|---|---|---|
| `1m` | `1m` | about 8 days |
| `5m`, `15m`, `30m` | native | about 60 days |
| `1h` | native | about 730 days |
| `4h` | `1h`, buckets from the session open | as `1h` |
| `1d` | native | decades |
| `1wk`, `1mo` | `1d`, resampled locally | as `1d` |

Weekly and monthly resampling matched Yahoo exactly for US symbols, with small differences for India
([checks](../../research/mcp-ta-landscape/yahoo-and-calendar-checks.md)).

4-hour buckets: NSE/BSE 09:15-13:15 and 13:15-15:30 (short); NYSE/Nasdaq 09:30-13:30 and 13:30-16:00 (short).

**Indicators** (computed with TA-Lib's Go module):

| Name | Parameters (default) | Outputs |
|---|---|---|
| `sma`, `ema`, `wma`, `hma`, `vwma`, `dema`, `tema` | `period` (20) | value |
| `rsi` | `period` (14) | value |
| `macd` | `fast` 12, `slow` 26, `signal` 9 | `macd`, `signal`, `histogram` |
| `bbands` | `period` 20, `stddev` 2 | `upper`, `middle`, `lower` |
| `atr` | `period` (14) | value, `pct_of_close` |
| `adx` | `period` (14) | `adx`, `plus_di`, `minus_di` |
| `stoch` | `k` 14, `smooth_k` 3, `d` 3 | `k`, `d` |
| `obv` | none | value |
| `vwap` | none; intraday only, restarts each session | value |
| `supertrend` | `period` 10, `multiplier` 3 | value, `direction` |

`vwap` takes no timestamps in TA-Lib, so the server calls it once per session. Outputs are always read by name.

## 4. Tools

All tools are annotated read-only. Unknown arguments are rejected (the Go SDK's inferred struct schemas set
`additionalProperties: false`). The SDK's `jsonschema` tag is only a description, so **enum lists are added to the schema in
code**, and optional fields are tagged `omitempty`.

Shared types:
- `symbol`: canonical Yahoo form (`AAPL`, `RELIANCE.NS`, `M&M.NS`, `^NSEI`). `NSE:`, `BSE:` and `NASDAQ:` prefixes are accepted
  and converted. Symbols are percent-encoded in requests.
- `market`: `US`, `IN_NSE`, `IN_BSE`. A bare name that could be on several markets returns `ambiguous_symbol` with choices.
- `detail`: `latest` (default), `summary`, `series`.

| Tool | Input (required in bold) | Returns |
|---|---|---|
| `resolve_symbol` | **`query`**, `market` | matches with symbol, name, exchange, type |
| `get_ohlcv` | **`symbol`**, **`interval`**, `limit` (100, max 500), `include_forming`, `as_of` | bars |
| `get_indicators` | **`symbols`** (max 10), **`intervals`** (max 5), **`indicators`** `[{name, params}]` (max 15), `detail`, `include_forming`, `as_of` | values per symbol and interval |
| `get_ma_analysis` | **`symbol`**, `intervals` (`["1d"]`), `mas` (`["ema20","ema50","sma200"]`), `pairs` (`[["ema20","ema50"],["ema50","sma200"]]`), `as_of` | value, distance in % and ATRs, slope over 5 bars, crosses with date and `bars_since` |
| `analyze_mtf` | **`symbol`**, `profile` or `intervals`, `as_of` | per-timeframe readings and alignment (section 6) |
| `get_market_status` | **`market`**, `date` | open / closed / unknown, last closed session, next session, calendar coverage |
| `get_levels` | **`symbol`**, `interval` (`1d`), `method` (`swings` or `classic`), `strength` (5, max 50), `lookback` (250, max 2000, at least `strength` + 1), `count` (5, max 20), `as_of` | support and resistance with the method named, or classic pivots |

Later: `scan`, `get_etf_info`.

`get_levels` reads complete bars only and has no `include_forming`. Every response names its method in `method` and
`method_description`.
- `swings` (default): a swing high is a bar whose high is above the highs of the `strength` bars before it and not below the highs of
  the `strength` bars after it (a flat top counts once, at its first bar); a swing low mirrors this. A swing counts only once those
  later bars are complete, so nothing looks ahead: the bars up to any date give exactly the swings confirmed by then. Swing highs at
  or above the last close are resistance, swing lows at or below it are support, nearest first (a level at the close comes first;
  at equal distance the more recent swing), each with the bar of the extreme, the bar that confirmed it and the distance from
  the close. A side with no level is left out with a note.
- `classic`: floor pivots from the last complete bar (PP, R1 to R3, S1 to S3), which apply to the bar after it.

A cross is a change of sign of (first minus second) between two consecutive complete bars. A state such as "above" is never
reported as a cross.

`resolve_symbol` by company name needs Yahoo's search endpoint **(to validate)**. Without it, the tool still converts and checks tickers.

### Response shape

```json
{"symbol": "RELIANCE.NS", "currency": "INR", "timezone": "Asia/Kolkata",
 "source": "yahoo", "fetched_at": "2026-12-11T16:02:11+05:30", "detail": "latest",
 "timeframes": {
   "1d":  {"bar_time": "2026-12-11T09:15:00+05:30", "session_date": "2026-12-11", "complete": true,
           "adjustment": "split_dividend", "bars_used": 1250, "warmup": "full",
           "values": {"ema_50": 0.0, "rsi_14": 0.0}, "warnings": []},
   "1mo": {"error": {"code": "insufficient_history", "need_bars": 200, "have_bars": 150}}},
 "conventions": {"rsi": "wilder", "ema_seed": "sma"}}
```

Values are placeholders. `series` output keeps the most recent rows and adds `truncated`. The tool result's
text is a one or two line summary: left empty, the Go SDK repeats the whole JSON there, which doubles the token cost.

## 5. Errors and data quality

A Go error from a tool handler fails the whole call. So a failure for one symbol or timeframe is a field in the output, and
only a failure of the whole request is a tool error. A tool error's text starts with the code.

| Code | Meaning | Extra fields | Retry? |
|---|---|---|---|
| `invalid_argument` | bad or conflicting input | `field` | no |
| `unknown_symbol` | provider has no such symbol | | no |
| `ambiguous_symbol` | several markets match | `choices` | no |
| `unsupported_interval` | interval not available for this data | | no |
| `insufficient_history` | too few bars for a value | `need_bars`, `have_bars` | no |
| `no_data` | provider returned nothing for the range | | maybe |
| `rate_limited` | provider refused for rate | `retry_after_s` | yes |
| `provider_unavailable` | network, block or format change | | yes |
| `calendar_unknown` | date outside calendar coverage (a warning on data tools) | | no |
| `data_quality_blocked` | data failed the checks below | `problems` | no |

Every message says what to try next. No failure is returned as an empty success. Arguments that fail the schema are rejected by
the SDK with its own text, which does not start with a code. `NaN` and infinity become `null` with a reason before encoding
(Go's JSON encoder fails on them; VWMA gives `NaN` when a whole window has no volume).

**Data quality gate**, per series:
- `BLOCK`: price not above zero; high below low; open or close outside high-low; duplicate or unsorted times.
- `WARN`: missing sessions against the calendar; zero volume on a traded day; stale last bar; a daily close that moves over 40%.

A broken row blocks the series only if it is the latest one, or if 3 or more of the latest 250 are broken. Other broken rows are
dropped with a warning that names the recent ones. An open or close up to 1% outside high-low is kept with a warning (Yahoo does
this). A broken row that is still forming is dropped with a warning and never blocks. With `as_of`, the data is cut first,
so later rows neither warn nor block, and a past date counts as complete even outside calendar coverage.

Crypto, currencies, futures and options are refused. The volume ratio compares a bar cut short by the close only with
short bars of the same time.

**Volume.** Yahoo reports no volume for NSE's opening bar at `1m`, `5m` and `1h` (58 of 60 days at `1h`; `15m` and `30m` are
fine), and none for indices. Where volume cannot be trusted, `vwap`, `obv`, `vwma` and the volume ratio return `no_data` with
the reason instead of a number.

**Warm-up.** A value needs at least TA-Lib's lookback for that function. For smoothed indicators the server also computes the
lookback with `UnstableAutoPrec4`; with fewer bars the value is returned with `"warmup": "partial"`. For RSI(14) that setting
adds 140 bars. The server holds two `Core` values, configured once at startup, because their setters are not safe to call while
other goroutines use them. It fetches enough history for the longer lookback when the provider has it.

## 6. Multi-timeframe confluence

| Profile | Intervals |
|---|---|
| `intraday` | `1d`, `1h`, `15m` |
| `swing` (default) | `1wk`, `1d`, `1h` |
| `positional` | `1mo`, `1wk`, `1d` |
| `long_term` | `1mo`, `1wk` |

Per timeframe, two families give a direction. Each input is +1, -1 or 0.

| Family | Inputs | State |
|---|---|---|
| Trend | close vs EMA50; EMA20 vs EMA50; EMA50 vs EMA200 (left out if unavailable) | `bullish` if all are +1, `bearish` if all are -1, else `mixed`; `unavailable` with fewer than two inputs |
| Momentum | RSI14 (+1 above 55, -1 below 45, else 0); sign of the MACD histogram | `bullish` if the sum is positive and neither is -1; `bearish` mirrored; `neutral` if both are 0; else `mixed`; `unavailable` if either is missing |

**Timeframe verdict:** `unavailable` if either family is; else `bullish`, `bearish` or `neutral` if both agree; else `mixed`.
ADX14 (trending at 25 or more), ATR%, Bollinger position and volume against its 20-bar average are reported as context and
**do not vote**.

**Alignment** across timeframes, with a count of each verdict:

| Result | Condition |
|---|---|
| `fully_bullish` / `fully_bearish` | every requested timeframe has that verdict |
| `conflicting` | at least one bullish and at least one bearish |
| `leaning_bullish` / `leaning_bearish` | some have that verdict, none has the opposite, not all |
| `no_direction` | none is bullish or bearish |

There is no single numeric score. Every reading lists `{indicator, value, signal, reason}`. The thresholds are a starting
choice; nothing has tested whether they predict anything, and the server must not claim they do.

## 7. Providers and calendar

```go
type Provider interface {
    Name() string
    Capabilities() Capabilities // markets, intervals, history depth, delay
    Bars(ctx context.Context, q BarQuery) (Series, error)
    Search(ctx context.Context, query string) ([]Instrument, error) // may be unsupported
}

type Bar struct {
    Start                  time.Time // in the exchange's time zone
    Open, High, Low, Close float64
    Volume                 float64
}

type Series struct {
    Instrument  Instrument
    Interval    Interval
    Bars        []Bar // oldest first, unique times, no placeholder rows
    Events      []Event // splits and dividends
    Adjustment  Adjustment
    Source      string
    FetchedAt   time.Time
    Session     *Session // provider's current session, if given
}
```

Contract:
- Rows with missing prices are dropped, never filled with zero. So are flat zero-volume rows on a holiday.
- Bars outside the requested range are dropped.
- Errors are typed to match section 5.
- A fallback replaces a **whole series**. Bars from two sources are never joined.

**Yahoo (first version).** A plain `net/http` client against the chart endpoint (`/v8/finance/chart/{symbol}`), with no browser
imitation (D9). It **must send its own User-Agent**: Yahoo answered a Python client with one, and refused Go's default with
HTTP 429. Checked from Go on 2026-12-12. Ask for history with `period1` and `period2`, never `range=max` (it silently
returns monthly bars), and check `meta.dataGranularity`. Yahoo is unofficial and for personal use, and the server says so in
its README.

**Fallbacks (later).** `providers.md` lists Alpaca and Twelve Data (US) and NSE archive files (India, daily). Keys come from
environment variables as in `.agents/SECRETS.md`, never from tool arguments.

```go
type Calendar interface {
    Coverage(market Market) (from, to time.Time)
    Session(market Market, date time.Time) (Session, DayStatus) // open, closed or unknown
}
```

US holidays and early closes are computed from the exchange's rules in code (they matched every SPY trading day from 2000 to
2026-12-11). India's holidays are embedded data, generated from Python `exchange_calendars` (`XBOM`), plus special sessions and
Muhurat days kept in `india_overrides.txt`. NSE uses the BSE data; every weekday without an NSE bar from 2022 to 2026-12-11 was a BSE holiday.
The India data **ends on 2026-12-31**: until 2027 holidays are added from the exchange's list, India dates after that are
`unknown`, and the server works in that state. See `NOTICE` for the data's licence.

**`as_of`** cuts all bars after that date, for every timeframe. In the first version prices keep **today's** adjustment factors,
and the response says so (an `as_of_adjustment` warning).

## 8. Speed

In the servers tested for the report, time appeared to go mostly on fetching. The design therefore:

- caches series in memory, keyed by provider, symbol, base interval and adjustment, until the next bar can close (a forming
  bar: 60 seconds), and never past the next open;
- merges identical requests in flight;
- limits the request rate per provider, with at most 4 fetches at once;
- puts a `context` deadline on every provider call;
- derives `4h`, `1wk` and `1mo` from the cached base series.

**Targets, not measurements:** cached call under 50 ms; uncached single symbol and timeframe under 2 s at the 95th percentile;
start under 200 ms; memory under 100 MB. Benchmarks are part of the test plan. Logs go to stderr.

## 9. Test plan

Fixtures are **synthetic**, generated from a fixed seed. No Yahoo data is committed (decision D4 and Yahoo's terms). They include
gaps, flat runs, zero volume, a split, a holiday week, a half day and a special Saturday session.

| Test | Checks |
|---|---|
| Golden values | every indicator against Python TA-Lib 0.8.4 on the fixtures, relative difference up to 1e-9 |
| Prefix invariance | with the same first bar, a value at time t does not change when later bars are added |
| Warm-up | values flagged `full` agree with those from a much longer history, within a stated tolerance |
| No lookahead | a higher timeframe at time t uses only bars closed by t; `as_of` leaks nothing |
| Resampling and calendar | session-anchored buckets, holidays, early close, special Saturday, dates outside coverage |
| Confluence | a table of cases, including **1 bullish + 4 mixed must give `leaning_bullish`, never `fully_bullish`** |
| Provider | hand-written fake responses: nulls, unsorted rows, 429, malformed JSON, `&` in a symbol |
| MCP contract | schema snapshot; unknown argument and bad enum rejected; size limit per response |

No test needs the network. A separate, manual check calls Yahoo.

## 10. Checks before building

Done on 2026-12-12 ([Go checks](../../research/mcp-ta-landscape/go-checks.md), [Yahoo and calendar checks](../../research/mcp-ta-landscape/yahoo-and-calendar-checks.md)):
- a plain Go client with its own User-Agent reads Yahoo's chart endpoint;
- TA-Lib's Go module matches Python TA-Lib 0.8.4 on synthetic bars;
- enum lists added to the Go SDK's schemas are enforced, and unknown arguments are rejected;
- `UnstableAutoPrec4` gives a warm-up that agrees with a much longer history;
- resampled weekly and monthly bars against Yahoo's own;
- NSE trading days against the BSE calendar, 2022 to 2026.

Still open:
- whether Yahoo's intraday prices are split adjusted;
- India holidays for 2027, once NSE publishes them.

Versions: Go 1.27.5, MCP Go SDK v1.9.1, `ta-lib.github.io/go` v0.8.4, `golang.org/x/sys` v0.44.0 or later (D11).

## 11. Maintainer's answers (2026-12-12)

1. The first version is the six tools in section 4.
2. `as_of` uses today's adjustment factors at first, and the response says so.
3. NSE uses the BSE calendar until it is checked.
4. No keyed fallback in the first version.
5. The confluence inputs and thresholds in section 6 are the starting choice; they are untested and may change.
