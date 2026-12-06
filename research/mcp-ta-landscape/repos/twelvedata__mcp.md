# twelvedata/mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `debf61a 2026-11-16` (shallow clone in `_repos/twelvedata__mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: all of `src/tools/*`, `src/state.py`, `src/client.py`, `src/server.py` (entry/transport parts), `src/oauth/config.py`, `src/scopes.py`, README, AGENTS.md, pyproject, Dockerfile, .env.example. Skimmed only: `src/auth.py`, `src/exchange.py` (hosted token exchange), `src/views.py`, PARTNERS.md. Hosted-mode verifier (`src/verifier.py`) is deliberately absent from this copy (AGENTS.md:44-48).

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/twelvedata/mcp (hosted: https://mcp.twelvedata.com/mcp) | 📄 README.md:16 |
| License | **None** — no LICENSE file; GitHub reports null | ❌ (searched repo root) · tier_a_meta.json |
| Language | Python ≥3.10 | ✅ `pyproject.toml:8` |
| Stars / forks | 92 / 28 | (GitHub API, 2026-12-05) |
| Last commit | 2026-11-16 `debf61a` | tier_a_meta.json |
| Open issues / open PRs | 4 / 2 | tier_a_meta.json |
| Contributors | 4 | tier_a_meta.json |
| MCP SDK + version | `mcp[cli]==1.30.0` (FastMCP 1.x), `starlette==1.6.0` pinned | ✅ `pyproject.toml:15,19` |
| Transports | stdio (default), streamable-http (:8000/mcp), SSE (legacy) | ✅ `src/server.py:574-618` |
| Install method | Source checkout + `make install`; Docker; no PyPI package | ✅ `Makefile:47`, `Dockerfile`; 📄 README.md:72-133 |
| Remote hosting support | Official hosted server, OAuth via Twelve Data account (token exchange to data plane); hosted-mode code only partly in this repo | 📄 README.md:11-32 · ✅ `src/oauth/config.py:18-28`, `src/client.py:120-127` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | Twelve Data REST (`https://api.twelvedata.com`) only | ✅ `src/client.py:29` |
| Free or paid; free-tier limits | Account required; **no credits/min or credits/day figures in repo**. `get_api_usage` returns `plan_category, current_usage, plan_limit` at runtime. Plan-gated responses (403/404 + "plan"/"upgrade"/pricing link) are detected | ❌ (limits) · ✅ `src/tools/account.py:211-237`; `src/state.py:339-358` |
| Official API or unofficial scraping | Official vendor API | ✅ `src/client.py:83-110` |
| US daily / intraday | `get_time_series` intervals 1min…1month, `prepost`, `start_date/end_date`, `outputsize` (default 30, doc max 5000) | ✅ `src/tools/market.py:132-188` (interval list 📄 docstring `market.py:157-158`) |
| India (NSE/BSE) daily / intraday | Not mentioned. Generic `exchange`, `mic_code`, `country` filters exist on every instrument tool, so NSE/BSE addressing is plausible but undocumented and plan-dependent | ❌ (searched `NSE`,`BSE`,`India`,`XNSE`,`XBOM`) · ✅ params `market.py:138-140` |
| Other top-10 markets | Same generic exchange/MIC/country filters; `search_symbol(cross_listings=True)` finds all listings of a symbol; examples only NASDAQ/NYSE/LSE | ✅ `src/tools/account.py:249-284`; 📄 `market.py:263` |
| Provider returns indicators natively? | Yes — single generic tool proxies `/<indicator>` endpoints | ✅ `src/tools/analysis.py:25-117` |
| Fallback between providers | None | ❌ |
| Symbol handling | Pass-through; supports `symbol`, `figi`, `isin`, `cusip`; comma-separated multi-symbol; formats documented only for US stocks `AAPL`, crypto `BTC/USD`, FX `EUR/USD` | ✅ `analysis.py:27-31`; 📄 README.md:161, `src/state.py:106-109` |
| Adjusted vs unadjusted prices | `get_time_series` exposes **no adjust param**; indicator tool can pass any provider param via `extra` JSON | ❌ (time series) · ✅ `analysis.py:46,108-112` |
| Timezones; sessions; holiday calendars | No `timezone` param on time series (only via indicator `extra`); `get_market_state` (open/closed, hours) and `get_reference_data('exchange_schedule')` (hours + holidays per docstring) | ✅ `market.py:254-273`; `src/tools/reference.py:67-74` (content 📄 `reference.py:37`) |
| Currency handling | `currency_conversion` / `exchange_rate` tool; no automatic conversion | ✅ `market.py:332-355` |
| Caching | No data cache (LRU dicts are session/token caches only) | ❌ · ✅ `src/state.py:71-75` |
| Rate-limit handling / retries | No retry/backoff. 503+Retry-After → raised `ToolFailure` ("worth repeating"); 500 → `ToolFailure`; network error → `ToolFailure`; **429 not special-cased** → returned as plain `"Error: …"` text (isError=false) | ✅ `src/state.py:272-336` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals | 1min, 5min, 15min, 30min, 45min, 1h, 2h, 4h, 1day, 1week, 1month (free string, not enum) | 📄 docstring `market.py:157` · ✅ `analysis.py:35` default `1day` |
| Intraday history depth | `get_earliest_timestamp` tool reports provider depth per interval | ✅ `market.py:200-242` |
| Multi-timeframe in one call? | No (multi-symbol yes, multi-interval no) | ✅ |
| Higher TFs fetched natively or resampled? | Native provider intervals | ✅ |
| Timeframe alignment method | N/A | ❌ |
| Current unfinished candle treatment | Not handled/documented | ❌ |
| Lookahead-bias risk | N/A (no local resampling) | ❌ |
| MTF summary / confluence output | None | ❌ |

## 4. Indicators
- Full list: one tool `get_technical_indicator(indicator, …)`; the docstring advertises **78 unique** names: SMA, EMA, WMA, DEMA, TEMA, TRIMA, KAMA, MAMA, T3MA, HT_TRENDLINE, VWAP, BBANDS, MIDPOINT, MIDPRICE, SAR, SAREXT, ICHIMOKU, KELTNER, PIVOT_POINTS_HL, MA, MCGINLEY_DYNAMIC; RSI, MACD, MACDEXT, MACD_SLOPE, STOCH, STOCHF, STOCHRSI, ADX, ADXR, APO, AROON, AROONOSC, BOP, CCI, CMO, COPPOCK, CRSI, DPO, DX, KST, MFI, MINUS_DI, MINUS_DM, MOM, PERCENT_B, PLUS_DI, PLUS_DM, PPO, ROC, ROCP, ROCR, ROCR100, ULTOSC, WILLR; OBV, AD, ADOSC, RVOL; ATR, NATR, TRANGE, SUPERTREND; CORREL, BETA, STDDEV, VAR, LINEARREG, LINEARREGSLOPE, TSF, MAX, MIN; AVGPRICE, MEDPRICE, TYPPRICE, WCLPRICE, HLC3, HEIKINASHICANDLES (`src/tools/analysis.py:50-66`; STOCH listed twice). The name is **not validated** — `indicator.lower()` is used directly as the URL path (`analysis.py:114`), so the real list is whatever the provider serves. First-class params: `interval, outputsize=30, prepost, time_period, series_type, fast/slow/signal_period, nbdevup/nbdevdn (float), symbol_2`; anything else via `extra` JSON string (dicts auto-serialised by a pydantic `BeforeValidator`, `analysis.py:46`).
- Moving averages: SMA/EMA/WMA/DEMA/TEMA/TRIMA/KAMA/MAMA/T3/McGinley/generic MA ✅ (provider); HMA ❌; VWMA ❌; crossover/slope/distance ❌ (MACD_SLOPE and LINEARREGSLOPE exist as provider series, no MA-cross logic).
- Correctness (all provider-side, nothing computed locally):
  - EMA seeding: ❓ not documented in repo.
  - RSI smoothing: ❓ not documented.
  - ATR smoothing: ❓ not documented.
  - Warm-up: ❓ provider; `outputsize` only limits returned rows (default 30), not the computation window — presumed provider-side, not verified.
  - Enough history for long MAs: ❓ provider responsibility; the server never fetches history itself.
  - NaN handling: N/A (CSV text pass-through).
  - No formula documentation anywhere ❌.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | `PIVOT_POINTS_HL` provider indicator only | 📄 `analysis.py:55` |
| Candlestick patterns | None (Heikin-Ashi transform only) | ❌ |
| Chart patterns | None | ❌ |
| Divergences | None | ❌ |
| Volume analysis | VWAP, OBV, AD, ADOSC, MFI, RVOL (provider) | 📄 `analysis.py:54,63` |
| Relative strength vs index | `CORREL`/`BETA` with `symbol_2` (provider); but **indices are declared unsupported** — must use ETF proxies | 📄 `analysis.py:65,81` · ✅ `src/state.py:93-102` |
| Signal scoring / composite rating | None | ❌ |
| Screener | `get_market_movers` (gainers/losers/most_active by market & country) | ✅ `market.py:285-320` |
| Backtesting | None | ❌ |
| Alerts | None | ❌ |
| Chart images | None | ❌ |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | `get_etf_data(data_type='composition'|'holdings')` → `/etfs/world/composition` | ✅ `src/tools/fundamentals.py:649-693` (content 📄 docstring) |
| Expense ratio | `summary` | 📄 `fundamentals.py` get_etf_data docstring · ✅ endpoint `fundamentals.py:673` |
| AUM | `summary` | 📄 same |
| NAV vs price (premium/discount) | NAV in summary; no premium/discount calc | 📄 / ❌ |
| Tracking error | `risk` (Sharpe, Sortino, Treynor, SD, beta, alpha); no explicit tracking error | 📄 · ✅ endpoint `fundamentals.py:675` |
| Sector/country exposure | Sector/asset-class weights in composition; country ❓ | 📄 |
| ETF overlap | None | ❌ |
Mutual funds: `get_mutual_fund_data` (summary/performance/risk/ratings/composition/purchase_info/sustainability/full) ✅ `src/tools/mutual_funds.py:23`. Indices themselves: **explicitly unsupported**, server instructions tell the LLM to offer SPY/QQQ/DIA/IWM/VTI proxies ✅ `src/state.py:93-102`, `account.py:263-264`.

## 7. LLM / MCP tool design
- **Tool count: 27 local (stdio/HTTP), 25 hosted** — `oauth_login` and `oauth_configure` register only when `LOCAL_MODE` ✅ `src/tools/account.py:23-33`, `src/oauth/config.py:22`. Generic "data_type" dispatch keeps the count low despite ~60 endpoints.
- Tools (name → inputs):

| Tool | Inputs (all also accept figi/isin/cusip/mic_code/exchange/country where relevant) |
|---|---|
| `get_technical_indicator` | indicator, symbol (required), interval=1day, outputsize=30, prepost, time_period, series_type, fast_period, slow_period, signal_period, nbdevup, nbdevdn, symbol_2, extra(JSON) |
| `get_time_series` | symbol?, interval=1day, outputsize=30, start_date, end_date, prepost |
| `get_price` / `get_quote` | symbol? (comma list), prepost |
| `get_earliest_timestamp` | interval, symbol? |
| `get_market_state` | exchange, mic_code, country |
| `get_market_movers` | market=stocks, direction=gainers, country=United States, outputsize=10 |
| `currency_conversion` | symbol, amount?, date? |
| `search_symbol` | symbol, outputsize=10, instrument_type, cross_listings, exchange, mic_code, country |
| `get_analyst_data` | symbol, data_type=ratings (8 kinds) |
| `get_market_cap` | symbol, start_date, end_date, outputsize |
| `get_statistics`, `get_company_info(data_type)`, `get_company_news(start,end,outputsize 1-10)`, `get_financials(statement, period)`, `get_earnings(calendar,…)`, `get_dividends(calendar,…)`, `get_splits(calendar,…)`, `get_ipo_calendar`, `get_etf_data(data_type)`, `get_mutual_fund_data(data_type)`, `get_regulatory_data(data_type)`, `get_reference_data(data_type)` | symbol + filters + data_type |
| `get_api_usage`, `auth_status` (+ local-only `oauth_login`, `oauth_configure(client_id, client_secret)`) | – |

- Schema quality: FastMCP signature-derived; types present but **no enums** (`interval`, `indicator`, `data_type` are free strings) and **no per-field descriptions** — all guidance lives in long tool docstrings with "Use for: …" example utterances (good for routing). `symbol` is required on the indicator tool although the docstring says "use any one of symbol, figi, isin, cusip" (`analysis.py:28` vs `68-69`). Unknown `data_type` values fall through as raw endpoint paths (`analysis.py:170`, `get_company_info`), and `indicator` is never validated (`analysis.py:114`). `extra` that parses to non-object JSON would raise in `params.update` (`analysis.py:110`).
- Output format: compact raw provider data — the client forces `format=CSV` on every call (`src/client.py:86`); JSON-only endpoints serialised as JSON. Light shaping only for press releases (HTML→markdown, 500-char preview, `fundamentals.py` `_shape_press_releases`) and earnings calendar (`_truncate_csv`, default 50 rows, `fundamentals.py:19-36,456`).
- Typical response size (rows × chars ÷ 4): indicator default 30 rows × ~30 chars ≈ 250 tokens (MACD/BBANDS 3 columns ≈ 400); `get_time_series` 30 rows ≈ 450 tokens, but `outputsize` up to 5000 has **no server-side guard** (≈ 75K tokens). Tool list ≈ 27 × ~250 ≈ 7K tokens (estimate; indicator docstring alone ~600).
- MCP resources / prompts / structured output: none declared; server-level `instructions` with capability/non-capability list and symbol formats ✅ `src/state.py:80-115`. Tools carry `_meta` scope declarations (`src/scopes.py:15-20`). OutputSchema not configured in repo (❓ whether FastMCP 1.30 auto-wraps `-> str`).
- Error messages useful to an LLM?: **Best of the three** — deliberate split between user-actionable refusals returned as text (plan gate: "relay the pricing link… do not fall back to web search", lapsed billing) and transient/server failures raised as tool errors with "worth repeating" wording ✅ `src/state.py:251-358`.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests | Not published ("the test suite is not published"); pytest config points to absent `tests/` | ❌ · 📄 `AGENTS.md:22`, `pyproject.toml:37-38` |
| CI | None (no `.github/`) | ❌ |
| Typing | Type hints throughout; `Optional[...]` | ✅ |
| Structure | Flat `src/` (not a package), tools split by domain; FastMCP singleton in `state.py` | ✅ `src/server.py:52-58` |
| Docs | README (hosted + local), AGENTS.md, PARTNERS.md; heavy explanatory comments | 📄 |
| Logging | stdlib logging; named "dataplane" log slugs per failure class; access log middleware | ✅ `src/state.py:43-51` |
| Error handling | Typed `Refusal` dataclass preserves status/WWW-Authenticate/Retry-After | ✅ `src/client.py:63-110` |
| Security | Default HTTP bind `0.0.0.0` with **no auth**; any caller can run `auth_status`/`oauth_configure` (documented, DNS-rebinding warning) — `MCP_HOST=127.0.0.1` recommended; API key sent as `Authorization: apikey` header (not query); `.env` loaded at import | ✅ `src/state.py:116`; 📄 `AGENTS.md:50-56`; ✅ `src/client.py:120-121` |

## 9. Verdict
- Strengths: tiny tool surface (27) via generic `get_technical_indicator` + `data_type` dispatch; compact CSV + small default `outputsize=30`; excellent LLM-facing error/plan-gate messages and explicit "not supported → use proxy" instructions; 78 provider indicators incl. Supertrend, Ichimoku, Keltner, pivots, HLC3, Heikin-Ashi.
- Weaknesses: no license; indicator names/params are unvalidated free strings (LLM can hit any endpoint); time series lacks adjust/timezone params and a size guard; 429 not handled; no tests/CI in public copy.
- Gaps: no India guidance, no indices, no MTF, no MA cross/distance logic, no caching (each call spends credits), no formula docs.
- Design ideas worth reusing: (1) one generic indicator tool with an advertised catalogue in its description + an `extra` JSON escape hatch; (2) small default row count; (3) server `instructions` that list what is NOT supported and the substitute; (4) error taxonomy: user-actionable → text with relay instructions, transient → isError with "retry" wording; (5) `get_earliest_timestamp`-style metadata tool so the LLM can plan history depth.
- Mistakes to avoid: unvalidated endpoint passthrough from tool args; no enums for interval/indicator; required `symbol` contradicting "any one identifier"; unauthenticated 0.0.0.0 default bind; shipping without a license.

## Matrix row
```json
{"repo": "twelvedata/mcp", "license": "none", "lang": "Python", "mcp_sdk": "mcp[cli]==1.30.0 FastMCP", "transports": "stdio, streamable-http, sse", "install": "source (make install) / Docker / hosted OAuth",
 "providers": "Twelve Data", "free_data": "unknown", "official_api": "yes",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "unknown", "india_intraday": "unknown", "other_top10": "unknown",
 "etf_support": "yes", "index_support": "no",
 "intervals": "1min,5min,15min,30min,45min,1h,2h,4h,1day,1week,1month", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 78, "indicator_engine": "provider (Twelve Data endpoints via one generic tool)", "provider_indicators": "yes", "params_configurable": "yes", "enough_history_long_ma": "unknown",
 "sma": "yes", "ema": "yes", "wma": "yes", "hma": "no", "vwma": "no", "dema_tema": "yes", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "unknown", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "yes", "adx": "yes", "stochastic": "yes", "supertrend": "yes", "ichimoku": "yes", "obv": "yes", "pivots": "yes",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "yes", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "yes", "etf_expense_aum": "yes", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 27, "output_style": "raw provider CSV (forced format=CSV)", "structured_output": "unknown", "resources": "no", "prompts": "no", "est_response_tokens": "~250-450 per default call; up to ~75K for outputsize=5000; ~7K tokens of tool schemas",
 "tests": "no", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "no", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "no"}
```
