# wshobson/maverick-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `3c97ada 2026-11-06` (shallow clone in `_repos/wshobson__maverick-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

**Scope read:** entry point (`maverick/server/*`), every `tools*.py`, all of `market_data/`, `technical/`, `screening/`, `platform/config.py`, `platform/cache.py`, outline of `platform/http.py`, portfolio risk/analysis parts that compute numbers, backtesting `tools*`, `engine.py` (simulation call), `strategies/signals.py` (first strategies), indicator golden tests, CI, Docker, server.json, eval failure-mode docs. **Not read:** research agents/providers internals (LangGraph/Exa), ML strategy classes (`backtesting/strategies/ml/*`), journal/ledger/watchlist persistence internals, `platform/db.py`/`serde.py` beyond commit semantics, most of the ~36k lines of tests and the e2e harness. Package code is ~22.5k lines; the "58k" includes tests.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/wshobson/maverick-mcp | |
| License | MIT | `LICENSE`, tier_a_meta.json |
| Language | Python ≥3.12 | `pyproject.toml` |
| Stars / forks | 738 / 173 | (GitHub API, 2026-12-05) |
| Last commit | 2026-11-06 `3c97ada` (dependabot pytest bump) | git log |
| Open issues / open PRs | 1 / 10 | tier_a_meta.json |
| Contributors | 18 | tier_a_meta.json |
| MCP SDK + version | `fastmcp>=4.0.3` (no direct `mcp` pin) | ✅ `pyproject.toml` deps; `maverick/server/assembly.py:68` |
| Transports | stdio (default) and streamable HTTP (`--transport http`, default 127.0.0.1:8003, `/mcp`) | ✅ `maverick/server/app.py:51`, `:91`, `:93`, `:11` |
| Install method | `uv sync` + `uv run maverick-mcp`; `uvx --from git+…@v1.2.1`; Docker (`ghcr.io/wshobson/maverick-mcp:1.2.1`). PyPI name is NOT theirs (see Security) | ✅ `pyproject.toml` `[project.scripts]`; 📄 README:49-80 |
| Remote hosting support | HTTP transport exists, but no auth at all; Dockerfile binds 0.0.0.0 | ✅ `Dockerfile:70`; 📄 README "server has no authentication" |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | yfinance only for OHLCV/quotes/fundamentals; finvizfinance scrape for top movers (fallback: yfinance over a fixed 15-symbol list). Research extra: Exa/SearXNG + BYOK LLM | ✅ `maverick/market_data/fetchers.py:28-54`, `:263-306`, `:309-351` |
| Free or paid; free-tier limits | Free, no key for core tools; Yahoo's undocumented limits apply | ✅ no key read in core path (`platform/config.py` reads only DB/Redis/cache/http/log env) |
| Official API or unofficial scraping (ToS risk) | Unofficial (yfinance = Yahoo scraping; finviz HTML scraping) | ✅ `fetchers.py:31-33`, `:269-273` |
| US daily / intraday | Daily ✅ (NYSE calendar). Intraday ❌: fetcher accepts `interval` but service never passes it, no tool exposes it | ✅ `market_data/service.py:343-345`; `fetchers.py:136-139` |
| India (NSE/BSE) daily / intraday | ❌ `.NS`/`.BO` not in calendar map → raises "Unsupported daily-history calendar" before fetching. Quote/fundamentals still pass through to Yahoo | ✅ `market_data/service.py:44-67` |
| Other top-10 markets | Partial: Japan `.T`, Hong Kong `.HK`, Canada `.TO` (+ `.L`, `.AX`, `.DE`). China `.SS/.SZ`, Euronext `.PA/.AS`, Taiwan `.TW`, Korea `.KS` rejected. Non-US indices with no suffix (`^NSEI`, `^N225`) fall back to the NYSE calendar; by code reading they would then fail `_validate_history` (sessions mismatch) with a misleading "Incomplete price history refresh" error | ✅ `market_data/service.py:44-67`, `:253-292` |
| Provider returns indicators natively? | No; all computed locally | ✅ `technical/indicators.py` |
| Fallback between providers | OHLCV: none. Movers only: finviz → yfinance fixed list | ✅ `fetchers.py:193-198` |
| Symbol handling | Upper-cases; `BRK.B` retried as `BRK-B` when first fetch is empty; exchange suffix picks trading calendar; no exchange/ISIN/name resolution | ✅ `fetchers.py:20`, `:66-70`, `:136-143`; `market_data/service.py:316` |
| Adjusted vs unadjusted prices; corporate actions | Adjusted (yfinance `history()` default). Smart part: on every refresh it re-downloads the full stored∪requested range so old and new bars share one adjustment basis (upsert overwrites) | ✅ `market_data/service.py:309-315`, `:244-249`; `market_data/data.py:186-198`; 📄 `docs/runbooks/database-setup.md:147-153` |
| Timezones; sessions; holiday calendars | `pandas_market_calendars` per exchange; tz stripped to exchange-local date; "today" taken in calendar tz; strict validation that returned dates ⊆ calendar sessions and no completed session missing | ✅ `fetchers.py:57-63`; `market_data/service.py:213-226`, `:253-292`, `:323` |
| Currency handling | ❌ none: no currency field in Quote/Fundamentals; prices stored as-is | ✅ `market_data/types.py:26-99` |
| Caching | (a) OHLCV persisted in SQL (`md_price_bars`, SQLite default / Postgres), refreshed when >24h old, when range expands, or when the range includes today's session. (b) Quotes (60s TTL) and market overview (300s) in tiered cache: memory → Redis (if `REDIS_HOST`) else SQLite file. Cache-tier errors degrade to misses | ✅ `market_data/service.py:232-250`, `:370-382`; `market_data/config.py:34-39`; `platform/cache.py:343-385`, `:390-405` |
| Rate-limit handling / retries | yfinance: circuit breaker (5 failures, 60s) + 2 immediate retries, **no backoff, no throttle** (token-bucket RateLimiter exists but is only used by SearXNG). Screening/portfolio fetches bounded by semaphore(4) | ✅ `fetchers.py:14`, `:119-134`; `platform/config.py:131-135`; `screening/service.py:41`, `:193` |

Caveat on caching: on any trading day the requested range contains "today", so `_prepare_history` refreshes on **every** call (refreshed_at is left `None` while today is a session), re-downloading the whole stored range per symbol per call. The DB cache only saves calls on non-session days or for past-only ranges ✅ `market_data/service.py:241-243`, `:358`. Prices are stored as `Numeric(12,4)` (4 dp) ✅ `market_data/data.py:50-53`.

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | Daily only | ✅ `market_data/service.py:343`; no `interval` param in any tool |
| Intraday history depth | ❌ n/a | |
| Multi-timeframe in one call? | ❌ | |
| Higher TFs fetched natively or resampled? | ❌ neither (no weekly/monthly at all; grep for resample/1wk/1mo finds nothing) | ✅ searched `maverick/` |
| Timeframe alignment method | ❌ n/a | |
| Current unfinished candle treatment | Stored as "provisional" (always refetched) but **included silently** in every indicator, screen and volume ratio; `as_of` shows today's date with no partial flag | ✅ `market_data/service.py:313-314`, `:358`; `technical/service.py:193-198`, `:358-361` |
| Lookahead-bias risk | No MTF, so none from resampling. Backtests execute at the same bar's close that generated the signal (vectorbt `from_signals` with `close` only) | ✅ `backtesting/engine.py:325-336` |
| MTF summary / confluence output | ❌ | |

## 4. Indicators
- Full list (engine = hand-written pandas/numpy in `technical/indicators.py`, matched against recorded pandas-ta 0.4.71b0 `talib=False` goldens; pandas-ta itself is not a dependency):
  - SMA(n) → rolling mean, `min_periods=n` ✅ `technical/indicators.py:23-26`. Used at 50/200 (trend score), 50/150/200 (screens).
  - EMA(21) → SMA-seeded at bar n-1, then `ewm(span=n, adjust=False)` ✅ `:29-42`
  - RSI(14) → Wilder via `ewm(alpha=1/n, adjust=False)` on gains/losses; flat series = 50 ✅ `:45-63`. Period configurable from tool.
  - MACD(12,26,9) → EMA-based, signal = SMA-seeded EMA of MACD from first valid point; silently swaps fast/slow if reversed ✅ `:66-89`. Periods configurable from tool.
  - ATR(14/20) → TR (first row H-L), SMA-seeded Wilder ✅ `:92-110`. Not exposed by technical tools; used in bearish screen (14) and portfolio sizing (20) ✅ `portfolio/analysis.py:53`, `:347-349`.
  - Bollinger(20,2) → SMA ± k·stdev with **ddof=1** ✅ `:113-128`
  - Stochastic(14,3,3) slow %K/%D ✅ `:131-157`
  - ADX(14) → Wilder +DM/−DM over seeded ATR, RMA of DX; only fed into the trend score and returned as one number ✅ `:160-198`
  - Volume ratio = last volume / mean of last 10 bars (window includes the current bar) ✅ `technical/analysis.py:274-288`
  - Other periods (EMA 21, SMA 50/200, BB, stoch, ADX, thresholds) only via settings, not tool args ✅ `technical/config.py:10-43`
- Moving averages: SMA and EMA only. WMA/HMA/VWMA/DEMA/TEMA ❌. MA values are **not returned** by any technical tool (only feed a 0-7 trend score) ✅ `technical/types.py:50-53`. Golden/death cross: ❌ in analysis tools; screens test MA *alignment state* (SMA50>SMA150>SMA200) ✅ `screening/screens.py:99`; crossover *events* exist only as backtest entry rules (`sma_cross`, `ema_cross`, via vectorbt) ✅ `backtesting/strategies/signals.py:119-120`. MA slope: only SMA200 vs 22 bars ago in the supply/demand screen ✅ `screens.py:254`, `:264`. Price-vs-MA distance: only as supply/demand `momentum_score = clip((close/SMA200−1)·500, 0, 100)` ✅ `screens.py:278`.
- Correctness:
  - EMA seeding: TA-Lib-style SMA seed, correct ✅ `indicators.py:39-42`.
  - RSI smoothing: Wilder RMA ✅ but seeded from the first single gain/loss rather than an SMA of the first 14 (no NaN warm-up after bar 1). With ≥270 bars fetched the last value converges to Wilder within float noise ✅ `indicators.py:55-59`.
  - ATR smoothing: Wilder with SMA seed ✅ `indicators.py:107-110`.
  - Warm-up period handling: rolling indicators NaN until full; tools refuse to answer if `Close` or the needed column is NaN on the last bar (`_require`), which also catches NaN tails that `ewm` would hide ✅ `technical/service.py:121-137`. ADX has no 2n warm-up (starts at bar n-1), fine given history length.
  - Enough history for long MAs: every technical call fetches ≥400 calendar days (~275 sessions) → SMA200 daily OK ✅ `technical/service.py:69`, `:193-197`; screens same ✅ `screening/service.py:47`. Weekly SMA200 n/a (no weekly).
  - NaN handling / serialization: guarded before building payloads; values rounded to 2 dp ✅ `technical/analysis.py:58-59`; price history uses `DataFrame.to_json` (NaN → null) ✅ `market_data/tools.py:43-49`; provider data with non-finite values rejected at ingest ✅ `market_data/service.py:283-292`.
  - Deviations worth knowing: Bollinger uses sample stdev (ddof=1) while TradingView/TA-Lib use population (bands ~2.6% wider) ✅ `indicators.py:125`; backtests use **vectorbt's own** MA/RSI/MACD/BBANDS, i.e. a second indicator implementation whose smoothing defaults are not visible in this repo ❓ `backtesting/strategies/signals.py:114-173`.
  - Tests: golden comparisons (rtol 1e-9, last 200 of 300 rows, random-walk + constant series) for all 8 indicators ✅ `tests/technical/test_indicators.py:42-140`; recording procedure ✅ `scripts/record_indicator_fixtures.py:1-50`.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Honest "observed_range": min Low / max High over last 30 bars (or `days`) — not pivots/clusters | ✅ `technical/analysis.py:372-391`; `technical/types.py:56-60` |
| Candlestick patterns | ❌ | searched |
| Chart patterns | ❌ (legacy "uptrend pattern" explicitly not ported) | ✅ `screening/screens.py:77-80` |
| Divergences | ❌ | searched |
| Volume analysis (VWAP, OBV, volume profile) | Only volume/avg ratio + up/down-day label; VWAP/OBV/profile ❌ | ✅ `technical/analysis.py:262-315` |
| Relative strength vs index/sector | ❌ (sector ETF % change in market overview only; correlation matrix among user tickers) | ✅ `market_data/service.py:403-412`; `portfolio/analysis.py:126` |
| Signal scoring / composite rating | Trend score 0-7 (7 binary checks) → bullish/neutral/bearish; outlook = weighted vote of trend(×2)/RSI/MACD/stoch → "strongly/moderately bullish/bearish/neutral". RSI oversold counted bullish, overbought bearish (contrarian mixed with trend) | ✅ `technical/analysis.py:328-369`, `:394-454` |
| Screener | 3 rubrics (bullish momentum, bearish, supply/demand Minervini-style trend template) over **only symbols already stored locally** (first 200 alphabetically); results persisted as snapshots, queried by separate tools | ✅ `screening/screens.py:66-300`; `screening/service.py:107-109`, `:231-232` |
| Backtesting | vectorbt, 12 rule templates + ML strategies, optimization, walk-forward, Monte Carlo; fees/slippage 0.1%; needs `[backtesting]` extra | ✅ `backtesting/engine.py:325-336`; `backtesting/config.py`; `backtesting/tools.py:290-302` |
| Alerts | No price/indicator alerts. Portfolio risk alerts (sector concentration, oversized position, drawdown) computed on demand | ✅ `portfolio/tools.py:280-303` |
| Chart images | ❌; only static external chart URLs (TradingView/finviz/Yahoo/StockCharts) | ✅ `market_data/tools.py:152-163` |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | searched |
| Expense ratio | ❌ | `_fundamentals_from_info` maps no fund fields ✅ `market_data/service.py:106-145` |
| AUM | ❌ | same |
| NAV vs price (premium/discount) | ❌ | |
| Tracking error | ❌ | |
| Sector/country exposure | ❌ (US ETFs work as plain tickers; 11 SPDR sector ETFs used for "sector performance") | ✅ `market_data/config.py:18-30` |
| ETF overlap | ❌ | |

## 7. LLM / MCP tool design
- Tool count: **53** = 38 core (always) + 12 backtesting (only if `vectorbt` importable) + 3 research (only if `langgraph` and `exa_py` importable; also need LLM/Exa keys at call time) ✅ `server/assembly.py:70-94`; `backtesting/tools.py:290-302`; `research/tools.py:164-175`. Matches README "38 core, 12, 3".
- Tools (name → purpose → inputs):

| Domain | Tool → purpose (inputs) |
|---|---|
| market_data (7) ✅ `market_data/tools.py:52-200` | `market_data_get_price_history` daily OHLCV, default last 365 d (ticker, start_date?, end_date?) · `market_data_get_price_history_batch` (tickers[] ≤50, start_date?, end_date?) · `market_data_get_quote` (ticker) · `market_data_get_stock_fundamentals` (ticker) · `market_data_get_market_overview` () · `market_data_get_chart_links` (ticker) · `market_data_clear_market_cache` (ticker?) |
| technical (4) ✅ `technical/tools.py:31-125` | `technical_get_rsi_analysis` (ticker, period?, days?) · `technical_get_macd_analysis` (ticker, fast_period?, slow_period?, signal_period?, days?) · `technical_get_support_resistance` (ticker, days?) · `technical_get_full_technical_analysis` (ticker, days?) — Bollinger/stochastic/trend/volume service methods exist but have no own tool |
| screening (6) ✅ `screening/tools.py:54-169` | `screening_get_bullish` (limit=20, min_score?) · `screening_get_bearish` (limit, min_score?) · `screening_get_supply_demand` (limit, min_momentum_score?) · `screening_get_all` () · `screening_get_by_criteria` (min_momentum_score?, min_volume?, max_price?, min_combined_score?, limit) — bullish snapshot only · `screening_run_screens` (screen?) |
| portfolio (21) ✅ `portfolio/tools.py:74-446`, `portfolio/tools_journal.py:53-206` | `portfolio_add_position` (ticker, shares, purchase_price, purchase_date?, notes?, user_id, portfolio_name) · `portfolio_get_my_portfolio` · `portfolio_remove_position` (ticker, shares?) · `portfolio_clear_portfolio` (confirm) · `portfolio_risk_adjusted_analysis` (ticker, risk_level=50) · `portfolio_compare_tickers` (tickers?, days?) · `portfolio_correlation_analysis` (tickers?, days?) · `portfolio_get_risk_dashboard` · `portfolio_check_position_risk` (ticker, shares, entry_price) · `portfolio_get_regime_adjusted_sizing` (account_size, entry_price, stop_loss, risk_pct=2) · `portfolio_get_risk_alerts` · `portfolio_watchlist_list/create/add/remove/brief` · `portfolio_journal_add_trade` (symbol, side, entry_price, shares, rationale?, tags?, notes?, entry_date?) · `portfolio_journal_close_trade` (entry_id, exit_price, notes?) · `portfolio_journal_list_trades` (symbol?, status?, strategy_tag?, limit=50) · `portfolio_journal_review` (entry_id) · `portfolio_get_strategy_performance` (strategy_tag?, compare) — most also take user_id/portfolio_name |
| backtesting (12, extra) ✅ `backtesting/tools.py:64-287`, `tools_ml.py:13-134` | `backtesting_run_backtest` (symbol, strategy="sma_cross", dates, initial_capital, 11 optional strategy params) · `_optimize_strategy` · `_walk_forward_analysis` (window 252, step 63) · `_monte_carlo_simulation` · `_compare_strategies` · `_list_strategies` · `_backtest_portfolio` · `_run_ml_strategy_backtest` · `_train_ml_predictor` · `_analyze_market_regimes` (method="hmm") · `_create_strategy_ensemble` · `_parse_strategy` (description) |
| research (3, extra) ✅ `research/tools.py:75-155` | `research_run_comprehensive` (query, persona?, research_scope?, max_sources?, timeframe?) · `research_analyze_company` (symbol, include_competitive_analysis, persona?) · `research_analyze_sentiment` (topic, timeframe?, persona?) |

- Schema quality: types come from Python hints (FastMCP); descriptions are one-line docstrings; **no per-parameter descriptions** (except research `Args:` prose) and **no enums** — e.g. `screen: str`, `strategy: str`, `optimization_level: str`, `side: str` are free strings validated at runtime ✅ `screening/tools.py:124`, `backtesting/tools.py:66`, `:114`. Prefixed names by domain and honest MCP annotations (`read_only_hint`, `destructive_hint`, `idempotent_hint`, `open_world_hint` for research) ✅ `market_data/tools.py:12-17`; `portfolio/tools.py:20-43`; `research/tools.py:51`. Destructive `clear_portfolio` requires `confirm=True` ✅ `portfolio/tools.py:137-147`.
- Output format: TA tools = compact interpreted JSON (rounded values + labels + one-sentence description); price history = raw pandas `split` JSON (index + columns + data arrays); screens = rows with indicators/flags/reason string ✅ `technical/analysis.py:98-104`; `market_data/tools.py:43-49`; `screening/screens.py:116-135`.
- Typical response size (method: fields × ~3 tokens per number/short string, ~9 tokens per ISO timestamp, plus description strings):
  - `technical_get_full_technical_analysis`: ~45 fields + 6 sentences ≈ **500-700 tokens**; RSI ≈ 60; MACD ≈ 90; S/R ≈ 50.
  - `market_data_get_price_history`: ~24 tokens/row → default 1 y (~250 rows) ≈ **6k**; 5 y ≈ 30k; **no row cap**; batch of 50 × 1 y ≈ 300k.
  - screens: ~180 tokens/row → default 20 rows ≈ 3.6k (max 100 ≈ 18k); `screening_get_all` is **unbounded** (up to 3 × universe rows).
  - backtests: equity/drawdown series capped to 60 points, trades to 20 with truncation metadata ≈ 3-5k ✅ `backtesting/tools_support.py:34-96` (added after an eval found a 105k-char response 📄 `evals/tool_surface/failure_modes.md`).
  - market overview: 6 indices + 11 sectors + 20 movers ≈ 1.2-1.5k.
- MCP resources / prompts / structured output: 1 resource `portfolio://my-holdings` ✅ `portfolio/tools.py:446`; 2 prompts (`analyze_stock`, `review_portfolio`) + `run_backtest_workflow` with extra ✅ `server/prompts.py:91-94`; structured content via FastMCP from `dict[str, Any]` returns (generic object schema, no field-level outputSchema) ✅ `tests/e2e/application_client.py:130`.
- Error messages useful to an LLM?: Yes, mostly. Every tool returns `{"status":"error","error":str(exc)}` instead of raising ✅ `market_data/tools.py:62-63`; several are actionable ("No symbols are known locally yet… fetch price history with market_data_get_price_history… then run the screens again") ✅ `screening/tools.py:19-24`; unsupported-suffix message names the suffix ✅ `market_data/service.py:62-66`. Weak spots: non-US index failure surfaces as "Incomplete price history refresh" ✅ `market_data/service.py:266-282`; backtesting `parse_strategy` uses `success` instead of `status` ✅ `backtesting/tools.py:257-269`.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | ~1,400 test functions; indicator values checked against pandas-ta goldens; analysis rubrics, service guards, cache, concurrency, e2e protocol harness | ✅ `tests/technical/test_indicators.py`; `tests/e2e/*` |
| CI | GitHub Actions: ruff lint+format, import-linter layer contracts, ty type-check, pytest, install-core-wheel-without-extras test, sdist checks; Claude code-review workflow | ✅ `.github/workflows/ci.yml`; `pyproject.toml` `[tool.importlinter]` |
| Typing | Full hints, pydantic models for every payload, `py.typed`, `ty` in CI | ✅ `maverick/py.typed`; `technical/types.py` |
| Structure | Domain packages (market_data, technical, screening, portfolio, backtesting, research, platform) each layered types→config→data→service→tools, enforced by import-linter; DI via `configure()` module globals | ✅ `server/assembly.py:28-96`; `market_data/tools.py:22-36` |
| Docs | README, ARCHITECTURE, runbooks (DB setup, MCP clients), design docs, docs catalog check in CI; README honest about suffix coverage | ✅ `docs/runbooks/database-setup.md:147-171`; 📄 README:35-39 |
| Logging | stdlib logging to stderr (stdio-safe), JSON by default | ✅ `platform/telemetry.py:79-94`; `platform/config.py:142` |
| Error handling | Uniform error envelopes; cache tiers never fail a request; history refresh is generation-guarded and atomic (failed/partial fetch keeps old bars); 25 s analysis timeout | ✅ `platform/cache.py:390-405`; `market_data/data.py:224-253`; `technical/service.py:174-186` |
| Security (API keys, secrets in repo, risky deps, network exposure) | No secrets committed (only `.env.example` placeholders). HTTP transport has no auth; Dockerfile binds 0.0.0.0, docker-compose publishes 8003 and Postgres 5432 with `postgres:postgres`. **`server.json` (MCP registry) advertises PyPI `maverick-mcp-server` via `uvx`, while README says that PyPI name belongs to an unrelated project** → registry users could install a stranger's package. Heavy optional deps (vectorbt/numba, LangChain) | ✅ `Dockerfile:70`; `docker-compose.yml`; `server.json:15-17`; 📄 README:72-74 |

## 9. Verdict
- Strengths:
  - Correct, well-tested indicator math (TA-Lib-style EMA seed, Wilder RSI/ATR, golden tests at rtol 1e-9) and a hard "no answer on NaN tail / insufficient history" guard.
  - Serious data-integrity engineering: trading-calendar validation of every refresh, full-range re-fetch to keep adjusted history on one basis, generation-guarded atomic commits, explicit unsupported-market errors.
  - Good LLM ergonomics: domain-prefixed names, honest read-only/destructive annotations, compact interpreted TA payloads, response downsampling with truncation metadata, and a traced tool-surface eval harness with a failure taxonomy.
- Weaknesses:
  - Daily only; no intraday/weekly/monthly, no MTF; India and China/Euronext/Taiwan/Korea rejected; non-US indices break.
  - Thin TA surface: 8 indicators, MA values and crossovers not returned, no VWAP/OBV/Supertrend/Ichimoku/pivots; partial current-day bar silently included.
  - "Smart cache" refetches the whole stored range on every call during trading days; screener only scans symbols you fetched before (≤200); `screening_get_all` and price history are unbounded; "parametric VaR" uses a hard-coded 2% daily vol per position and zero correlation, not data ✅ `portfolio/risk.py:64-78`, `portfolio/config.py:35`.
- Gaps (vs the user's target): intraday + weekly/monthly + MTF confluence; NSE/BSE and Asian/EU calendars; WMA/HMA/VWMA/DEMA/TEMA, MA distance/slope/cross reporting; ATR/ADX/VWAP/OBV/Supertrend/Ichimoku/pivots as first-class outputs; ETF data; currency.
- Design ideas worth reusing (ideas only, not code):
  - Exchange-calendar-validated OHLCV store: map suffix → trading calendar, reject incomplete refreshes, keep the last good snapshot.
  - Re-fetch the whole cached range so adjusted prices never mix adjustment bases; mark today's bar provisional.
  - Fetch a fixed warm-up floor (≥400 calendar days for SMA200 daily) regardless of the user's `days`, and refuse to answer when the last bar's inputs are NaN.
  - Golden-file indicator tests recorded once from a reference library, so the runtime has no TA dependency.
  - Per-domain tool name prefixes, honest MCP annotations, `confirm=True` for destructive tools, server-side downsampling with `*_truncated` counts.
  - Tool-surface evals: run an LLM against the tools and classify failures (acts on a guess / bad data / misleading tool result).
- Mistakes to avoid:
  - Silently mixing an unfinished candle into signals and volume ratios without a `provisional`/`bar_complete` flag.
  - A second indicator engine in backtests (vectorbt) that can disagree with the analysis engine.
  - Sample-stdev Bollinger (ddof=1) when users compare against TradingView.
  - Unbounded raw-OHLCV responses (no row cap) and unbounded "get all" screens.
  - Labelling a constant-assumption number as "VaR"; mapping suffix-less non-US indices to the NYSE calendar.
  - A screener with no default universe that only screens what the user happened to fetch.

## Matrix row
```json
{"repo": "wshobson/maverick-mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "fastmcp>=4.0.3", "transports": "stdio, streamable HTTP", "install": "uv from source / uvx git tag / Docker (ghcr)",
 "providers": "yfinance (+finviz scrape for movers; Exa/SearXNG+LLM for optional research)", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "no", "india_daily": "no", "india_intraday": "no", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "1d only", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 8, "indicator_engine": "hand-written pandas/numpy matched to pandas-ta goldens; vectorbt inside backtests", "provider_indicators": "no", "params_configurable": "yes", "enough_history_long_ma": "yes",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "yes", "ma_slope": "yes", "price_ma_distance": "yes",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "no", "adx": "yes", "stochastic": "yes", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "yes", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "yes", "backtesting": "yes", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 53, "output_style": "interpreted JSON summaries (TA, screens) + raw OHLCV split arrays (history)", "structured_output": "yes", "resources": "yes", "prompts": "yes", "est_response_tokens": "TA full ~600; RSI/MACD ~60-90; history ~6k per ticker-year (uncapped); screens ~3.6k per 20 rows",
 "tests": "yes", "indicator_value_tests": "yes", "ci": "yes", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "yes", "adjusted_prices": "yes"}
```
Notes on matrix values: `other_top10` = partial (Japan, HK, Canada only); `etf_support`/`index_support` = US ETFs and US `^` indices as plain tickers only, no ETF data; `ma_crossover` = backtest entry rules only (analysis tools report no crosses); `ma_slope`/`price_ma_distance` = supply/demand screen only; `atr`/`adx` computed but not exposed as standalone outputs; `rate_limit_handling` = circuit breaker + 2 immediate retries, no backoff/throttle; `structured_output` = generic dict schema; tool_count 53 with all extras (38 on a base install).
