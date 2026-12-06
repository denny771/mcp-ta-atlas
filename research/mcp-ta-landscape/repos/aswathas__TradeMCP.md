# aswathas/TradeMCP

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `d15c18d 2026-10-24` (shallow clone in `_repos/aswathas__TradeMCP`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: all of `src/trademcp/` except `analytics/fundamentals.py` and `providers/screener.py`, which I only skimmed (fundamental ratios and Screener.in HTML parsing, not TA). I also read `tests/test_indicators.py`, `.github/workflows/ci.yml`, the README, `pyproject.toml` and the start of `bin/trademcp.js`. I did not read `scripts/` or `showcase/`; they are demo-site and tooling code, not reachable from MCP tools.
Separate check: I re-typed the Supertrend direction logic and the TSI formula into my own scratch script (no repo code imported or run) to confirm the two bugs below.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/aswathas/TradeMCP | tier_a_meta.json |
| License | MIT | ✅ `LICENSE`, `pyproject.toml:11` |
| Language | Python ≥3.11, pure Python (no numpy/pandas) | ✅ `pyproject.toml:10`, `src/trademcp/analytics/indicators.py:1` |
| Stars / forks | 1 / 0 | (GitHub API, 2026-12-05) |
| Last commit | 2026-10-24 `d15c18d` (repo created 2026-10-21; it is 3 days old) | tier_a_meta.json |
| Open issues / open PRs | 0 / 1 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | `mcp>=2.3,<3` (official Python SDK v2, high-level `MCPServer` class) | ✅ `pyproject.toml:15`, `src/trademcp/app.py:6-17` |
| Transports | stdio only | ✅ `src/trademcp/__main__.py:17` |
| Install method | Install from source (`pip install -e .`, then `python -m trademcp` or the `trademcp` script). An npm wrapper exists but is not published; when used, it builds a venv and pip-installs deps in a postinstall step. | ✅ `pyproject.toml:23-24`, `bin/trademcp.js:211-223`; 📄 README:34-41 says not on npm yet |
| Remote hosting support | None | ❌ (no SSE/HTTP transport in `src`) |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | **Yahoo Finance** (unofficial `query1` endpoints for chart v8, quote v7, fundamentals-timeseries, search; `get_summary` is defined but unused). **NSE static CSVs** from `nsearchives.nseindia.com` (`EQUITY_L.csv`, index constituent lists), used only for the symbol master, index membership and industry. **Screener.in** HTML scraping for India-specific ratios. **No NSE bhavcopy and no NSE price data at all**: every OHLCV bar comes from Yahoo. | ✅ `src/trademcp/providers/yahoo.py:21-25`, `providers/nse.py:18-27`, `providers/screener.py:19` |
| Free or paid; free-tier limits | Free, no key. Yahoo throttling is not documented. | ✅ README:7; `http.py` has no key handling |
| Official API or unofficial scraping (ToS risk) | All unofficial. Yahoo needs a cookie+crumb handshake (`fc.yahoo.com`, then `getcrumb`) and the client sends a spoofed Chrome user-agent. Screener.in pages are parsed with regex. The NSE files are public static archives, which is the lowest-risk part. ToS risk: medium (Yahoo) to medium-high (Screener.in scraping). | ✅ `providers/yahoo.py:94-121`, `config.py:8-12`, `providers/screener.py:22-60` |
| US daily / intraday | Not a goal. A US ticker only works by accident: resolution falls through to Yahoo search and the result is labelled `exchange="NSE"`. | ✅ `src/trademcp/symbols.py:192-216` (incidental) |
| India (NSE/BSE) daily / intraday | Daily: yes, via `SYMBOL.NS` / `.BO`. BSE is honoured only by the `exchange` parameter of `get_quote` and `get_price_history`; the technical tools always use the resolved `.NS` ticker. Intraday: `1h/30m/15m/5m` are passed straight to Yahoo, **but every bar's timestamp is cut to `YYYY-MM-DD`**, so intraday bars all share the same date string. | ✅ `tools/market.py:64-68`, `providers/yahoo.py:183`, `tools/technical.py:99` |
| Other top-10 markets | Not supported by design. Only the incidental Yahoo-search fallback described above. | ✅ `symbols.py:192-216` |
| Provider returns indicators natively? | No. Everything is computed locally. | ✅ `analytics/indicators.py` |
| Fallback between providers | Quotes: Yahoo v7 quote, then a quote built from chart bars. Symbols: NSE master, then Yahoo search. Screener.in is optional. **OHLCV has a single source with no fallback.** | ✅ `providers/yahoo.py:246-284`, `symbols.py:152-216` |
| Symbol handling | Accepts `RELIANCE`, `NSE:TCS`, `RELIANCE.NS`, ISIN, fuzzy company name (token overlap ≥0.8), and index aliases (`NIFTY`, `BANKNIFTY`, `VIX`, `SENSEX`), mapped to Yahoo `^NSEI`, `^NSEBANK`, `^CNX*` and so on. Ambiguous Yahoo-search results come back with `alternatives`. NSE ETFs are not in `EQUITY_L.csv`; `NIFTYBEES.NS` works through the suffix path. | ✅ `symbols.py:12-43`, `108-221`; ETF list absence ✅ `providers/nse.py:27` |
| Adjusted vs unadjusted prices; corporate actions | `adj_close` is parsed and returned in candles, **but all indicators use `close`**, i.e. Yahoo's raw close (Yahoo's convention is split-adjusted, not dividend-adjusted; that convention is not verified here). `events=div,split` is requested but the events are never used. | ✅ `providers/yahoo.py:138,192`, `tools/technical.py:24`, `analytics/signals.py:41` |
| Timezones; sessions; holiday calendars | Timestamps are converted to a UTC date only. NSE daily bars, stamped 09:15 IST (03:45 UTC), land on the right day; intraday times are lost. `includePrePost=false`. No holiday calendar; bars with a null close are skipped. | ✅ `providers/yahoo.py:138,180-183` |
| Currency handling | `currency` is passed through from Yahoo meta (default "INR"). No conversion. | ✅ `tools/market.py:168,252` |
| Caching | Disk TTL cache: JSON files under `~/.cache/trademcp`, sha256 keys, TTLs per data type (price 15 min, quote 5 min, fundamentals 6 h, universe 12 h, Screener.in profile 24 h). No size bound or eviction. Intraday and daily bars share the same 15-minute TTL. | ✅ `cache.py:15-47`, `config.py:17-22` |
| Rate-limit handling / retries | Up to 3 attempts with linear backoff plus jitter on 429/5xx, timeouts and transport errors. Upstream concurrency is capped by `asyncio.Semaphore(8)`. Quotes are batched 40 per call, but `get_market_breadth` and `get_index_snapshot` still request one ticker at a time. The crumb is memoised for the life of the process and never refreshed; expiry is only survived through the chart fallback. | ✅ `http.py:16,48-81`, `providers/yahoo.py:96-121,227-245`, `tools/market.py:303-310,364-373` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | Free strings passed through to Yahoo. The docs list `1d, 1wk, 1mo, 1h, 30m, 15m, 5m`; there is no enum and no validation. `get_technical_analysis` and `get_support_resistance` are hard-wired to `1d`. | ✅ `tools/market.py:208`, `tools/technical.py:99,211,274` |
| Intraday history depth | Whatever Yahoo allows for the `range`/`interval` pair. Nothing in code checks Yahoo's limits; the Yahoo error text is returned instead. | ✅ `providers/yahoo.py:153-154`; actual limits ❓ |
| Multi-timeframe in one call? | No. | ❌ |
| Higher TFs fetched natively or resampled? | Fetched natively from Yahoo (`1wk`, `1mo`). No resampling code. | ✅ `providers/yahoo.py:138`; resampling ❌ |
| Timeframe alignment method | Not applicable. | ❌ |
| Current unfinished candle treatment | None. Yahoo's in-progress daily bar is treated as complete in signals, RSI and the screener. Pivots use `bars[-2]` as the "previous" bar: correct during the session, one session stale after the close. | ✅ `analytics/signals.py:45,333` |
| Lookahead-bias risk | Low. No resampling, and swing points exclude the last 3 bars. Ichimoku compares price with the *undisplaced* spans, i.e. the cloud plotted 26 bars ahead; that is the wrong reference but not lookahead. | ✅ `analytics/indicators.py:627-633,842`, `analytics/signals.py:139-145` |
| MTF summary / confluence output | None. | ❌ |

## 4. Indicators
- **Full list.** The registry has 57 output series, which matches the README's "57". They come from **35 distinct indicator families**. Parameters are fixed: the tool's only knobs are `range`, `interval` and `limit`. Source: local, hand-written pure Python in `analytics/indicators.py`; no TA-Lib, pandas-ta or `ta` library. Registry at ✅ `tools/technical.py:26-84`:
  - **Trend:** SMA 20/50/200; EMA 9/21/50/200; MACD 12/26/9 (line, signal, histogram); ADX 14 with +DI/−DI; Supertrend 10/3 (line only); Parabolic SAR 0.02/0.2; Ichimoku 9/26/52 (tenkan, kijun, senkou A/B); Aroon 14 up/down; Vortex 14 ±; linear slope 20.
  - **Momentum:** RSI 14 and 7; Stochastic 14/3 (%K, %D); StochRSI 14/3/3 (%K only); CCI 20; Williams %R 14; MFI 14; ROC 10; CMO 14; TSI 25/13; Ultimate Oscillator 7/14/28; Awesome Oscillator 5/34.
  - **Volatility:** ATR 14; true range; Bollinger 20/2 (upper, middle, lower, %B, bandwidth); Keltner EMA20 ± 2×ATR10; Donchian 20; historical volatility 30; z-score 20.
  - **Volume:** OBV; VWAP; CMF 20; A/D; PVT; Force Index 13; volume ratio 20.
- **Moving averages.** Only SMA and EMA. WMA, HMA, VWMA, DEMA and TEMA are absent ❌. There is no crossover *event* detection (golden/death cross), only state: "Price > SMA50 > SMA200" alignment and "SMA20 above/below SMA50" ✅ `analytics/signals.py:107-123`. MA slope is not computed; the closest thing is a generic `linear_slope_20` of close ✅ `indicators.py:95-109`. Price-vs-MA distance ❌.
- **Correctness:**
  - **EMA seeding:** SMA of the first `period` values, then α = 2/(n+1) (TA-Lib style) ✅ `indicators.py:31-42`. The MACD signal line is an SMA-seeded EMA over the defined MACD values ✅ `indicators.py:134-153`.
  - **RSI smoothing:** Correct Wilder RMA, seeded with the SMA of the first n changes ✅ `indicators.py:45-55,115-131`. Edge case: a completely flat window (avg_loss = 0 and avg_gain = 0) gives 100 instead of 50/undefined.
  - **ATR smoothing:** Wilder RMA of TR. TR[0] = H−L is included in the seed average, unlike TA-Lib, which drops bar 0; the difference decays away ✅ `indicators.py:357-369`. ADX is Wilder-smoothed DX and its first value appears at index 26 ✅ `indicators.py:372-409`.
  - **Bugs found:**
    - **Supertrend direction is wrong.**
      - In an uptrend it flips to −1 whenever `close <= final_upper`, and in a downtrend it flips back to +1 whenever `close >= final_lower`. Since close almost always sits between the bands, the direction alternates nearly every bar.
      - My re-typed replica flipped on 279 of 289 bars of a random walk. The textbook rule tests against the opposite bands.
      - The unit test passes only because 40 bars has the right parity.
      - This signal carries weight 3 in the composite score. Its note text is also inverted: "Supertrend is above price" when bullish.
      - ✅ `indicators.py:600-605`, `tests/test_indicators.py:124-128`, `analytics/signals.py:124-128`.
    - **TSI is wrong.** It uses Wilder RMA instead of EMA, takes `abs()` of the *smoothed* momentum instead of smoothing |momentum|, and single-smooths the numerator. The replica produced values such as −152, outside ±100 ✅ `indicators.py:270-283`.
    - **DeMark pivots are wrong.** The close<open case uses `H+L+2C` instead of `H+2L+C`. The flat case returns `{r1: C, s1: L, s2: H}`. The labels are shifted: "r1" holds X/4 (the pivot) and "s1" holds X/2−L (actually R1) ✅ `indicators.py:813-820`. Classic, Camarilla, Fibonacci and Woodie are correct ✅ `indicators.py:771-811`.
    - **Tweezer top/bottom candle colours are reversed** ✅ `indicators.py:995-999`.
    - **VWAP is cumulative from the first bar of the fetched series.** With default `1y` daily data that is a 1-year anchored VWAP; on intraday data it never resets per session. Yet it is labelled plainly "VWAP" and scored as a signal ✅ `indicators.py:475-485`, `analytics/signals.py:207-209`.
    - **Vortex is scaled ×100**, which is non-standard (~100 instead of ~1.0) ✅ `indicators.py:349-350`.
    - **Historical volatility is always annualised with √252**, whatever the interval ✅ `indicators.py:451-456`, `tools/technical.py:79`.
    - Bollinger uses population SD, which matches TradingView ✅ `indicators.py:58-68`. Stochastic is the fast version (raw %K); %D is SMA3 ✅ `indicators.py:156-175`.
  - **Warm-up period handling:** Series are padded with `None` until enough data exists. Indicators with no defined value are **silently dropped** from tool output ✅ `tools/technical.py:146-148`. `_last()` returns the last non-None value, so a value can be stale without any warning ✅ `analytics/signals.py:11-15`.
  - **Enough history for long MAs?** Partly. The default `range="1y"` gives about 248 daily bars (the code's own comment says so at ✅ `tools/market.py:52-53`), so SMA200 has about 48 defined points and EMA200 about 48 recursion steps after its SMA seed (acceptable). With `range="6mo"` or `interval="1wk"`, SMA200/EMA200 vanish silently and the composite score loses the SMA-alignment signal without saying so ✅ `analytics/signals.py:107`. No auto-extension of the lookback ❌.
  - **NaN handling / serialization:** No NaN is produced, because `None` is used throughout. JSON goes through `json.dumps(default=str)`; markdown renders NaN or None as "-" ✅ `formatting.py:21-29,108-109`. Markdown rescales any number ≥1e5 to "L/Cr" units, so a ₹1.4 lakh share price or an OBV value prints as "1.40 L" ✅ `formatting.py:30-33`.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Five pivot styles (DeMark is buggy, see §4), Fibonacci retracement over the last 252 bars, fractal swing highs/lows (3/3, last 10 of each), Donchian 20, ATR, position in range | ✅ `analytics/signals.py:328-368`, `indicators.py:766-848` |
| Candlestick patterns | 18 patterns over the last 10 bars, each with a bias and a note; no trend-context filter; tweezers reversed | ✅ `indicators.py:870-1001` |
| Chart patterns | None | ❌ |
| Divergences | None | ❌ |
| Volume analysis (VWAP, OBV, volume profile) | Anchored-at-start VWAP, OBV, OBV 21-bar change signal, CMF, A/D, PVT, Force Index, volume ratio. No volume profile. | ✅ `indicators.py:462-561`, `analytics/signals.py:218-221`; profile ❌ |
| Relative strength vs index/sector | 30-day return difference vs NIFTY 50/SENSEX, plus beta and alpha. Index alignment is by trailing length, not by date. | ✅ `analytics/signals.py:293-306`, `indicators.py:685-707` |
| Signal scoring / composite rating | About 25 rule-based signals with strength 0–3, normalised to −100…+100, then labelled Strong Buy … Strong Sell. Contaminated by the Supertrend bug and by anchored VWAP. | ✅ `analytics/signals.py:104-241` |
| Screener | NIFTY 50/100/500 or the first 600 symbols of the NSE master. 10 fundamental filters plus RSI and above-SMA50/200 filters. **Bug: symbols whose technicals failed to load skip the technical filters and pass.** The payload reports truncation honestly. | ✅ `tools/screener.py:74-323`, bug at `tools/screener.py:275-288` |
| Backtesting | None | ❌ |
| Alerts | None | ❌ |
| Chart images | None (the showcase website draws charts in the browser) | ❌ in `src` |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | None | ❌ |
| Expense ratio | None | ❌ |
| AUM | None | ❌ |
| NAV vs price (premium/discount) | None | ❌ |
| Tracking error | None | ❌ |
| Sector/country exposure | Portfolio sector weights only, taken from the NIFTY 500 industry list; not for ETFs | ✅ `tools/screener.py:427-431`; ETF ❌ |
| ETF overlap | None | ❌ |

## 7. LLM / MCP tool design
- **Tool count:** 14 (6 market, 3 technical, 3 fundamentals, 2 screening/portfolio). Every tool takes `response_format` (`markdown` | `json`).

| Tool | Purpose | Inputs (defaults) | Source |
|---|---|---|---|
| `trademcp_search_symbol` | Search NSE listings | `query`, `limit=15` | `tools/market.py:80` |
| `trademcp_get_quote` | Quote, valuation, 1w–1y returns | `symbol`, `exchange="NSE"` | `tools/market.py:116` |
| `trademcp_get_price_history` | OHLCV candles, newest first, plus period summary | `symbol`, `range="6mo"`, `interval="1d"`, `limit=60`, `exchange` | `tools/market.py:201` |
| `trademcp_get_index_snapshot` | Quotes for 15 Indian indices | `indices=None` | `tools/market.py:272` |
| `trademcp_get_market_breadth` | Advance/decline, top movers, % above 200-DMA | `index="NIFTY 50"`, `include_trend=True` | `tools/market.py:334` |
| `trademcp_compare_stocks` | 2–5 stocks: quote, ratios, technical score | `symbols[]` | `tools/market.py:435` |
| `trademcp_get_technical_indicators` | Latest plus N recent values of any of the 57 series | `symbol`, `indicators=None`, `range="1y"`, `interval="1d"`, `limit=5` | `tools/technical.py:91` |
| `trademcp_get_technical_analysis` | Composite signal score, risk stats, candle patterns (daily only) | `symbol`, `range="1y"`, `benchmark="NIFTY 50"` | `tools/technical.py:178` |
| `trademcp_get_support_resistance` | Pivots, Fibonacci levels, swings, Donchian (daily only) | `symbol`, `range="1y"` | `tools/technical.py:247` |
| `trademcp_get_fundamentals` | Ratios, health score, Screener.in metrics | `symbol`, `include_india_metrics=True` | `tools/fundamentals.py:46` |
| `trademcp_get_valuation` | Valuation sheet with verdict and optional peers | `symbol`, `peers=False` | `tools/fundamentals.py:98` |
| `trademcp_get_financial_statements` | Income statement, balance sheet, cash flow | `symbol`, `period="annual"`, `years=5` | `tools/fundamentals.py:214` |
| `trademcp_screen_stocks` | Fundamental and technical screen | `universe`, 10 fundamental filters, `rsi_below/above`, `above_sma50/200`, `limit=20`, `sort_by`, `sort_order` | `tools/screener.py:74` |
| `trademcp_analyze_portfolio` | Portfolio P&L, weights, risk, flags | `holdings[{symbol,quantity>0,cost_price?}]`, `benchmark` | `tools/screener.py:326` |

- **Schema quality:**
  - Strengths: every parameter has a pydantic `Field` description ✅ `tools/technical.py:18-19,93-101`. `response_format` is a real enum ✅ `tools/common.py:14-16`. Tools carry readOnly/idempotent/openWorld annotations ✅ `tools/common.py:32-42`.
  - Weaknesses: `range`, `interval`, `exchange`, `benchmark`, `universe`, `sort_by`, `sort_order` and `period` are free strings whose allowed values appear only in descriptions. `limit` says "1-100" but has no `ge/le` bounds. Indicator names are not enumerated in the schema; unknown names come back in `unknown_indicators` ✅ `tools/technical.py:128-131,173-174`.
- **Output format:** Markdown tables or a pretty-printed JSON string, built by one generic renderer ✅ `formatting.py:64-109`. Interpretation is included: signal notes in plain English, and a composite label.
- **Typical response size** (estimate: rows × fields × ~tokens per cell, including markdown padding):
  - `get_technical_indicators` with defaults (57 series × 5 points): **~8–10k tokens**. The markdown repeats every series, once as a summary row and again as its own section with a points table (`tools/technical.py:151-171` rendered by `formatting.py:73-79`).
  - `get_technical_analysis`: ~2–3k tokens (about 25 signal rows × ~40 tokens, plus 33 indicator rows and candle rows).
  - `get_support_resistance`: ~3.5–4.5k tokens, of which **~60% is a full Donchian series** (2 × ~248 values) that is returned unintentionally ✅ `analytics/signals.py:357`.
  - `get_price_history` with defaults: ~2–2.5k tokens (60 rows × 7 fields).
- **MCP resources / prompts / structured output:** No resources and no prompts ❌ (grep). Tools are annotated `-> str`, and no output models or outputSchema are defined. Whether SDK v2 auto-wraps a `str` result into structuredContent is ❓.
- **Error messages useful to an LLM?:** Mostly yes. They are short and actionable ("Check the ticker, or use trademcp_search_symbol", "retry shortly") ✅ `providers/yahoo.py:157-159`, `http.py:64-67,78-81`. However, they are returned as ordinary text (`"Error: ..."`), not as `isError` results ✅ `tools/common.py:26-29`.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | 105 `def test_` functions found by grep (the README claims 109); offline, using monkeypatch. Indicator tests are sanity checks on synthetic series: SMA/EMA on 1..5, RSI = 100/0 on monotonic data, ATR on constant ranges, flat-series Bollinger, classic pivots. **No comparison against a reference (TA-Lib/TradingView).** The Supertrend test passes by parity luck. Nothing covers TSI, DeMark, VWAP or Ichimoku values. | ✅ `tests/test_indicators.py:38-281` |
| CI | GitHub Actions: pytest on Python 3.11 and 3.13, a wheel build, and a live stdio smoke test (`continue-on-error`) | ✅ `.github/workflows/ci.yml:20-72` |
| Typing | Full type hints and `from __future__ import annotations`. `Annotated` + pydantic for tool parameters. No mypy in CI. | ✅ throughout; `ci.yml` |
| Structure | Clean layers: providers / analytics / tools / formatting / cache / http / symbols. Indicators are pure functions over lists. | ✅ `src/trademcp/*` |
| Docs | Long README with tool tables, plus an `evals/evaluation.xml` QA set for LLM evaluation | ✅ `evals/evaluation.xml` |
| Logging | `basicConfig` to stderr, but no logger calls anywhere in `src`, so there is effectively no logging | ✅ `__main__.py:14-16`; grep |
| Error handling | Typed `DataSourceError` and `SymbolNotFound`; partial-failure reporting (`errors`, `unavailable` lists); the cache is best-effort | ✅ `http.py:19-20`, `tools/market.py:328-330`, `cache.py:43-44` |
| Security (API keys, secrets in repo, risky deps, network exposure) | No keys or secrets. Spoofed browser user-agent. Regex scraping of Screener.in. Unbounded disk cache in the home directory. The npm postinstall builds a venv and pip-installs. stdio only, so nothing is exposed on the network. | ✅ `config.py:8-12`, `cache.py:17-18`, `bin/trademcp.js:211-223` |

## 9. Verdict
- **Strengths:**
  - No API key. Uses NSE's static archive CSVs for the universe and index membership, which sidesteps the bot protection on NSE's JSON API.
  - Strong symbol resolver: ticker, name, ISIN, `NSE:`, `.NS`/`.BO` and index aliases.
  - Clean pure-function indicator code with correct SMA, EMA, Wilder RSI, ATR, ADX, MACD, Bollinger and Camarilla.
  - Readable, LLM-oriented output (signal notes, markdown/json switch, readOnly annotations, truncation and `unavailable` reporting).
  - Offline tests plus CI.
- **Weaknesses:**
  - Several hand-written indicators are wrong (Supertrend, TSI, DeMark, tweezers), and the composite score inherits them.
  - Intraday is effectively broken because timestamps are cut to dates.
  - VWAP is not session-anchored.
  - Parameters are fixed, with no WMA/HMA/VWMA/DEMA/TEMA.
  - Long MAs are silently dropped when history is short.
  - The default indicator dump is about 10k tokens.
  - OHLCV has a single, unofficial source (Yahoo).
- **Gaps:** MTF analysis, resampling, unfinished-candle flags, crossover events, MA distance and slope, divergences, ETF data, markets outside India, reference-value tests.
- **Design ideas worth reusing (ideas only):**
  - Use exchange static listing files as the symbol master, and an LLM-friendly resolver that returns `alternatives`.
  - Each signal is `{indicator, value, signal, strength, note}`, with a normalised score that reports the bullish/bearish/neutral counts.
  - Payloads that state truncation, scan caps and unavailable items explicitly.
  - Per-data-type cache TTLs.
  - `response_format` switch.
  - An evaluation QA file for tool-use testing.
- **Mistakes to avoid:**
  - Unit tests that only check a single final value (the Supertrend parity trap). Use reference data and check several consecutive bars.
  - Dropping the time-of-day from intraday bars.
  - Cumulative VWAP over the whole fetch.
  - Silently omitting indicators that lack history, instead of auto-extending the lookback or warning.
  - Returning full series where only the latest value is meant (Donchian).
  - Annualising with 252 on non-daily data.
  - Unvalidated free-string intervals.
  - Duplicating data in the markdown rendering.

## Matrix row
```json
{"repo": "aswathas/TradeMCP", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp>=2.3,<3 (MCPServer)", "transports": "stdio", "install": "source (pip -e); npm wrapper unpublished",
 "providers": "Yahoo Finance (prices/quotes/fundamentals), NSE static CSV archives (symbols/index lists), Screener.in (scrape)", "free_data": "yes", "official_api": "no",
 "us_daily": "no", "us_intraday": "no", "india_daily": "yes", "india_intraday": "yes", "other_top10": "no",
 "etf_support": "no", "index_support": "yes",
 "intervals": "free string to Yahoo: 5m,15m,30m,1h,1d,1wk,1mo (intraday timestamps truncated to date); TA/S-R tools daily only", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 35, "indicator_engine": "hand-written pure Python (no numpy/TA lib); 57 output series from 35 indicators", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "yes",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "yes", "adx": "yes", "stochastic": "yes", "supertrend": "yes", "ichimoku": "yes", "obv": "yes", "pivots": "yes",
 "support_resistance": "yes", "candlestick_patterns": "yes", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "yes", "signal_scoring": "yes", "screener": "yes", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 14, "output_style": "markdown tables or JSON string (switch) with plain-English signal notes + composite label", "structured_output": "yes", "resources": "no", "prompts": "no", "est_response_tokens": "2-4k typical; ~8-10k for default get_technical_indicators",
 "tests": "yes", "indicator_value_tests": "yes", "ci": "yes", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "yes", "symbol_normalization": "yes", "adjusted_prices": "no"}
```
Notes on matrix values:
- `supertrend`, `vwap` and `ichimoku` are "yes" because they exist in code, but they are incorrect or non-standard (§4).
- `india_intraday` is "no" because intraday bars lose their timestamps.
- `enough_history_long_ma` is "yes" only for the default `1y` daily case.
- `indicator_value_tests` means sanity values only, not reference comparisons.
- `fallback_providers` covers quotes and symbol resolution only, not OHLCV.

Matrix correction (hands-on, 2026-12-05): `structured_output` set to yes; `tools/list` showed an outputSchema on every tool.

Matrix correction (hands-on, 2026-12-05): India intraday set to yes: 1h bars and indicators were returned (timestamps cut to dates). US stays no (India-only by design), although AAPL and SPY worked live.
