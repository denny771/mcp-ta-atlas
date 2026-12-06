# massive-com/mcp_massive

> Deep-dive notes. Analysis date: 2026-12-06. Commit reviewed: `1e161a8 2026-10-08`.
> Marks: ✅ verified in code (`path:line`) · 📄 README/docs only · ❌ absent · ❓ unknown.
> Read: `server.py`, `__init__.py`, technical and return functions in `functions.py`, allowlist and index loading in `index.py`, limits and SQL guard outline in `store.py`, parts of tests, CI, Dockerfile. Not read in full: `store.py`, `formatters.py`, option Greek maths.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/massive-com/mcp_massive | |
| License | MIT | `LICENSE` |
| Language | Python ≥3.12 | ✅ `pyproject.toml` |
| Stars / forks | 405 / 116 | GitHub API, 2026-12-05 |
| Last commit | 2026-10-08 | |
| Open issues / PRs; contributors | 9 / 8; 11 | |
| MCP SDK | `mcp>=1.27.0` (FastMCP) | ✅ `pyproject.toml`, `server.py:11` |
| Transports | stdio, SSE, streamable HTTP | ✅ `__init__.py` (`--transport`) |
| Install | `uv tool install`, Docker | 📄 README:81-91; ✅ `Dockerfile` |
| Remote hosting | Vendor-hosted at mcp.massive.com | 📄 README:24 |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers | Massive REST API only | ✅ `server.py` (`_base_url`) |
| Free/paid | API key required; free plan is end-of-day, 5 calls/min, 2 years | ✅ key; 📄 `_raw/providers.md` (web) |
| Official | Yes, first party | |
| US daily / intraday | Any aggregates endpoint; intraday depends on plan | ✅ `call_api`; plan limits 📄 |
| India, other top-10 | Not covered by the provider | ❌ (web, `_raw/providers.md`) |
| Native indicators | SMA, EMA, RSI, MACD endpoints under `/v1/indicators/` | 📄 `tests/fixtures/llms-full.txt` |
| Fallback | None | ❌ |
| Symbols | Passed straight through in the path | ✅ `server.py` `call_api` |
| Adjusted prices, corporate actions, timezones, calendars, currency | Left to the API; no handling in the server | ❓ |
| Caching | Endpoint index built once; results stored as in-memory tables only on request (1 h TTL, 50 tables, 50k rows) | ✅ `store.py:67-69` |
| Rate limits | 429 is labelled `[RATE_LIMIT]`; no retry or throttle | ✅ `server.py` `call_api` error branch |

## 3. Timeframes & MTF
Intervals are whatever the aggregates endpoint accepts (multiplier + timespan). No MTF tool, no resampling feature (SQL
could be written to do it), no unfinished-candle handling, no confluence. ❌

## 4. Indicators
- Local: `sma`, `ema` only (18 local functions in total, the rest option Greeks, returns, Sharpe, Sortino). ✅ `functions.py`
- SMA: rolling mean, NaN until the window is full. ✅ `functions.py:413-429`
- EMA: **seeded with the first value, no warm-up blanking**, carries the previous value through gaps. ✅ `functions.py:498-525`
- Any window and any column, so periods are configurable. ✅
- RSI, MACD: provider endpoints only; smoothing unknown. ❓
- No crosses, slope or distance features. ❌ History depth is whatever the model requests. ❓

## 5. Beyond indicators
No support/resistance, patterns, divergences, volume analysis, relative strength, scoring, screener, backtest, alerts or
charts as server features. ❌ Sharpe/Sortino are rolling functions. ✅

## 6. ETF-specific
ETF Global endpoints (constituents, profiles, analytics, fund flows, taxonomies) appear in the docs index used by the
tests. 📄 `tests/fixtures/llms-full.txt`. Plan requirements unknown. ❓

## 7. Tool design
- 3 tools, all `readOnlyHint`. ✅ `server.py:196,291,458`

| Tool | Purpose | Inputs |
|---|---|---|
| `search_endpoints` | find endpoints and local functions | query, scope, max_results, detail, market |
| `call_api` | fetch an allow-listed path; optionally store and post-process | path, params, store_as, apply, **api_key** |
| `query_data` | SQL over stored tables | sql, apply, max_cell_chars |

- Schemas: enums, bounds and descriptions; unknown arguments are rejected (`server.py` sets `extra="forbid"`). ✅
- Output: CSV text, response metadata stripped, 5-row preview when storing, next-page hint with the API key removed. ✅
- Response size: depends on the query; a full CSV is returned unless `store_as` is used. No default row cap below 50 MB. ✅
- Resources/prompts: none seen. Errors: category-tagged (`[AUTH]`, `[RATE_LIMIT]`, `[NOT_FOUND]` plus what to do). ✅

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests | Large suite incl. integration with a mock API; EMA/SMA and Greeks values asserted (EMA test asserts first-value seeding) | ✅ `tests/test_functions.py:760-815` |
| CI | lint + tests, plus e2e job | ✅ `.github/workflows/ci.yml` |
| Typing / structure / logging | typed; 6 modules; `logging` | ✅ |
| Security | Path-traversal and query-in-path checks, path-prefix allowlist, SELECT-only SQL authorizer. `api_key` can be passed **as a tool argument**, which puts it in the model transcript. The table store is one process-wide object, so over HTTP all clients would share it (read from code, not tested) | ✅ `server.py` `call_api`, `_get_store`; `store.py:159+` |

## 9. Verdict
- **Strengths:** three tools front the whole API; store-then-SQL keeps large data out of context; careful input guarding; actionable errors.
- **Weaknesses:** one paid-tier-oriented US provider; only SMA/EMA locally, EMA unseeded; the model must build every analysis itself.
- **Gaps:** MTF, all other indicators and MA types, India, sessions/calendars.
- **Ideas worth reusing (ideas only):** search → call → query; `store_as` handles for large series; rejecting unknown arguments; next-page hint with secrets stripped.
- **Mistakes to avoid:** API keys as tool arguments; seeding EMA from the first value; process-global state in a multi-client server.

## Matrix row
```json
{"repo": "massive-com/mcp_massive", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp>=1.27 (FastMCP)", "transports": "stdio, sse, streamable-http", "install": "uv tool install, Docker, vendor-hosted",
 "providers": "Massive (ex-Polygon) REST", "free_data": "yes", "official_api": "yes",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "no", "india_intraday": "no", "other_top10": "no",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "provider aggregates (multiplier+timespan)", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 4, "indicator_engine": "numpy SMA/EMA local; SMA/EMA/RSI/MACD provider endpoints", "provider_indicators": "readme", "params_configurable": "yes", "enough_history_long_ma": "unknown",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "readme", "rsi_wilder": "unknown", "macd": "readme", "bollinger": "no", "atr": "no", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "readme", "etf_expense_aum": "unknown", "etf_premium_discount": "unknown", "etf_overlap": "no",
 "tool_count": 3, "output_style": "CSV text / stored tables + SQL", "structured_output": "unknown", "resources": "no", "prompts": "no", "est_response_tokens": "query-dependent; unbounded CSV unless stored",
 "tests": "yes", "indicator_value_tests": "yes", "ci": "yes", "typing": "yes", "caching": "yes", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "unknown"}
```
