# Hands-on / empirical findings (2026-12-05)

## Yahoo (yfinance 1.8.0) coverage probe — _handson/probe_yahoo.py, data/yahoo_probe.json
- Daily: decades of history for US, NSE (.NS), indices (^NSEI, ^BSESN), China (.SS/.SZ), Japan (.T), Euronext (.PA/.AS), HK (.HK), Taiwan (.TW), Korea (.KS), Canada (.TO).
- 1h: ~730 calendar days (≈3,600–6,500 bars) for all markets tested.
- 1m: last ~8 days only; period=30d at 1m returned EMPTY for every symbol.
- **BSE (.BO) daily is broken for several large caps**: RELIANCE.BO, INFY.BO, HDFCBANK.BO return only ~15–24 daily rows (period=max/5y/start=2020), while TCS.BO returns full history and 1h .BO data is fine. => never use .BO as the primary daily source; prefer .NS and fall back.
- Timezones returned as exchange-local tz-aware index (America/New_York, Asia/Kolkata, ...).

## Adjusted vs unadjusted (reference.py)
- SPY SMA200 on 2026-12-01: 733.89 unadjusted vs 731.58 adjusted (dividends) -> 0.3% gap; RSI/MACD/ATR differ in 2nd–4th decimal.
- RELIANCE.NS SMA200: 1321.46 vs 1318.97 (dividend adjustment).

## Other providers (empirical, 2026-12-05)
- Stooq CSV endpoint (stooq.com/q/d/l/?s=aapl.us&i=d): now returns an HTML JavaScript bot-verification page for every symbol tested (aapl.us, spy.us, reliance.ns, 7203.jp, ^spx) -> no longer usable for automated free access (not bypassed; bypassing bot detection is out of bounds).
- NSE official static archives reachable with a plain HTTP GET: daily CM bhavcopy zip (nsearchives.nseindia.com/content/cm/BhavCopy_NSE_CM_0_0_0_20261204_F_0000.csv.zip -> 200, 208 KB) and daily index closes (archives.nseindia.com/content/indices/ind_close_all_04122026.csv -> 200). EOD only, unadjusted; corporate actions must be applied separately. Terms of automated use not explicitly found (see NSE Terms of Use).

## Server hands-on tests (2026-12-05, Saturday: all markets closed, so unfinished-candle behaviour could NOT be observed live)

Setup: each server in its own venv under `_handson/venvs/` (Python 3.13.18 fetched by uv; lockfile used where present:
tradingmcp, maverick, financekit). Build backends were plain setuptools/hatchling, no setup.py or build hooks. Servers were started
with a minimal environment (no user variables, no API keys) in an empty working directory. Client: `_handson/mcp_probe.py`
(mcp 2.3.0). Plans in `_handson/plans/`, raw results in `_handson/results/<name>.json`. Token estimate = characters / 4.

| Server (commit) | Tools listed | tools/list ~tok | Init s | Calls | Median / max latency s | Median / max response ~tok |
|---|---|---|---|---|---|---|
| tradingmcp (c442b0d) | 13 | 4,057 | 2.2 | 12 | 0.23 / 0.97 | 488 / 643 |
| maverick-mcp | 38 (53 with optional extras) | 6,130 | 5.2 | 6 | 0.37 / 11.95 | 279 / 4,554 |
| alphasift | 15 | 2,124 | 3.1 | 6 | 0.28 / 13.37 | 410 / 5,013 |
| TradeMCP (d15c18d) | 14 | 6,802 | 3.1 | 12 | 0.18 / 1.44 | 5,283 / 5,469 |
| financekit-mcp (08da618) | 17 | 2,966 | 5.7 | 12 | 0.13 / 1.53 | 566 / 1,505 |

NOT installable: whisperingotter29/tradingview-mcp (MTF candidate). Its dependency `tradingview-screener` returned HTTP 404 on
https://pypi.org/simple/tradingview-screener/ and https://github.com/shner-elmo/TradingView-Screener also returned 404 (checked
2026-12-05). Search-engine pages still show releases up to 3.2.0 (May 2026). Reason unknown. financekit-mcp was tested instead.
accelizero/stock_mcp not tested (needs a LongPort API key).

### Symbol test (AAPL, SPY, RELIANCE.NS, NIFTYBEES.NS)
| Server | Daily | 1 hour |
|---|---|---|
| tradingmcp | quote + RSI backtest OK 4/4. No indicator tool | RSI backtest OK 4/4 (1,711 bars NIFTYBEES.NS). Timestamps are UTC without a label (09:15 IST shows as 03:45) |
| maverick-mcp | AAPL, SPY OK. RELIANCE.NS, NIFTYBEES.NS rejected: "Unsupported daily-history calendar" | not offered |
| alphasift | `diagnose_stock` returned found=false with empty bars 4/4, `live_snapshot_unavailable:TypeError` (seen on AAPL and RELIANCE.NS/NIFTYBEES.NS output; confirms the signature mismatch at alphasift/diagnose.py:433). `screen` us/india works, but technical fields are null (`daily_enriched: false`) | not offered |
| TradeMCP | OK 4/4 | OK 4/4, but intraday candles are printed with DATE ONLY (providers/yahoo.py:183), newest first |
| financekit-mcp | OK 4/4 | price_history OK 4/4 but dates only, no time (tools/technical.py:259); last 60 of 140 bars. technical_analysis is daily only |

### Behaviour observed
- Same AAPL close (345.87, 2026-12-04), three verdicts: maverick "moderately bearish" (trend neutral), financekit "MODERATELY BEARISH",
  TradeMCP "Buy" (score 22.9). RSI agrees (46.95 / 46.95 / 46.87) and ADX agrees (12.28-12.29): the disagreement is in the scoring.
- Live confirmation of the Bollinger convention: AAPL upper band 359.97 (maverick, ddof=1) vs 359.75 (financekit, ddof=0).
- Stochastic is not comparable: financekit k=28.0 d=36.8 (fast); maverick k=36.8 d=46.1 (smoothed) under the same labels.
- TradeMCP `get_technical_analysis("AAPL")` computes beta/alpha/relative strength against its default benchmark "NIFTY 50"
  (Indian index) and the output never names the benchmark.
- maverick `screening_get_all` returns empty lists with status "success" on a fresh install (screens have not been run).
- Error messages for a bad symbol: tradingmcp leaks the raw Yahoo URL/404 text; TradeMCP says "No Indian instrument matched" and
  names the search tool (good); financekit "No historical data found". Bad strategy name: tradingmcp lists the valid values (good).
- structuredContent/outputSchema: maverick 38/38, TradeMCP 14/14, financekit 17/17, tradingmcp 0, alphasift 0.

## Added 2026-12-06 (Node 26.14.0 portable in `_handson/node/`, sha256 verified; 4 GB RAM machine, one server at a time)
- fiale-plus (`plans/fiale.json`, `results/fiale.json`): 12 tools, ~6.3k schema tokens. `get_ta_summary` with timeframes
  15/60/240/1D/1W for NASDAQ:AAPL, AMEX:SPY, NSE:RELIANCE, NSE:NIFTYBEES: 4 of 4 OK, 0.28-0.77 s, ~390-404 tokens. `rank_by_ta`
  0.29 s; `lookup_symbols` 0.78 s. Timeframes must be `15`, `60`, `240`, `1D`, `1W`, `1M` (`15m` is rejected).
- stock-nse-india (`plans/nse.json`): 32 tools, ~2.2k schema tokens. Indicators for RELIANCE and NIFTYBEES 1.5-3.0 s, ~160-180
  tokens; history 1.4 s, ~3.2k tokens; 1h chart call returned `[]` on a Sunday. NSE did not block requests.
- investor-agent: 7 tools, ~1.4k schema tokens; calls captured by `ts_capture.py`.
- gh 2.106.1 installed in `_handson/gh/` (sha256 verified); not logged in.


## Code-search sweep (2026-12-06)
30 queries, 2,451 repos hit, 2,251 new; 230 with metadata, 192 cloned, 164 scanned, 11 read. Notes: repos/code-search-finds.md. Scripts: _raw/code_search*.py.
