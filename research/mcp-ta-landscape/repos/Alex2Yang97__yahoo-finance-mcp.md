# Alex2Yang97/yahoo-finance-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `b9c1765 2026-09-19` (shallow clone in `_repos/Alex2Yang97__yahoo-finance-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: everything (`server.py` 556 lines, `tests/`, `pyproject.toml`, `Dockerfile`, `smithery.yaml`, `README.md`). Small, single-file **data-layer** server: a thin wrapper over `yfinance`. No indicators.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/Alex2Yang97/yahoo-finance-mcp | |
| License | MIT | `LICENSE`; tier_a_meta.json |
| Language | Python (requires `>=3.14.6`, unusually strict) | ✅ `pyproject.toml:10` |
| Stars / forks | 375 / 172 | (GitHub API, 2026-12-05) |
| Last commit | 2026-09-19 `b9c1765` "normalize US class-share tickers (BRK.B -> BRK-B)" | tier_a_meta.json |
| Open issues / open PRs | 5 / 7 | tier_a_meta.json |
| Contributors | 6 | tier_a_meta.json |
| MCP SDK + version | official `mcp[cli]>=2.1.0,<3` (locked 2.1.0); uses `from mcp.server import MCPServer` (the v2 name of FastMCP) | ✅ `pyproject.toml:12`, `server.py:7` |
| Transports | stdio only | ✅ `server.py:552` |
| Install method | `uvx --from git+…`, `uv run server.py`, Docker, Smithery (stdio) | ✅ `pyproject.toml` `[project.scripts]`, `Dockerfile:41`, `smithery.yaml`; 📄 `README.md:93` |
| Remote hosting support | ❌ no HTTP/SSE transport | ✅ `server.py:552` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | Yahoo Finance via `yfinance>=1.6.0,<2` (locked 1.6.0), pandas 3.0.5 | ✅ `pyproject.toml:13`, `uv.lock` |
| Free or paid; free-tier limits | Free, no key. Yahoo's unpublished limits apply | ✅ (no key handling anywhere in `server.py`) |
| Official API or unofficial scraping (ToS risk) | Unofficial (yfinance scrapes Yahoo endpoints); ToS risk not mentioned | ✅ / README silent |
| US daily / intraday | Yes: `period` + `interval` passed straight to `Ticker.history` | ✅ `server.py:118-120` |
| India (NSE/BSE) daily / intraday | Works only if the caller supplies the Yahoo suffix (`RELIANCE.NS`, `500325.BO`, `^NSEI`); passed through unchanged | ✅ `server.py:56-59` (regex only matches alpha root + 1 letter) |
| Other top-10 markets | Same: any Yahoo symbol (`7203.T`, `0700.HK`, `2330.TW`, `005930.KS`, `SHOP.TO`, `600519.SS`, `MC.PA`) is passed through | ✅ `server.py:41-43` comment + regex |
| Provider returns indicators natively? | No (Yahoo chart endpoint has none) | ❌ |
| Fallback between providers | None | ❌ |
| Symbol handling | `normalize_ticker`: only converts US class shares `BRK.B`/`BRK/B` → `BRK-B` (class letters A/B only). No suffix inference (bare `RELIANCE` silently hits a different/no Yahoo symbol), no uppercase, no search-to-resolve tool | ✅ `server.py:44-59`. No test covers it (grep for `normalize` in `tests/` = 0 hits) |
| Adjusted vs unadjusted prices; corporate actions | No `auto_adjust`/`back_adjust`/`repair` parameter exposed → yfinance defaults apply. Tool description promises an `Adj Close` column (`server.py:71,86`), but with yfinance's default `auto_adjust=True` there is normally no such column (library default, not verifiable read-only here); test only asserts OHLCV (`tests/test_yfinance_integration.py:40-43`). Dividends/splits via separate `get_stock_actions` | ✅ `server.py:120`, `server.py:198-216`; ❓ exact column set under yfinance 1.6.0 |
| Timezones; sessions; holiday calendars | No tz handling. Index serialized with `DataFrame.to_json(orient="records", date_format="iso")`; no exchange-tz field returned. pandas may emit tz-aware timestamps as UTC `Z` — if so, NSE/TSE **daily** bars (local midnight) would show the previous calendar date (e.g. `…T18:30:00.000Z`). Needs hands-on check with pandas 3.0.5. No `prepost` param; no holiday calendar | ✅ `server.py:121-122`; ❓ pandas output format |
| Currency handling | Not in price output; only inside `get_stock_info` raw `info` dict | ✅ `server.py:149` |
| Caching | None in server code (yfinance's own internal caches only) | ❌ (grep `cache` in `server.py` = 0) |
| Rate-limit handling / retries | None: no retry, backoff or 429 classification; any exception is stringified | ❌ `server.py:124-126` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | Free-text string; doc lists `1m,2m,5m,15m,30m,60m,90m,1h,1d,5d,1wk,1mo,3mo`. No enum/validation | ✅ `server.py:94-97`, `server.py:101` (`interval: str`) |
| Intraday history depth | Docstring says "Intraday data cannot extend last 60 days" — wrong in both directions vs Yahoo (1m ≈ 7 days per request / ~30 days back; 60m/1h ≈ 730 days). No `start`/`end` params although the doc says "Either Use period parameter or use start and end" | ✅ `server.py:92,96,101` |
| Multi-timeframe in one call? | No | ❌ |
| Higher TFs fetched natively or resampled? | Native Yahoo intervals (`1wk`, `1mo`, `3mo`) | ✅ `server.py:120` |
| Timeframe alignment method | N/A | ❌ |
| Current unfinished candle treatment | Not handled/flagged; whatever yfinance returns (live partial bar during session) is passed through | ❌ |
| Lookahead-bias risk | N/A (no derived calc) | — |
| MTF summary / confluence output | None | ❌ |

## 4. Indicators
Pure data-layer server: **no indicators of any kind** (grep for `rsi|ema|sma|macd|rolling|ewm` in `server.py` = 0). All indicator / MA / correctness items: ❌ N/A.
- Enough history for long MAs: the caller must pick `period`; default `1mo` (`server.py:101`) is far too short for SMA200. `period="max"` returns the full history uncapped (see §7 size).
- NaN handling: price output relies on pandas `to_json` (NaN → `null`); `get_financial_statement` converts NaN → `None` explicitly (`server.py:270`).

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | — | ❌ |
| Candlestick patterns | — | ❌ |
| Chart patterns | — | ❌ |
| Divergences | — | ❌ |
| Volume analysis (VWAP, OBV, volume profile) | Raw volume only | ❌ |
| Relative strength vs index/sector | — | ❌ |
| Signal scoring / composite rating | — | ❌ |
| Screener | — | ❌ |
| Backtesting | — | ❌ |
| Alerts | — | ❌ |
| Chart images | — | ❌ |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | Not exposed (`funds_data` not used). `get_holder_info(mutualfund_holders)` is *who holds the stock*, not ETF holdings | ❌ `server.py:291-309` |
| Expense ratio | Only if present in raw `info` dict | ❓ `server.py:149` |
| AUM | Only if present in raw `info` dict (`totalAssets`) | ❓ |
| NAV vs price (premium/discount) | — | ❌ |
| Tracking error | — | ❌ |
| Sector/country exposure | — | ❌ |
| ETF overlap | — | ❌ |

## 7. LLM / MCP tool design
- Tool count: **9** (verified: 9 `@yfinance_server.tool` decorators; protocol test asserts exactly these, `tests/test_mcp_protocol_compatibility.py:11-49`).

| Tool | Purpose | Inputs |
|---|---|---|
| `get_historical_stock_prices` | OHLCV (+Dividends, Stock Splits) | `ticker: str`, `period: str="1mo"`, `interval: str="1d"` (`server.py:84-126`) |
| `get_stock_info` | full yfinance `info` dict | `ticker` (`server.py:129-152`) |
| `get_yahoo_finance_news` | news titles/summaries/URLs (STORY only) | `ticker` (`server.py:155-195`) |
| `get_stock_actions` | dividends + splits history | `ticker` (`server.py:198-216`) |
| `get_financial_statement` | income/balance/cashflow, annual/quarterly | `ticker`, `financial_type: str` (6 values in doc) (`server.py:219-277`) |
| `get_holder_info` | major/institutional/MF holders, insider data | `ticker`, `holder_type: str` (6 values) (`server.py:280-312`) |
| `get_option_expiration_dates` | expiries | `ticker` (`server.py:315-336`) |
| `get_option_chain` | calls or puts for one expiry | `ticker`, `expiration_date`, `option_type`, `strike_window_pct: float?`, `fields: list[str]?` (`server.py:422-502`) |
| `get_recommendations` | ratings or latest up/downgrade per firm | `ticker`, `recommendation_type: str`, `months_back: int=12` (`server.py:505-546`) |

- Schema quality: weak. Enums exist in Python (`FinancialType`, `HolderType`, `RecommendationType`, `server.py:11-31`) but params are typed `str`, so the JSON schema has no `enum`; `period`/`interval` are free strings; descriptions are docstring-style "Args:" blocks duplicated in the decorator and the function. Server `instructions` block repeats tool list (`server.py:65-80`).
- Output format: raw JSON strings (pandas `to_json(orient="records")`), news as plain text. No summary/interpretation.
- Typical response size (method: one daily row = `{"Date":"…","Open":…,"High":…,"Low":…,"Close":…,"Volume":…,"Dividends":0.0,"Stock Splits":0.0}` ≈ 150 chars with pandas' 10-digit float precision ≈ 55 tokens): `1mo/1d` ≈ 21 rows ≈ 1.2k tokens; `1y/1d` ≈ 252 rows ≈ 14k; `5d/1m` ≈ 1,950 rows ≈ 100k; `max/1d` for AAPL ≈ 11k rows ≈ 600k tokens — **no row cap, no truncation flag**. `get_stock_info` dumps the whole `info` dict (≈150+ keys, est. 3–6k tokens).
- Good idea in this repo: `get_option_chain` has payload controls — `strike_window_pct` (±% around spot) and `fields` projection with deliberate "all-or-nothing" semantics: a typo returns the full chain rather than silently omitting a requested column (`server.py:396-419`, rationale in docstring `server.py:399-407`). The same principle (fail wide, never silently drop a requested field) suits indicator selection in a TA server.
- MCP resources / prompts / structured output: none (no `outputSchema`, no `structuredContent`).
- Error messages useful to an LLM?: partially. Invalid enum values list the valid ones (`server.py:248,309,543`); invalid expiry points to `get_option_expiration_dates` (`server.py:486`). But errors are returned as normal text (no `isError`), and the history tool has **no empty-data check** (`server.py:120-123`) — a bad symbol, missing suffix or impossible period/interval combo comes back as `[]` with no explanation (yfinance swallows history errors into an empty frame by default; the narumiruna repo documents this behaviour in `docs/plans/archived/2026-07-07_price-history-raise-errors-plan.md`).

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | Live-network integration tests against AAPL (no mocks/fixtures) + one stdio protocol test that checks tool names/schemas. No indicator tests (none exist). No test for `normalize_ticker` | ✅ `tests/test_yfinance_integration.py`, `tests/test_mcp_protocol_compatibility.py` |
| CI | None (no `.github/`) | ❌ |
| Typing | Type hints present; strict mypy config declared but mypy is not a dev dependency and there is no CI to run it | ✅ `pyproject.toml:58` |
| Structure | Single file `server.py` | ✅ |
| Docs | README (EN + ZH) with tool table and Claude Desktop config | 📄 |
| Logging | `print()` to **stdout** in a stdio server (`server.py:125` and every error path, plus `server.py:551` "Starting…"). stdout is the JSON-RPC channel; with buffering the text may surface late, and with `PYTHONUNBUFFERED=1` (set in `Dockerfile:37`) it is written immediately → non-JSON lines in the protocol stream | ✅ |
| Error handling | Blanket `try/except Exception` → `"Error: …"` string | ✅ `server.py:124-126` etc. |
| Security (API keys, secrets, deps, exposure) | No keys needed; no secrets in repo; stdio only, so no network exposure | ✅ |

## 9. Verdict
- Strengths: (1) zero-config, no API key, global symbols work via Yahoo suffixes; (2) tiny and readable — easy to understand the minimal yfinance surface; (3) thoughtful payload controls on option chains (`strike_window_pct`, all-or-nothing `fields`).
- Weaknesses: (1) price tool is a raw pass-through with no row cap, no validation of `period`/`interval`, and silent `[]` on failure; (2) misleading tool description (`Adj Close`, non-existent `start/end`, wrong intraday limits); (3) `print()` to stdout in a stdio server, no retries/caching, no CI.
- Gaps: no indicators, no MTF, no tz/currency metadata, no symbol resolution for India (`.NS`/`.BO`) or search tool, no ETF holdings.
- Design ideas worth reusing (ideas only): payload projection with "fail wide" semantics; spot-relative windowing to shrink big tables; normalizing common symbol typos (`BRK.B` → `BRK-B`) before calling the provider — extend to India (`RELIANCE` → `RELIANCE.NS`) and index aliases.
- Mistakes to avoid: returning `[]` when the provider failed; describing parameters that do not exist; free-text `interval` with no enum; unbounded `period="max"` responses; writing logs to stdout under stdio; not returning the exchange timezone / currency / adjustment mode alongside bars.

## Matrix row
```json
{"repo": "Alex2Yang97/yahoo-finance-mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp>=2.1.0,<3 (MCPServer)", "transports": "stdio", "install": "uvx (git) / uv run / Docker / Smithery",
 "providers": "Yahoo via yfinance 1.6", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "1m,2m,5m,15m,30m,60m,90m,1h,1d,5d,1wk,1mo,3mo (free string, no validation)", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 0, "indicator_engine": "none", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "no",
 "sma": "no", "ema": "no", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "no", "rsi_wilder": "no", "macd": "no", "bollinger": "no", "atr": "no", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "unknown", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 9, "output_style": "raw JSON strings (pandas to_json records)", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "~55 tok/daily row; 1mo/1d ~1.2k, 1y/1d ~14k, max uncapped (~600k AAPL)",
 "tests": "yes", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "no", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "yes", "adjusted_prices": "unknown"}
```
