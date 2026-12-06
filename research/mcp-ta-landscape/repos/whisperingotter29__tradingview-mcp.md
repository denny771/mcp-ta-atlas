# whisperingotter29/tradingview-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `f483c74 2026-03-16` (shallow clone in `_repos/whisperingotter29__tradingview-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

> Tiny repo: one 429-line `src/tradingview_mcp/server.py`, a README and a pyproject. Everything was read.
> Behaviour of the `tradingview_ta` dependency (default column list, `analysis.time`, single `requests.post` with no retry, `add_indicators` exists) was checked against that library's public `main.py` (v3.3.0), because the library is not vendored in this repo. Those facts are marked "(lib)".

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/whisperingotter29/tradingview-mcp | tier_a_meta.json |
| License | MIT | `pyproject.toml:6`, `LICENSE` |
| Language | Python ≥3.10 | `pyproject.toml:7` |
| Stars / forks | 1 / 1 | (GitHub API, 2026-12-05) |
| Last commit | 2026-03-16 f483c74 "Initial commit: TradingView MCP server with 6 tools" (the only commit) | tier_a_meta.json |
| Open issues / open PRs | 0 / 0 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | `mcp[cli]>=1.2.0` (`mcp.server.fastmcp.FastMCP`) | ✅ `pyproject.toml:18`, `src/tradingview_mcp/server.py:24` |
| Transports | stdio only | ✅ `src/tradingview_mcp/server.py:423-425` |
| Install method | from source (`uv sync` / `pip install -e .`) or `uv tool run --from git+…` | 📄 `README.md:30-54`; ✅ `pyproject.toml:23-24` (script entry) |
| Remote hosting support | ❌ (stdio only, no Docker) | ✅ `server.py:425` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | TradingView only: `tradingview_ta.TA_Handler` (scanner.tradingview.com), `tradingview_screener.Query`, and TradingView symbol-search (`symbol-search.tradingview.com/symbol_search/v3/`) | ✅ `server.py:25,93-105,250,307` |
| Free or paid; free-tier limits | Free, no key. No documented limits (unofficial endpoint). | ✅ (no auth anywhere) |
| Official API or unofficial scraping (ToS risk) | **Unofficial.** These are private, undocumented TradingView endpoints. The symbol-search call spoofs `Origin: https://www.tradingview.com` (`server.py:252-255`). The docstring falsely calls the screener "TradingView's official screener API" (`server.py:293`). ToS risk is high. I did not check the exact ToS clauses. | ✅ code; ❓ legal text |
| US daily / intraday | Yes, through `screener="america"` with intervals 1m to 1M (but see the 1M bug in §3) | ✅ `server.py:42-53,57-59` |
| India (NSE/BSE) daily / intraday | Yes in principle: `screener="india"`, `exchange="NSE"/"BSE"`. Not tested in the repo. | ✅ `server.py:63` |
| Other top-10 markets | `japan` and `korea` are in the map. Any other string (`hongkong`, `taiwan`, `canada`, `china`, …) passes through unchanged to tradingview_ta. There is no validation. | ✅ `server.py:56-74,88-90` |
| Provider returns indicators natively? | Yes. Every value is a TradingView scanner column. Nothing is computed locally except tradingview_ta's BUY/SELL tallies (lib). | ✅ `server.py:108-132` |
| Fallback between providers | ❌ | — |
| Symbol handling (AAPL, RELIANCE.NS, ^NSEI, 7203.T) | The caller must supply `symbol` + `exchange` + `screener` separately, all upper-cased (`AAPL`/`NASDAQ`/`america`, `RELIANCE`/`NSE`/`india`). There is no Yahoo-style or `EX:SYM` parsing and no index aliases. `search_symbol` helps discovery. | ✅ `server.py:93-105,230-277` |
| Adjusted vs unadjusted prices; corporate actions | ❓ (whatever the TradingView scanner uses; nothing in code) | — |
| Timezones; sessions; holiday calendars | ❌. The output `time` is `datetime.now()` at fetch time (lib), not the bar timestamp. | ✅ `server.py:114` + (lib) |
| Currency handling | ❌ (not requested or returned) | — |
| Caching | ❌ | searched |
| Rate-limit handling / retries | ❌. One request per handler call, no retry (lib), 15 s timeout. | ✅ `server.py:104` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | 1m, 5m, 15m, 30m, 1h, 2h, 4h, 1d, 1w, 1M | ✅ `server.py:42-53` |
| Intraday history depth | Not applicable. These are snapshot values only, no bars are returned. | ✅ |
| Multi-timeframe in one call? | Yes, `get_multi_timeframe(symbol, exchange, screener, intervals="5m,15m,1h,4h,1d")`. It loops **sequentially, with one HTTP request per interval** (5 by default), inside an `async` function that calls the blocking `get_analysis()` and so blocks the event loop. | ✅ `server.py:166-193` |
| Higher TFs fetched natively or resampled? | Native (TradingView server-side per resolution) | ✅ `server.py:188-189` |
| Timeframe alignment method | None. The requests are separate, so each TF snapshot comes from a slightly different moment. | ✅ |
| Current unfinished candle treatment | Not handled. The values describe the forming bar of each TF. | ✅ (absence) |
| Lookahead-bias risk | None (live snapshot, no history or backtest) | ✅ |
| MTF summary / confluence output | **None computed.** The docstring promises a "confluence check" (`server.py:175-176`), but the tool only returns a JSON list of per-TF tradingview_ta summaries (`summary`, `oscillators`, `moving_averages` with BUY/SELL/NEUTRAL counts and TradingView's RECOMMENDATION). Aggregation is left to the LLM. A failed TF becomes `{"interval", "error"}` in place. | ✅ `server.py:184-193,108-118` |

**Bug:** `_resolve_interval` lower-cases the key (`server.py:79`), so `"1M"` (monthly) becomes `"1m"` and silently returns **1-minute** data. The `"1M"` dict key (`:52`) can never match. Monthly is unreachable, and asking for it gives the wrong timeframe without any error.

## 4. Indicators
- **Full list:** whatever tradingview_ta's default column list holds (lib: about 90 columns, including RSI, RSI[1], Stoch.K/D, CCI20, ADX ±DI, AO, Mom, MACD.macd/signal, Stoch.RSI.K, W.R, BBPower, UO, EMA/SMA 5/10/20/30/50/100/200, Ichimoku.BLine, VWMA, HullMA9, classic/Fibonacci/Camarilla/Woodie/DeMark pivots, P.SAR, BB.upper/lower, OHLCV, change, Recommend.*). Defaults are TradingView's and not configurable. **No local computation.** The tool cannot request extra columns: tradingview_ta has `add_indicators` (lib), but the code never calls it.
  - `get_indicator_values` takes a comma list of keys and returns `indicators.get(k)`, so any key outside the default list silently comes back `null` (`server.py:121-126,221-225`). The README claim "supports all TradingView indicators" (`README.md:133`) is false.
  - `get_price_data` asks for `ATR` and `change_abs` (`server.py:393-404`). Neither is in tradingview_ta's default list (lib), so they are **always null**. Its docstring advertises "VWAP (via VWMA)" and "daily pivots" (`server.py:384-385`). VWMA is not VWAP. The pivot columns are `Pivot.M.Classic.*`, and whether their period matches "daily" is ❓.
- **Moving averages:** SMA and EMA (5 to 200), VWMA, HullMA9, all from the provider. WMA, DEMA and TEMA are ❌. There is no crossover detection, slope or price-to-MA distance. tradingview_ta's per-MA BUY/SELL label (price vs MA) appears inside `moving_averages.COMPUTE` (lib).
- **Correctness:**
  - EMA seeding: not applicable (provider)
  - RSI smoothing: not applicable (provider; TradingView's RSI is Wilder)
  - ATR smoothing: not applicable (and ATR is never actually returned)
  - Warm-up period handling: provider-side
  - Enough history for long MAs: provider-side, using TradingView's full history
  - NaN handling / serialization: `screen_market` maps `"nan"` to None (`server.py:357-358`). Other tools `json.dumps` whatever tradingview_ta returns (None becomes null).

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Only raw classic pivot values in `get_price_data` | ✅ `server.py:398-400` |
| Candlestick patterns | ❌ | searched |
| Chart patterns | ❌ | |
| Divergences | ❌ | |
| Volume analysis (VWAP, OBV, volume profile) | ❌ (raw `volume` and VWMA only) | |
| Relative strength vs index/sector | ❌ | |
| Signal scoring / composite rating | Provider only: TradingView RECOMMENDATION plus tradingview_ta BUY/SELL/NEUTRAL counts | ✅ `server.py:115-117` |
| Screener | `screen_market`: sort by any column, filters on min volume and min/max change %, at most 50 rows, 14 fixed columns. **Bug:** the market is `type_map.get(market_type, screener)`, and the default `market_type="stock"` maps to `"america"`, so `screener="india"` is **ignored** unless `market_type` is set to an unmapped value. `futures` also maps to `america`. | ✅ `server.py:280-372` (bug at `:327-336`) |
| Backtesting | ❌ | |
| Alerts | ❌ | |
| Chart images | ❌ | |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | searched |
| Expense ratio | ❌ | |
| AUM | ❌ | |
| NAV vs price (premium/discount) | ❌ | |
| Tracking error | ❌ | |
| Sector/country exposure | ❌ | |
| ETF overlap | ❌ | |
ETFs work only as ordinary symbols (for example `SPY`/`AMEX`/`america`). No ETF-specific code.

## 7. LLM / MCP tool design
- **Tool count:** 6 (`@mcp.tool()` at `server.py:140,166,196,230,280,375`)

| Tool | Purpose | Inputs |
|---|---|---|
| get_technical_analysis | TradingView summary for 1 TF | symbol, exchange, screener="america", interval="1d" |
| get_multi_timeframe | the same summary for N TFs | symbol, exchange, screener="america", intervals="5m,15m,1h,4h,1d" (CSV string) |
| get_indicator_values | raw values for chosen keys | symbol, exchange, screener="america", interval="5m", indicators=CSV (21 default keys) |
| search_symbol | TradingView symbol search, top 15 | query, type="" |
| screen_market | gainers/losers screener | screener="america", sort_by="change", sort_order="desc", limit=20, min_volume, min_change_pct, max_change_pct, market_type="stock" |
| get_price_data | OHLCV, pivots, BB, EMAs snapshot | symbol, exchange, screener="america", interval="5m" |

- **Schema quality:** weak. All parameters are free strings; there are no enums for interval, screener or market type. List parameters are passed as CSV strings rather than arrays. A tool parameter named `type` shadows the builtin. Docstrings are short with examples. There are no annotations (`readOnlyHint`, etc.).
- **Output format:** every tool returns a **JSON string** (`json.dumps(..., indent=2)`) typed `-> str`, not structured data. It is raw values plus TradingView's labels, with no interpretation.
- **Typical response size** (estimated as keys × ~6 tokens with indent=2 whitespace): `get_multi_timeframe` with 5 TFs × ~40 nested fields (summary + oscillators.COMPUTE with 11 entries + moving_averages.COMPUTE with 15 entries) ≈ 1.5-2k tokens. `get_indicator_values` with defaults (21 keys) ≈ 250 tokens. `get_price_data` ≈ 300. `screen_market` with 20 rows × 15 fields ≈ 1.5-2.5k. `search_symbol` with 15 × 4 ≈ 400.
- **MCP resources / prompts / structured output:** ❌ / ❌ / ❌
- **Error messages useful to an LLM?** Partly. Errors are plain text such as `"Error fetching analysis for X: <exception>"` (`server.py:162-163`), returned as a normal result, not `isError`. The interval error lists the valid values (`server.py:82-85`). tradingview_ta's "Exchange or symbol not found" passes through.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | ❌ none | file list |
| CI | ❌ | no `.github/` |
| Typing | Partial hints; `Any` for analysis objects | ✅ `server.py:108,121` |
| Structure | A single module | ✅ |
| Docs | README (setup for Perplexity, Claude and Cursor, example prompts). It over-claims "all TradingView indicators" and "VWAP". | 📄 |
| Logging | `logging.basicConfig(INFO)` (stderr) and a logger that is defined but unused | ✅ `server.py:27-28` |
| Error handling | Broad `except Exception` → string | ✅ |
| Security (API keys, secrets in repo, risky deps, network exposure) | No secrets and no keys. Dependency floors are open (`tradingview-screener>=2.5.0`, `mcp>=1.2.0`), with no lockfile. stdio only, so no network exposure. | ✅ `pyproject.toml:17-21` |

## 9. Verdict
- **Strengths:** (1) Minimal and readable: 6 tools, about 430 lines. (2) A caller-chosen list of intervals in one MTF call, with errors kept per TF. (3) A raw-values tool with a selectable key list, plus a symbol-search tool for resolving tickers.
- **Weaknesses:** (1) The MTF "confluence" is not computed at all: it is N sequential requests that return TradingView summaries, blocking the event loop. (2) Real bugs: `1M` silently becomes 1-minute; `screen_market` ignores `screener` by default; `ATR`/`change_abs` are always null. (3) Unofficial endpoints with no retry, cache or throttle; JSON-string outputs with no schema; no tests.
- **Gaps:** no local indicators, no configurable periods, no unfinished-candle policy, no symbol normalisation, no ETF data, no history or backtest, no hosting.
- **Design ideas worth reusing (ideas only):** an `intervals` list parameter for MTF; per-TF error entries instead of failing the whole call; a "raw values for chosen keys" tool next to a "summary" tool; a symbol-search tool to resolve venue and ticker before analysis.
- **Mistakes to avoid:** case-folding identifiers where case carries meaning (`1m` vs `1M`); a default argument that overrides a sibling argument (`market_type` vs `screener`); advertising fields the provider never returns (ATR, VWAP); calling blocking I/O inside `async` tools; claiming "official API" for a scraped endpoint; promising "confluence" in a docstring without computing it.

## Matrix row
```json
{"repo": "whisperingotter29/tradingview-mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp[cli]>=1.2.0 (FastMCP)", "transports": "stdio", "install": "source / uv tool run --from git",
 "providers": "TradingView scanner + symbol-search (unofficial, via tradingview-ta / tradingview-screener)", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "yes",
 "etf_support": "yes", "index_support": "unknown",
 "intervals": "1m,5m,15m,30m,1h,2h,4h,1d,1w (1M broken -> 1m)", "weekly_monthly": "yes", "mtf_one_call": "yes", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 0, "indicator_engine": "provider (TradingView columns via tradingview_ta); none local", "provider_indicators": "yes", "params_configurable": "no", "enough_history_long_ma": "yes",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "yes", "vwma": "yes", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "unknown", "macd": "yes", "bollinger": "yes", "atr": "no", "vwap": "no", "adx": "yes", "stochastic": "yes", "supertrend": "no", "ichimoku": "yes", "obv": "no", "pivots": "yes",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "yes", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 6, "output_style": "JSON strings of raw provider values + TradingView ratings", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "250-2.5k (MTF 5 TFs ~1.5-2k)",
 "tests": "no", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "no", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "unknown"}
```
`indicators_count` is 0 because no indicator is computed locally; about 90 provider columns are passed through. `signal_scoring` is TradingView's own rating, passed through. `ichimoku` is the base line only.
