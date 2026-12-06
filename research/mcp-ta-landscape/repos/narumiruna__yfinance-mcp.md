# narumiruna/yfinance-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `bda8bba 2026-12-01` (shallow clone in `_repos/narumiruna__yfinance-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: all of `src/yfmcp/` (`server.py` 1,951 lines, `chart.py`, `types.py`, `utils.py`, `screener.py` header), CI workflows, `pyproject.toml`, `Dockerfile`, `server.json`, the archived design plans, and the price-history / chart tests. Skimmed (names only) the remaining 2,187-line unit test file. **Data-layer server** wrapping `yfinance`, with matplotlib chart images; the only computed "indicators" are a VWAP overlay and a volume profile drawn into images.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/narumiruna/yfinance-mcp (PyPI `yfmcp`) | `server.json` |
| License | MIT | `LICENSE`; tier_a_meta.json |
| Language | Python ≥3.12 | ✅ `pyproject.toml` (`requires-python`) |
| Stars / forks | 213 / 69 | (GitHub API, 2026-12-05) |
| Last commit | 2026-12-01 `bda8bba` (dependabot merge); version 0.14.1 | tier_a_meta.json; `pyproject.toml` |
| Open issues / open PRs | 0 / 1 | tier_a_meta.json |
| Contributors | 9 | tier_a_meta.json |
| MCP SDK + version | official `mcp>=1.30.0,<2` (locked 1.30.0), `mcp.server.fastmcp.FastMCP` | ✅ `pyproject.toml:17`, `src/yfmcp/server.py:11,36` |
| Transports | stdio only (`mcp.run()` default) | ✅ `src/yfmcp/server.py:1950-1951`; `server.json` transport `stdio` |
| Install method | `uvx yfmcp@latest`, Docker image `narumi/yfinance-mcp`, source (`uv run yfmcp`); MCP-registry manifest | ✅ `Dockerfile`, `.github/workflows/docker.yml`, `server.json`; 📄 README "Usage" |
| Remote hosting support | ❌ no HTTP/SSE | ✅ `src/yfmcp/server.py:1951` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | Yahoo via `yfinance>=1.8.0` (locked 1.8.0, uses `curl-cffi` 0.17), pandas 3.0.2, matplotlib, tabulate | ✅ `pyproject.toml:16-20`, `uv.lock` |
| Free or paid; free-tier limits | Free, no key | ✅ (no key handling) |
| Official API or unofficial scraping (ToS risk) | Unofficial (yfinance); not discussed | ✅ / README silent |
| US daily / intraday | Yes via `Ticker.history(period, interval, prepost, rounding=True, raise_errors=True)` | ✅ `src/yfmcp/server.py:1448-1457` |
| India (NSE/BSE) daily / intraday | Pass-through of Yahoo symbols (`RELIANCE.NS`, `^NSEI`); `yfinance_search` lets the LLM resolve names → symbols | ✅ `src/yfmcp/server.py:1449`, `server.py:821-888` |
| Other top-10 markets | Same pass-through; `screen_gappers` has a `region` param (default `us`) | ✅ `src/yfmcp/server.py:1034-1037` |
| Provider returns indicators natively? | No | ❌ |
| Fallback between providers | None | ❌ |
| Symbol handling | No normalization in price tool. Only `yfinance_get_ticker_news` validates the charset `[A-Za-z0-9.\-^=&_]+` (keeps `.NS`, `^NSEI`, `=X`) | ✅ `src/yfmcp/server.py:792`; ❌ elsewhere |
| Adjusted vs unadjusted prices; corporate actions | No `auto_adjust` param → yfinance default; docstring lists `Dividends` / `Stock Splits` columns in the table | ✅ `src/yfmcp/server.py:1435-1436,1450-1457`; ❓ adjustment mode (library default, not verifiable read-only) |
| Timezones; sessions; holiday calendars | DataFrame rendered with `to_markdown()`, so the tz-aware index prints with its UTC offset (e.g. `… 00:00:00+05:30` for NSE) — exchange-local and unambiguous. `prepost` flag for extended hours. No holiday calendar. **But** `yfinance_get_ticker_info` converts epoch fields with `datetime.fromtimestamp(value)` → host-local naive time, no tz label | ✅ `src/yfmcp/server.py:1475`, `server.py:1421-1424`, `server.py:438-440` |
| Currency handling | Not in price output; only in `ticker_info` | ✅ |
| Caching | None | ❌ (grep `cache` in `src/` = 0) |
| Rate-limit handling / retries | **Classification only, no retry/backoff** (explicit non-goal in `docs/plans/archived/2026-07-07_price-history-raise-errors-plan.md`). `YFRateLimitError`, `ConnectionError`, `TimeoutError`, `OSError` → `NETWORK_ERROR` "Try again later"; `YFPricesMissingError` classified by `debug_info` text (429 / "Too Many Requests" → `NETWORK_ERROR`; "possibly delisted"/"no data found" → `NO_DATA`; other Yahoo status → `API_ERROR`) | ✅ `src/yfmcp/server.py:39-44,77-83,131-183,1458-1469` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | `Literal` enum: `1m,2m,5m,15m,30m,60m,90m,1h,1d,5d,1wk,1mo,3mo`; period enum `1d…max, ytd` | ✅ `src/yfmcp/types.py:44-73` |
| Intraday history depth | Only `period` (no `start`/`end`). Description: "'1m' interval only works with '1d'/'5d' period" — roughly right for 1m (Yahoo ≈ 7 days/request) but silent on 60-day (2m–90m) and 730-day (1h) limits; violations come back as a structured `NO_DATA` with a hint | ✅ `src/yfmcp/server.py:1403-1406,1445-1446,99-113` |
| Multi-timeframe in one call? | No | ❌ |
| Higher TFs fetched natively or resampled? | Native Yahoo intervals | ✅ |
| Timeframe alignment method | N/A | ❌ |
| Current unfinished candle treatment | Not flagged; live partial bar passed through | ❌ |
| Lookahead-bias risk | N/A | — |
| MTF summary / confluence output | None | ❌ |

## 4. Indicators
- Full list: **VWAP** (chart overlay only) and **volume profile** (chart panel only); neither is returned as numbers. No MAs, RSI, MACD, etc. (grep `rsi|ema|sma|macd|rolling|ewm` in `src/` = 0).
  - VWAP → no params → `chart_type="vwap"` → local, hand-written: typical price `(H+L+C)/3`, `cumsum(TP·V)/cumsum(V)` from the **first bar of the fetched window**, zero cumulative volume → NaN (`src/yfmcp/chart.py:210-218`). Not session-anchored: on `5d/5m` it runs across 5 sessions instead of resetting each day; on daily bars it is an anchored VWAP from the period start. The label "VWAP" without that caveat is misleading.
  - Volume profile → 50 bins (constant, not exposed) → `chart_type="volume_profile"` → each bar's volume is split evenly over bins whose **centers** fall inside [Low, High] (`src/yfmcp/chart.py:39-69`). A bar narrower than one bin that contains no bin center contributes **zero** volume (silently dropped); no allocation by typical price.
- Moving averages / crossovers / slope / distance: ❌.
- Correctness (EMA seeding, RSI, ATR, warm-up): ❌ N/A. Enough history for long MAs: default period `1mo` (`server.py:1398`); caller must choose.
- NaN handling: JSON tools use `_normalize_json_value` (non-finite → `null`) and `astype(object).where(notna, None)` (`src/yfmcp/server.py:191-199,220`). Price history is markdown, so NaN prints as `nan`.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | — | ❌ |
| Candlestick patterns | — (candles are only drawn) | ❌ |
| Chart patterns | — | ❌ |
| Divergences | — | ❌ |
| Volume analysis (VWAP, OBV, volume profile) | VWAP + volume profile, image-only (see §4); no OBV | ✅ `src/yfmcp/chart.py:39-69,210-218` |
| Relative strength vs index/sector | — | ❌ |
| Signal scoring / composite rating | — | ❌ |
| Screener | `yfinance_screen` (predefined keys or JSON query tree → `EquityQuery/FundQuery/ETFQuery`, operator whitelist) and `yfinance_screen_gappers` (preset: %chg ≥3, price ≥5, vol ≥500k, mcap ≥2B) | ✅ `src/yfmcp/server.py:891-1088`, `src/yfmcp/screener.py:13-27` |
| Backtesting | — | ❌ |
| Alerts | — | ❌ |
| Chart images | Candlestick+volume, VWAP, volume profile; matplotlib Agg → base64 **WebP** `ImageContent`, 18×10 in @150 dpi | ✅ `src/yfmcp/chart.py:122-237` |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | `yfinance_get_fund_data` sections `top_holdings`, `equity_holdings`, `bond_holdings`, `asset_classes`, `bond_ratings`; `max_rows` cap + `_metadata` | ✅ `src/yfmcp/server.py:56-66,607-684` |
| Expense ratio | Via `fund_operations` section (field content defined by yfinance) | ✅ `src/yfmcp/server.py:59`; ❓ exact fields |
| AUM | Via `fund_operations` / `fund_overview` (yfinance-defined) | ❓ |
| NAV vs price (premium/discount) | — | ❌ |
| Tracking error | — | ❌ |
| Sector/country exposure | Sector: `sector_weightings`. Country: ❌ | ✅ `src/yfmcp/server.py:65` |
| ETF overlap | — | ❌ |

## 7. LLM / MCP tool design
- Tool count: **15** (`@mcp.tool` decorators). Note `AGENTS.md` lists 14 (omits `yfinance_screen_gappers`) — docs drift.

| Tool | Purpose | Inputs |
|---|---|---|
| `yfinance_get_ticker_info` | full `info` dict, epoch→string | `symbol` (`server.py:384-444`) |
| `yfinance_get_analyst_price_targets` | current/low/high/mean/median | `symbol` (`server.py:447-505`) |
| `yfinance_get_analyst_estimates` | EPS/revenue estimates, trends, revisions | `symbol`, `sections?: list[str]`, `max_rows=12` (`server.py:508-604`) |
| `yfinance_get_fund_data` | ETF/MF look-through | `symbol`, `sections?`, `max_rows=25` (`server.py:607-684`) |
| `yfinance_get_upgrades_downgrades` | analyst actions newest first | `symbol`, `max_rows=25` (`server.py:687-762`) |
| `yfinance_get_ticker_news` | raw news JSON | `symbol` (`server.py:765-818`) |
| `yfinance_search` | symbol/news search | `query`, `search_type: all/quotes/news` (`server.py:821-888`) |
| `yfinance_screen` | Yahoo screener | `query: str|dict`, `query_type`, `offset`, `size≤250`, `count≤250`, `sort_field`, `sort_asc`, `user_id`, `user_id_type` (`server.py:891-1005`) |
| `yfinance_screen_gappers` | preset gap screener | `min_percent_change=3`, `min_price=5`, `min_volume=500k`, `min_market_cap=2B`, `region="us"`, `size=50`, `offset`, `sort_asc` (`server.py:1008-1088`) |
| `yfinance_get_top` | sector top ETFs/MFs/companies/growth/performers | `sector` enum (11), `top_type` enum, `top_n 1..100` (`server.py:1304-1376`) |
| `yfinance_get_price_history` | OHLCV markdown table or chart image | `symbol`, `period` enum, `interval` enum, `chart_type?` enum, `prepost=false` (`server.py:1379-1477`) |
| `yfinance_get_financials` | curated IS/BS/CF fields | `symbol`, `frequency: annual/quarterly/ttm` (free `str`) (`server.py:1480-1563`) |
| `yfinance_get_option_chain` | calls/puts | `symbol`, `expiration_date?`, `option_type: calls/puts/all` (`server.py:1651-1757`) |
| `yfinance_get_option_dates` | expiries | `symbol` (`server.py:1760-1797`) |
| `yfinance_get_holders` | 6 holder sections | `symbol`, `max_rows=10` (`server.py:1832-1947`) |

- Schema quality: good. `Annotated[..., Field(description=…, ge/le)]`, `Literal` enums for period/interval/chart_type/sector/top_type/search_type (`src/yfmcp/types.py`), `ToolAnnotations(readOnlyHint, idempotentHint, openWorldHint)` on every tool, `yfinance_` name prefix. Weak spots: `frequency` is a free `str` validated at runtime (`server.py:1491-1527`); `screen.query` is an untyped dict tree.
- Output format: JSON (`json.dumps(ensure_ascii=False, default=str)`, compact) for most tools (`src/yfmcp/utils.py:6-7`); **markdown table** for price history (`server.py:1475`); WebP image for charts.
- Typical response size (method: tabulate pipe row `| 2025-01-02 00:00:00-05:00 | 243.85 | 244.18 | 241.89 | 243.26 | 55740700 | 0 | 0 |` ≈ 85 chars ≈ 35–40 tokens; `rounding=True` keeps ~2 decimals): `1mo/1d` ≈ 0.8k tokens; `1y/1d` ≈ 10k; `5d/1m` ≈ 1,950 rows ≈ 75k; `max/1d` AAPL ≈ 11k rows ≈ 420k — **no row cap on price history** even though other tools have `max_rows` + `_metadata.truncated`. Chart: 2700×1500 px WebP, which clients downscale (≈1.6–1.8k image tokens at ≤1568 px long edge). `yfinance_get_option_chain` with no `expiration_date` fetches **every** expiry (`server.py:1734`) — easily 100k+ tokens.
- MCP resources / prompts / structured output: none (returns `str`; no `outputSchema`/`structuredContent`).
- Error messages useful to an LLM?: **best of the three repos.** Uniform `{"error", "error_code", "details"}` with codes `INVALID_SYMBOL|NO_DATA|API_ERROR|INVALID_PARAMS|NETWORK_ERROR|UNKNOWN_ERROR` (`src/yfmcp/types.py:4-11`, `src/yfmcp/utils.py:10-24`); messages contain next actions ("use the 'yfinance_search' tool", "Valid dates: …", "Try a longer period or daily interval"). `raise_errors=True` stops yfinance from turning SSL/429/crumb failures into a misleading empty frame (`server.py:1456`; rationale in the plan doc). The rate-limit classifier reads `debug_info`/`rationale` rather than `str(exc)` so a ticker containing "rate" does not trigger it (`server.py:172`, `MEMORY.md`). Caveat: errors are returned as normal text, not `isError: true`.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | Large mocked unit suite (`tests/test_server_unit.py`, 2,187 lines: error classification, call args such as `raise_errors=True`) + stdio smoke tests (`tests/test_server.py:14-15` spawns `yfmcp`) + chart tests that only check a valid WebP was produced — **VWAP / volume-profile values are not asserted** (`tests/test_chart.py:31-98`) | ✅ |
| CI | GitHub Actions: ruff, `ty` type check, pytest on 3.12; Docker build; PyPI publish; release/bump | ✅ `.github/workflows/python.yml` |
| Typing | Full hints, `py.typed`, `ty` in CI | ✅ |
| Structure | `server.py` (tools + error classification), `chart.py`, `screener.py`, `types.py`, `utils.py` | ✅ |
| Docs | Detailed README per tool; archived design plans with verification records | 📄 / ✅ `docs/plans/archived/` |
| Logging | loguru (stderr by default); FastMCP `log_level="ERROR"`; nothing written to stdout | ✅ `src/yfmcp/server.py:10,36` |
| Error handling | Per-exception classification; every blocking yfinance call wrapped in `asyncio.to_thread` — except `generate_chart`, which runs matplotlib on the event loop (`server.py:1477`) | ✅ |
| Security (API keys, secrets, deps, exposure) | No keys; stdio only; screener operator whitelist (`src/yfmcp/screener.py:13-14`); news symbol regex | ✅ |

## 9. Verdict
- Strengths: (1) excellent error taxonomy (structured codes, actionable hints, `raise_errors=True` so "fetch failed" ≠ "no data"); (2) strong schemas (Literal enums, bounds, `readOnlyHint` annotations, consistent prefix) plus `max_rows` + `_metadata.truncated` on tabular tools; (3) CI, typing, mocked tests, ETF look-through and a screener.
- Weaknesses: (1) price history has no row cap or truncation metadata, and the markdown output is harder to parse than JSON; (2) "VWAP" is a window-cumulative anchored VWAP, not session VWAP, and the volume profile can drop narrow bars — neither is tested for values; (3) no retries/caching, no symbol normalization, `ticker_info` timestamps in host-local time.
- Gaps: no indicators/MAs, no MTF, no unfinished-candle flag, no currency/adjustment metadata in bars, no country exposure / premium-discount for ETFs.
- Design ideas worth reusing (ideas only): error envelope `{error, error_code, details}` with retryable vs no-data vs bad-params split; classify provider errors from structured debug fields rather than message text containing the ticker; `max_rows` + `{total_rows, returned_rows, truncated}` metadata on every list; `Literal` enums for period/interval; tool annotations; tz-offset-bearing timestamps; optional chart-image mode as a separate output style.
- Mistakes to avoid: computing indicators only inside images (LLM cannot read values back reliably); labelling a window-anchored VWAP as "VWAP"; leaving the highest-volume tool (price history, option chain with all expiries) uncapped while capping the small ones; converting epochs with host-local `fromtimestamp`.

## Matrix row
```json
{"repo": "narumiruna/yfinance-mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp>=1.30,<2 (FastMCP)", "transports": "stdio", "install": "uvx yfmcp / Docker / source",
 "providers": "Yahoo via yfinance 1.8", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "1m,2m,5m,15m,30m,60m,90m,1h,1d,5d,1wk,1mo,3mo (Literal enum)", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 1, "indicator_engine": "hand-written pandas/numpy, chart-only (VWAP overlay, volume profile)", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "no",
 "sma": "no", "ema": "no", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "no", "rsi_wilder": "no", "macd": "no", "bollinger": "no", "atr": "no", "vwap": "yes", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "yes", "relative_strength": "no", "signal_scoring": "no", "screener": "yes", "backtesting": "no", "alerts": "no", "chart_images": "yes",
 "etf_holdings": "yes", "etf_expense_aum": "yes", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 15, "output_style": "JSON (most tools), markdown table (price history), WebP image (charts)", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "~35-40 tok/daily row markdown; 1mo/1d ~0.8k, 1y/1d ~10k, max uncapped (~420k AAPL); chart ~1.7k image tokens",
 "tests": "yes", "indicator_value_tests": "no", "ci": "yes", "typing": "yes", "caching": "no", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "unknown"}
```
Note on `rate_limit_handling: "yes"`: detection and a structured retry-later error only; no automatic retry/backoff.
