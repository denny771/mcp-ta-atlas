# accelizero/stock_mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `ff1ad92 2025-11-17` ("first commit"; shallow clone in `_repos/accelizero__stock_mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope: the whole repo was read (6 files, ~1.1k lines: `stock_indicators_mcp.py` 600 lines is the server; `test_stock_indicators.py`, `stock_indicators_client_example.py`, `add_mcp_command.sh`, `requirements.txt`, `README.md`). Docs are in Chinese. README references `CLAUDE.md` and `main.py` (a Go project and a Python script) that are not in the repo.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/accelizero/stock_mcp | |
| License | None detected by GitHub; README says "MIT License" but there is no LICENSE file | `tier_a_meta.json`; 📄 `README.md:288-290` |
| Language | Python | ✅ |
| Stars / forks | 0 / 0 | (GitHub API, 2026-12-05) |
| Last commit | 2025-11-17 `ff1ad92` (single commit, "first commit") | `tier_a_meta.json` |
| Open issues / open PRs | 0 / 0 | `tier_a_meta.json` |
| Contributors | 1 | `tier_a_meta.json` |
| MCP SDK + version | Official Python SDK, low-level `mcp.server.Server` API, `mcp>=1.0.0` (unpinned) | ✅ `stock_indicators_mcp.py:28-31`, `requirements.txt` |
| Transports | stdio only | ✅ `stock_indicators_mcp.py:568` |
| Install method | From source: `pip install -r requirements.txt` (needs the TA-Lib C library), then `python stock_indicators_mcp.py`; `add_mcp_command.sh` registers it with `claude mcp add` | ✅ `add_mcp_command.sh:1`; 📄 `README.md:26-32` |
| Remote hosting support | ❌ none (stdio only, no HTTP app) | ✅ `stock_indicators_mcp.py:564-580` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | LongPort OpenAPI (`longport.openapi.QuoteContext.candlesticks`) only | ✅ `stock_indicators_mcp.py:24,222,252` |
| Free or paid; free-tier limits | Needs LongPort credentials (`LONGPORT_APP_KEY/APP_SECRET/ACCESS_TOKEN` via `Config.from_env()`), which means a LongPort/Longbridge brokerage account. Quote entitlements and limits are set by LongPort and are not handled in code | ✅ `stock_indicators_mcp.py:222`; 📄 `README.md:38-43`; limits ❓ |
| Official API or unofficial scraping (ToS risk) | Official broker SDK. Low ToS risk | ✅ `stock_indicators_mcp.py:24` |
| US daily / intraday | Yes in code: symbols like `AAPL.US` with all LongPort periods 1m…1Y | ✅ `stock_indicators_mcp.py:194-213,397` |
| India (NSE/BSE) daily / intraday | ❌ no India handling anywhere. LongPort does not list NSE/BSE (provider fact, not in repo) | ❌ |
| Other top-10 markets | The code passes the symbol through unchanged, so LongPort's HK/CN-A/SG coverage might work with `700.HK` / `600519.SH`. Neither the code nor the README mentions it | ❓ |
| Provider returns indicators natively? | No. Raw candles only; all indicators are computed locally with TA-Lib | ✅ `stock_indicators_mcp.py:252,266-289` |
| Fallback between providers | ❌ none | ❌ |
| Symbol handling | Passed through verbatim (LongPort `TICKER.MARKET` format). No normalization or validation | ✅ `stock_indicators_mcp.py:252` |
| Adjusted vs unadjusted prices | **Unadjusted** (`AdjustType.NoAdjust`). Splits inside the 200-bar window distort every indicator | ✅ `stock_indicators_mcp.py:252` |
| Timezones; sessions; holiday calendars | Candle timestamps are converted to Asia/Shanghai for all markets (`stock_indicators_mcp.py:360`) and never returned. The output `timestamp` is `datetime.now()` in Shanghai, not the last bar's time (`:333`). No session or holiday logic | ✅ |
| Currency handling | ❌ none (no currency field in output) | ❌ |
| Caching | ❌ none. README lists caching as "to do" | ❌; 📄 `README.md:265,283` |
| Rate-limit handling / retries | ❌ none. Any exception is logged and turned into `None`, then a generic error | ✅ `stock_indicators_mcp.py:339-341` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals | 1m, 2m, 3m, 5m, 10m, 15m, 20m, 30m, 45m, 1h, 2h, 3h, 4h, 1d, 1w, 1M, 1Q, 1Y (all map to LongPort `Period` enums). Whether the installed `longport` version has every enum (e.g. `Min_45`, `Quarter`) is ❓: a missing one would crash at import | ✅ `stock_indicators_mcp.py:194-213` |
| Intraday history depth | `limit` candles (default 200). Not validated and not paginated. LongPort's per-request maximum is not handled | ✅ `stock_indicators_mcp.py:228,252,452` |
| Multi-timeframe in one call? | Yes: `get_multi_timeframe_analysis` loops over a list of timeframes | ✅ `stock_indicators_mcp.py:480-518` |
| Higher TFs fetched natively or resampled? | **Fetched natively**: one `candlesticks(symbol, period, 200)` call per timeframe. No resampling anywhere | ✅ `stock_indicators_mcp.py:493-494,251-252` |
| Timeframe alignment method | None. Each timeframe is fetched separately and nothing compares bar times across timeframes. Bar timestamps are dropped from the output, so the LLM cannot check alignment | ✅ `stock_indicators_mcp.py:343-363,500-513` |
| Current unfinished candle treatment | Not handled. `close[-1]` is used as "current price" and as the last indicator input, so any forming candle LongPort returns is included. Whether LongPort returns the forming bar is ❓ (provider behavior) | ✅ `stock_indicators_mcp.py:292-298`; provider ❓ |
| Lookahead-bias risk | No resampling, so no resample lookahead. The real risk is repainting: HTF values (e.g. 1M RSI on day 3 of the month) come from a partial bar and are not labeled as such | ✅ (by absence of any completed-bar filter) |
| MTF summary / confluence output | ❌ none. The output is per-timeframe blocks of price, EMA20, MACD hist, RSI7, ATR14 and "% change". EMA60, RSI14 and BB are computed but not shown in MTF mode, and there is no cross-TF verdict | ✅ `stock_indicators_mcp.py:501-513` |

Other MTF defects:
- The schema default is `["1M","1w","1d","4h"]` (`:427`), but the code default is `["1d","4h","1h","15m"]` (`:483`). Clients that do not fill schema defaults get the code default, which contradicts the tool description.
- Both the comment and the README claim concurrent fetching (`:491`; 📄 `README.md:264`). The code is a sequential `for` loop of blocking SDK calls inside an `async` handler, which blocks the event loop (`:493-494`).
- The MTF tool hard-codes 200 candles per timeframe (`:494`). `timeframes` is not validated as a list: a string would be iterated character by character.

## 4. Indicators
- Full list (all computed locally with **TA-Lib** on closes/HLC; none are configurable by the caller):
  | Indicator | Params | Configurable | Impl |
  |---|---|---|---|
  | EMA | 20, 60 | no | `talib.EMA` `:99`, called `:275-276` |
  | MACD (DIF/DEA/HIST) | 12/26/9, **HIST ×2** (Chinese-exchange convention) | no | `talib.MACD` `:116-124` |
  | RSI | 7, 14 | no | `talib.RSI` `:137`, called `:282-283` |
  | ATR | 14 | no | `talib.ATR` `:147` |
  | Bollinger | 20, 2σ, SMA basis (`matype=0`) | no | `talib.BBANDS` `:157-163` |
  Count: 5 indicator types (EMA, MACD, RSI, ATR, BBANDS).
- Moving averages: EMA20/EMA60 only. No SMA (except the BB middle band), WMA, HMA, VWMA or DEMA/TEMA. No crossover detection, slope or price-vs-MA distance ❌.
- Correctness:
  - EMA seeding: TA-Lib `EMA` seeds with the SMA of the first `period` closes (library behavior, not repo code). With 200 bars, EMA60 has about 140 post-seed bars, enough to converge.
  - RSI smoothing: TA-Lib `RSI` uses Wilder smoothing ✅ (library).
  - ATR smoothing: TA-Lib `ATR` uses Wilder smoothing seeded with the SMA of TR (library).
  - MACD: the histogram is multiplied by 2 (`:124`). The tool output labels it "MACD柱 / MACD HIST" without saying it is doubled (only the README says so, `README.md:205`). An LLM comparing it with other sources gets a 2× discrepancy.
  - Warm-up period handling: length guards return an empty array when there are too few bars (`:95,112,134,144,154`). The "current" values then fall back to **`0.0`**, not null (`:293-298`). For example, `limit=40` or a young listing reports "EMA60: 0.00" and "MACD hist 0.000" as if they were real values. The leading NaNs of the last-10 series are serialized as `None`/"NaN" (`:181-184,540-541`).
  - Enough history for long MAs: the default 200 bars is fine for EMA60. There is no SMA200. For 1Y bars, most symbols have fewer than 60 bars, so EMA60 silently becomes 0.0.
  - NaN handling: NaN becomes `None` in the dataclass and "NaN" in the markdown text ✅ `:178-185,536-544`.
- Other value issues: `price_change_pct` is measured against the **first bar of the fetched window** (`:301`), for example 200 hours back, but is labeled simply "价格变化" (price change), which an LLM will read as a daily change. The field `mid_prices` actually holds closes (`:50,305`). Prices are unadjusted (`:252`).

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | ❌ | ❌ |
| Candlestick patterns | ❌ | ❌ |
| Chart patterns | ❌ | ❌ |
| Divergences | ❌ | ❌ |
| Volume analysis (VWAP, OBV, volume profile) | ❌ (raw last-10 volumes only) | ✅ `:306` |
| Relative strength vs index/sector | ❌ | ❌ |
| Signal scoring / composite rating | ❌ | ❌ |
| Screener | ❌ | ❌ |
| Backtesting | ❌ | ❌ |
| Alerts | ❌ | ❌ |
| Chart images | ❌ | ❌ |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | ❌ |
| Expense ratio | ❌ | ❌ |
| AUM | ❌ | ❌ |
| NAV vs price (premium/discount) | ❌ | ❌ |
| Tracking error | ❌ | ❌ |
| Sector/country exposure | ❌ | ❌ |
| ETF overlap | ❌ | ❌ |

## 7. LLM / MCP tool design
- Tool count: **2** ✅ `stock_indicators_mcp.py:388-433`
- Tools:
  | Tool | Purpose | Inputs |
  |---|---|---|
  | `get_stock_indicators` | One symbol, one timeframe: current values plus last-10 series of 13 fields | `symbol` (str, required), `timeframe` (str, default "1h"), `limit` (int, default 200) |
  | `get_multi_timeframe_analysis` | One symbol, several timeframes, short per-timeframe block | `symbol` (str, required), `timeframes` (array of str; schema default ["1M","1w","1d","4h"], code default differs) |
- Schema quality: weak. `timeframe` has no `enum` even though valid values are a closed set (`:399-403`). `limit` has no min/max. Descriptions are in Chinese only. There is no `outputSchema`.
- Output format: Markdown text with Chinese labels: current values, then "last 10 points, oldest to newest" arrays for close, volume, EMA20/60, MACD DIF/DEA/HIST, RSI7/14, ATR14 and BB upper/middle/lower (`:520-562`). There are **no bar timestamps**, only the server's wall-clock time. The `asdict` result is computed and then discarded (`:470`). The README's JSON example (`README.md:123-145`) does not match the real (markdown) output.
- Typical response size: single TF ≈ 13 series × 10 values × ~4 tokens + ~150 tokens of headers ≈ **600–800 tokens** (Chinese labels cost ~2 tokens/char). MTF ≈ 7 lines × ~9 tokens per timeframe ≈ 60 tokens per TF, so **~250–300 tokens** for 4 TFs. Method: counted fields in the formatter × typical token cost of a 2-decimal number.
- MCP resources / prompts / structured output: ❌ / ❌ / ❌.
- Error messages useful to an LLM?: No. Every failure becomes `{"error": "获取 X (tf) 数据失败"}` ("fetch failed") with no cause, including an invalid timeframe, an unknown symbol, a missing API connection and fewer than 20 bars (`:241-263,463-467`). An unknown tool name raises `ValueError` (`:446`).

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | `test_stock_indicators.py` is a manual live script that logs values, with no assertions and no fixtures. It needs LongPort credentials. No indicator-value tests | ✅ `test_stock_indicators.py:21-97` |
| CI | ❌ none (no `.github`) | ❌ |
| Typing | Type hints and dataclasses on public methods. No mypy config | ✅ `:47-79,90-186` |
| Structure | Single file: dataclasses, `IndicatorCalculator` (thin TA-Lib wrappers), `StockDataProvider`, `StockIndicatorsMCPServer` | ✅ |
| Docs | Chinese README, partly inaccurate: claims JSON output, concurrency, MIT license, and refers to files not in the repo | 📄 |
| Logging | `logging.basicConfig` to stderr (safe for stdio), emoji messages | ✅ `:34-38` |
| Error handling | One broad `except Exception` that returns `None`. A failed LongPort connection at startup is swallowed (`ctx=None`), and every later call returns the generic error | ✅ `:221-226,339-341` |
| Security | Credentials come from env/.env via `python-dotenv` (`:41`). No secrets in the repo. stdio only, so there is no network exposure. Dependencies are unpinned (`>=`) | ✅ |

## 9. Verdict
- Strengths:
  - Fetches each timeframe natively from a broker feed instead of resampling, so the HTF bars use the exchange's own session boundaries.
  - Uses TA-Lib, giving standard Wilder RSI/ATR and SMA-seeded EMA, and converts NaN to null.
  - The compact "current value plus last-10 series" layout lets an LLM see indicator direction without a large payload.
- Weaknesses:
  - Unadjusted prices (`:252`). Missing indicators shown as `0.0` (`:293-298`). No bar timestamps. The forming candle is included and not flagged.
  - Paid/credentialed broker data only, no India, two tools with fixed parameters, Chinese-only schema text, errors carry no cause.
  - The MTF tool is a sequential loop of blocking calls in an async handler. Its defaults disagree between schema and code (`:427` vs `:483`). It has no confluence output.
- Gaps: SMA/WMA/HMA/VWMA, crosses, distance to MA, ADX, Stochastic, VWAP, OBV, pivots, S/R, any summary or signal, caching, retries, tests.
- Design ideas worth reusing (ideas only):
  - Return "current value + short recent series (oldest→newest)" per indicator so the LLM sees slope and turning points cheaply.
  - Native HTF fetch where the provider supports it, as an alternative to local resampling (but label partial bars).
  - Expose a configurable list of timeframes in one MTF call.
- Mistakes to avoid:
  - Never print missing values as `0.0`. Use null plus a reason ("needs 60 bars, got 40").
  - Always include the last bar's timestamp and a `bar_complete` flag. Report the data time, not the server time.
  - Use split-adjusted prices for indicators. Document conventions such as MACD hist ×2 in the output itself.
  - Keep schema defaults identical to code defaults. Use `enum` for timeframes. Do not claim concurrency for a sequential loop.

## Matrix row
```json
{"repo": "accelizero/stock_mcp", "license": "none (README claims MIT, no LICENSE file)", "lang": "Python", "mcp_sdk": "mcp>=1.0.0 (low-level Server)", "transports": "stdio", "install": "source (pip -r requirements.txt + TA-Lib C lib)",
 "providers": "LongPort OpenAPI", "free_data": "no", "official_api": "yes",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "no", "india_intraday": "no", "other_top10": "unknown",
 "etf_support": "unknown", "index_support": "unknown",
 "intervals": "1m,2m,3m,5m,10m,15m,20m,30m,45m,1h,2h,3h,4h,1d,1w,1M,1Q,1Y", "weekly_monthly": "yes", "mtf_one_call": "yes", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 5, "indicator_engine": "TA-Lib", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "yes",
 "sma": "no", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 2, "output_style": "markdown text (Chinese labels): current values + last-10 series", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "~600-800 single TF; ~250-300 MTF (4 TFs)",
 "tests": "no", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "no", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "no"}
```
