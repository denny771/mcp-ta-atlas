# phuihock/mcp-talib

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `dc6fa4e 2025-11-20` (shallow clone in `_repos/phuihock__mcp-talib`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope: all of `src/` read (≈1.5k lines) plus representative tests. Pure compute server: **no market data provider**; the caller passes price arrays inline.

**Headline:** it is not a "150+ TA-Lib functions" server. It exposes **18 tools**: the 17 TA-Lib Overlap Studies plus RSI (README:76). Three of them (SMA, EMA, RSI) are hand-written Python, not TA-Lib.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/phuihock/mcp-talib | |
| License | No LICENSE file; `pyproject.toml` says MIT, README says MIT; GitHub reports none | ✅ `pyproject.toml:13` (no LICENSE in repo root) |
| Language | Python ≥3.11 | ✅ `pyproject.toml:14` |
| Stars / forks | 7 / 1 | (GitHub API, 2026-12-05) |
| Last commit | 2025-11-20 `dc6fa4e` (single visible commit) | tier_a_meta.json |
| Open issues / open PRs | 0 / 0 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | official SDK v1 `mcp[cli]>=1.0.0`, `mcp.server.fastmcp.FastMCP`; lock pins `mcp 1.21.2`, `ta-lib 0.6.8` | ✅ `pyproject.toml:16,25`, `uv.lock:633-634,1405-1406`, `src/mcp_talib/core/mcp_server.py:20` |
| Transports | stdio; streamable HTTP (+ wildcard CORS); separate non-MCP REST API mode | ✅ `src/mcp_talib/cli.py:55-66,86-107`, `transport/stdio.py:28`, `transport/http.py:33-49` |
| Install method | source (`uv sync`), console scripts `mcp-talib`, `mcp-talib-server`; Dockerfile (broken, see §8); requires native TA-Lib C library | ✅ `pyproject.toml:40-42`; 📄 README "Quick Start", "TA-Lib Platform Requirements" |
| Remote hosting support | HTTP transport binds `0.0.0.0` by default, CORS `*` with credentials | ✅ `cli.py:67-70`, `transport/http.py:39,48` |

## 2. Data layer
Not applicable: no provider. Inputs are bare float arrays (`close`, or `high`+`low`).

| Item | Finding | Mark / source |
|---|---|---|
| Providers used | None | ✅ `core/mcp_server.py:27-156` (only array params) |
| Free or paid; free-tier limits | n/a | — |
| Official API or unofficial scraping (ToS risk) | n/a | — |
| US daily / intraday | ❌ | — |
| India (NSE/BSE) daily / intraday | ❌ | — |
| Other top-10 markets | ❌ | — |
| Provider returns indicators natively? | ❌ | — |
| Fallback between providers | ❌ | — |
| Symbol handling | ❌ no symbols, no timestamps in tool inputs | ✅ `core/mcp_server.py:27-156` |
| Adjusted vs unadjusted prices; corporate actions | ❌ | — |
| Timezones; sessions; holiday calendars | ❌ (`MarketData.timestamp` field exists but no tool passes it) | ✅ `models/market_data.py:15` |
| Currency handling | ❌ | — |
| Caching | ❌ | — |
| Rate-limit handling / retries | n/a | — |

## 3. Timeframes & MTF
❌ Not applicable: no time axis at all (arrays only, no timestamps returned).

| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | n/a | — |
| Intraday history depth | n/a | — |
| Multi-timeframe in one call? | ❌ | — |
| Higher TFs fetched natively or resampled? | ❌ | — |
| Timeframe alignment method | ❌ | — |
| Current unfinished candle treatment | ❌ | — |
| Lookahead-bias risk | None introduced (stateless causal indicators) | — |
| MTF summary / confluence output | ❌ | — |

## 4. Indicators
- Full list (tool → defaults → engine), all params configurable via tool args (`core/mcp_server.py:27-156`):
  - `sma` (20) → **hand-written**, trimmed output `len-n+1` ✅ `indicators/sma.py:58-70`
  - `ema` (20) → **hand-written**, SMA seed, trimmed output ✅ `indicators/ema.py:58-70`
  - `rsi` (14) → **hand-written** Wilder, trimmed ✅ `indicators/rsi.py:58-84`
  - TA-Lib wrappers (full-length arrays with NaN warm-up): `bbands` (20, 2, 2, matype 0) ✅ `indicators/bbands.py:41`; `dema` (30), `tema` (30), `trima` (30), `wma` (30), `kama` (10), `t3` (5, 0.7), `ma` (30, matype 0) ✅ `indicators/ma.py:36`; `mama` (0.5, 0.05); `mavp`; `midpoint` (14); `midprice` (14); `ht_trendline`; `sar` (0.02, 0.2) ✅ `indicators/sar.py:39`; `sarext` (8 params). ✅ `grep "import talib"` lists 15 modules.
- Moving averages: SMA, EMA, WMA, DEMA, TEMA, TRIMA, KAMA, T3, MAMA, MA(matype) ✅; ❌ HMA, ❌ VWMA, ❌ crossover detection, ❌ slope, ❌ price-vs-MA distance. ❌ MACD, ATR, ADX, Stochastic, OBV, VWAP etc. (not in the registry, `indicators/__init__.py`).
- Correctness:
  - EMA seeding: SMA of first n closes, then `(c-prev)*2/(n+1)+prev` ✅ `indicators/ema.py:60-70` (TA-Lib-compatible).
  - RSI smoothing: Wilder, seed = mean of first n changes ✅ `indicators/rsi.py:66-74`. **Off-by-one in output:** the loop smooths in change n+1 *before* emitting, so the seed RSI (close index n) is never output; first value = close index n+1, length `len-n-1` (`indicators/rsi.py:72-84`). Values at matching timestamps equal Wilder/TA-Lib, but the array is one element shorter than the usual convention and unpadded. Flat series (avgGain=avgLoss=0) → RS=inf → RSI 100 (`rsi.py:77-78`).
  - ATR smoothing: ❌ no ATR.
  - Warm-up: **three inconsistent alignment conventions** in one server: SMA/EMA trimmed to `len-n+1`, RSI trimmed to `len-n-1`, TA-Lib tools full length with NaN prefix (`bbands.py:47-49`). No timestamps are returned, so an LLM cannot align series by date; only `metadata.input_points/output_points` hint at the offset.
  - Enough history for long MAs: n/a (caller supplies); hand-written tools return `success:false` "Not enough data points" (`sma.py:58-64`), TA-Lib tools just return all-NaN.
  - NaN handling: TA-Lib NaN warm-up values are passed through unconverted via `.tolist()` (`bbands.py:47-49`); whether the SDK emits them as `NaN` tokens (invalid strict JSON) or `null` is ❓. Inputs are not checked for NaN.
  - `mavp`: `minperiod`/`maxperiod` are read and echoed in metadata but **never passed to TA-Lib** (`indicators/mavp.py:34-35,43`); `periods=None` calls `ta.MAVP(close, None)` (`mavp.py:45`), likely an error.

## 5. Beyond indicators
❌ Nothing beyond indicator arrays.

| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | ❌ | — |
| Candlestick patterns | ❌ (TA-Lib CDL* not exposed) | — |
| Chart patterns | ❌ | — |
| Divergences | ❌ | — |
| Volume analysis (VWAP, OBV, volume profile) | ❌ | — |
| Relative strength vs index/sector | ❌ | — |
| Signal scoring / composite rating | ❌ | — |
| Screener | ❌ | — |
| Backtesting | ❌ | — |
| Alerts | ❌ | — |
| Chart images | ❌ | — |

## 6. ETF-specific
❌ Not applicable.

| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | — |
| Expense ratio | ❌ | — |
| AUM | ❌ | — |
| NAV vs price (premium/discount) | ❌ | — |
| Tracking error | ❌ | — |
| Sector/country exposure | ❌ | — |
| ETF overlap | ❌ | — |

## 7. LLM / MCP tool design
- Tool count: **18** (`calculate_<name>`), one tool per indicator ✅ `core/mcp_server.py:27-156,248-250`. Scaling this pattern to all ~150 TA-Lib functions would mean ~150 tools; the repo has no grouping/dispatcher tool.
- How OHLCV is passed: **inline parallel float arrays** (`close: List[float]`, or `high`/`low` for SAR/MIDPRICE), no symbols, no timestamps, no `open`/`volume` in any tool ✅ `core/mcp_server.py:30,96,102`.
- Two server factories exist:
  - `core/server.py:create_server` — 18 hand-written, typed functions (`close: List[float], timeperiod: int = 20`) with docstrings on only 3 tools ✅ `core/server.py:14-27,146-153`. Used only by a test (`tests/test_api_tools_list.py:6,13`), not by the CLI.
  - `core/mcp_server.py:create_mcp_server` — **the one the CLI runs** (`cli.py:88`). Tools are generated by a factory whose function signature is just `async def tool_func(**kwargs)` (`core/mcp_server.py:209`); the typed `params`/`defaults` in `TOOL_SPECS` are **never read** (only defined, lines 30-155), and the description is a one-liner (`core/mcp_server.py:226-227`). The advertised inputSchema therefore cannot describe `close`, `timeperiod` or defaults; what FastMCP generates for `**kwargs` and whether normal calls validate is ❓ — **must be tested hands-on** (likely an opaque single `kwargs` parameter).
- Functional bug in the CLI path: `midprice`, `sar`, `sarext` map only `high`/`low` into `MarketData` (`core/mcp_server.py:98,104,130,179`), but `MarketData.close` is required (`models/market_data.py:10`), so these three always return `success:false` (validation error). The unused `core/server.py` worked around it with `close=[0]` (`core/server.py:271`). The REST API path never passes `high`/`low` at all (`http_api_server.py:139-142`).
- Schema quality: poor in the running server (see above); acceptable in the unused one (types, no enums for `matype`, no descriptions). Per-indicator `input_schema` properties exist but are dead code and use stale names `close_prices`/`high_prices` (`indicators/sma.py:28-45`, `indicators/midprice.py:20-26`).
- Output format: `{"success", "values": {<name>: [...]}, "metadata": {params, input_points, output_points}}`; errors as `{"success": false, "error": "..."}` (`core/mcp_server.py:182-196`), never MCP `isError`.
- Typical response size (values × ~8 tokens per unrounded float): 250 closes → SMA(20) ≈ 231×8 ≈ 1.9k tokens; BBANDS ≈ 3×250×8 ≈ 6k tokens. Input ≈ 250×4 ≈ 1k tokens per series (cheaper than per-candle dicts). No `last_n`/tail option; values are not rounded.
- MCP resources / prompts / outputSchema: ❌ resources, ❌ prompts; return type `Dict[str, Any]` (outputSchema behaviour depends on SDK, ❓).
- Error messages: hand-written tools give "Not enough data points. Need at least N, got M" (`sma.py:62`); TA-Lib exceptions are stringified; pydantic errors leak raw text.
- Extra surfaces: REST `POST /api/tools/{name}` + `GET /api/tools` (`http_api_server.py:48-166`) and a Typer CLI `call`/`list` (`cli_tools.py:34-91`), all reusing the indicator registry (good idea; implementation only passes `close`).

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | Partly: unit tests spawn the stdio server and compare to `talib` with `assert_allclose` (e.g. `tests/unit/test_bbands.py:21-43`), but they send `close_prices` while tools now take `close` (18 occurrences), so they are likely stale/failing after the last "rename params" commit ❓. Several "tests" are scripts with no `test_` functions (`tests/unit/test_tool_call.py`). | ✅ files cited |
| CI | ❌ no `.github/` | ✅ repo listing |
| Typing | Partial hints, no type checker configured | ✅ `pyproject.toml:50-78` (ruff/black/isort only) |
| Structure | registry + `BaseIndicator` adapters + transports; duplicated server factories | ✅ `indicators/registry.py`, `indicators/base.py`, `core/` |
| Docs | README over-claims ("All TA-Lib Overlap Studies" is true for the registry but the MCP examples use stale `close_prices`; "26+ tests") | 📄 README:76,80,158-161 |
| Logging | File-based via mandatory `logging.conf` (logs to `console.log`, keeps stdio clean); server **refuses to start** without it | ✅ `cli.py:20-30`, `logging.conf` |
| Error handling | Broad `except Exception` → `{"success": false}` | ✅ `core/mcp_server.py:192-196` |
| Security | HTTP mode binds 0.0.0.0, `allow_origins=["*"]` + `allow_credentials=True`; `anthropic`, `pytest` are runtime deps; Dockerfile does not copy `logging.conf` (container cannot start), healthcheck hits non-existent `/health` with `curl` not installed in slim image | ✅ `transport/http.py:39,48`, `pyproject.toml:21-24`, `Dockerfile:23-25,36-37,43` |

## 9. Verdict
- Strengths: (1) thin registry/adapter pattern (`BaseIndicator.calculate(market_data, options)`) reused by MCP, REST and CLI; (2) delegates most math to TA-Lib (reference implementation); (3) logging kept off stdout by design.
- Weaknesses: (1) the running MCP server registers `**kwargs` tools with no real schema, and 3 of 18 tools are broken; (2) inconsistent output lengths/alignment and no timestamps; (3) no data layer, no CI, stale tests, broken Docker image, no LICENSE file.
- Gaps: MACD/ATR/ADX/Stoch/OBV/VWAP, candlesticks, any symbol/timeframe concept; the "150+ functions" are not exposed.
- Design ideas worth reusing (ideas only, not code):
  - One indicator registry consumed by several front-ends (MCP tools, REST, CLI) so results are identical everywhere.
  - Parallel float arrays as input are ~5–10× cheaper in tokens than a list of candle objects.
  - Return `metadata` with params and input/output point counts alongside values.
  - If wrapping a large library like TA-Lib, prefer one generic `compute(indicator, params)` tool with an enum + a `list_indicators` tool over 150 separate tools.
- Mistakes to avoid: generating tools from `**kwargs` (schema lost); mixing trimmed and NaN-padded outputs; returning series without timestamps; reading params and not passing them (MAVP); requiring a config file to boot; wildcard CORS with credentials on a 0.0.0.0 bind.

## Matrix row
```json
{"repo": "phuihock/mcp-talib", "license": "none (pyproject says MIT, no LICENSE file)", "lang": "Python", "mcp_sdk": "mcp[cli]>=1.0 (FastMCP v1; lock 1.21.2)", "transports": "stdio, streamable HTTP (+ non-MCP REST API)", "install": "source (uv sync) + native TA-Lib; Dockerfile broken",
 "providers": "none (inline float arrays)", "free_data": "no", "official_api": "no",
 "us_daily": "no", "us_intraday": "no", "india_daily": "no", "india_intraday": "no", "other_top10": "no",
 "etf_support": "no", "index_support": "no",
 "intervals": "n/a (no time axis)", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 18, "indicator_engine": "TA-Lib (15) + hand-written SMA/EMA/RSI", "provider_indicators": "no", "params_configurable": "yes", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "yes", "wma": "yes", "hma": "no", "vwma": "no", "dema_tema": "yes", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "no", "bollinger": "yes", "atr": "no", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 18, "output_style": "raw arrays (mixed trimmed / NaN-padded), no timestamps", "structured_output": "unknown", "resources": "no", "prompts": "no", "est_response_tokens": "~2k (SMA, 250 pts) to ~6k (BBANDS, 250 pts); unrounded floats",
 "tests": "yes", "indicator_value_tests": "yes", "ci": "no", "typing": "no", "caching": "no", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "no"}
```
