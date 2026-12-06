# icharshal/india-market-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `78abde1 2026-07-28` (shallow clone in `_repos/icharshal__india-market-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: every file (`src/server.py`, all 7 `src/modules/*.py`, `src/utils/{nse,yahoo,cache,math}.py`, `pyproject.toml`, `Dockerfile`, `OPencode-MCP-Config.md`, README). ~1.5 k LOC. Nothing executed.
README states it was "built by combining the best features from 5 open-source Indian market MCP servers" (`README.md:5`); module/tool layout closely mirrors afthabvp/indian-market-mcp.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/icharshal/india-market-mcp | |
| License | **None in repo** (no LICENSE file; GitHub reports null). `pyproject.toml` and README say MIT — effectively unlicensed until a LICENSE is added | ✅ `pyproject.toml:9`, `README.md:146-148`; no LICENSE file |
| Language | Python ≥3.10 | ✅ `pyproject.toml:10` |
| Stars / forks | 1 / 1 | (GitHub API, 2026-12-05) |
| Last commit | 2026-07-28 `78abde1` (created same day) | tier_a_meta.json |
| Open issues / open PRs | 0 / 1 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | Official SDK `FastMCP` (`mcp[cli]>=1.0.0`), with server `instructions` string | ✅ `pyproject.toml:23`, `src/server.py:10-13` |
| Transports | stdio only | ✅ `src/server.py:49` |
| Install method | Source: `pip install -e .` then `python -m src.server`; Docker. Package is literally named `src` (entry `src.server:main`) and `server.py` mutates `sys.path`. Dockerfile runs `pip install .` before copying `src/` — build likely fails (❓ not run) | ✅ `pyproject.toml:36-40`, `src/server.py:25-28`, `Dockerfile:9-14` |
| Remote hosting support | ❌ (stdio only; Dockerfile also stdio) | ✅ `Dockerfile:16-18` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | (1) NSE website private JSON API via `httpx` with desktop-Chrome headers and homepage + `/api/marketStatus` cookie warm-up; (2) Yahoo Finance via `yfinance` (quotes, history, technicals, financials, ETF/commodity/FX); (3) `mftool` (AMFI) for mutual funds; (4) Google News RSS. No nsepython / jugaad-data / nsetools / nselib | ✅ `src/utils/nse.py:10-37`, `src/utils/yahoo.py:7-33`, `src/modules/mutual_funds.py:15-18`, `src/modules/market.py:80`; ❌ grep for the libraries returned nothing |
| Free or paid; free-tier limits | All free, no keys | ✅ |
| Official API or unofficial scraping (ToS risk) | Unofficial: NSE website endpoints with spoofed browser headers (plain httpx, no TLS impersonation — more likely to be blocked by NSE's bot protection than curl_cffi; ❓ not tested); yfinance unofficial | ✅ `src/utils/nse.py:13-21` |
| US daily / intraday | ❌ `get_yf_ticker` appends `.NS` to anything not ending `.NS`/`.BO` (AAPL → AAPL.NS) | ✅ `src/utils/yahoo.py:8-11` |
| India (NSE/BSE) daily / intraday | Daily via yfinance. `get_yf_ticker` honours `.BO` so BSE quotes/history work through Yahoo; technicals ignore it (always `{symbol}.NS`). No intraday tool (helper has an `interval` arg but no tool exposes it) | ✅ `src/utils/yahoo.py:9`, `src/modules/technicals.py:15,52,83`, `src/modules/stocks.py:54` |
| Other top-10 markets | ❌ | |
| Provider returns indicators natively? | No — local pandas | ✅ `src/utils/yahoo.py:35-61` |
| Fallback between providers | ❌ no cross-provider fallback; each tool is NSE-only or Yahoo-only | ✅ |
| Symbol handling | Inconsistent: helper adds `.NS` unless `.NS`/`.BO` present; technicals hard-code `f"{symbol}.NS"` (so `RELIANCE.NS` → `RELIANCE.NS.NS`). **Commodity/FX tools pass Yahoo symbols (`GC=F`, `USDINR=X`) through the same helper → `GC=F.NS`, so those 4 tools always return null fields** (errors swallowed to `{}`) | ✅ `src/utils/yahoo.py:8-11,20-21`, `src/modules/additional.py:34,46,57,69`, `src/modules/technicals.py:15` |
| Adjusted vs unadjusted; corporate actions | yfinance `history()` without `auto_adjust` → library default (adjusted) implicitly; corporate actions listed only (hard-coded 2024-2026 window) | ✅ `src/utils/yahoo.py:29`, `src/modules/stocks.py:124` |
| Timezones; sessions; holiday calendars | No TZ handling (dates `%Y-%m-%d`). NSE holiday list exposed as a tool but not used by any logic | ✅ `src/modules/stocks.py:61`, `src/modules/market.py:110-116` |
| Currency handling | None | ❌ |
| Caching | `diskcache` at **CWD-relative** `.cache/india-market-mcp`, 500 MB; value stored as `(timestamp, data)` with TTL 30 s–24 h per tool; error dicts are cached like successes | ✅ `src/utils/cache.py:6-20` |
| Rate-limit handling / retries | Global ≥0.5 s spacing between NSE calls (not concurrency-safe), 3 attempts, session re-init + linear backoff on 401/403/429, timeouts. README claims 350 ms. yfinance calls wrapped in `asyncio.to_thread` + 20 s `wait_for` (non-blocking) | ✅ `src/utils/nse.py:7,42-72`, `src/utils/yahoo.py:14-33`; 📄 `README.md:144` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | Daily only. `get_stock_history(period)` fixed 1d interval; README's "1d/1wk/1mo intervals" not exposed | ✅ `src/modules/stocks.py:51-54`; 📄 `README.md:61` |
| Intraday history depth | ❌ | |
| Multi-timeframe in one call? | ❌ | |
| Higher TFs fetched natively or resampled? | ❌ | |
| Timeframe alignment method | N/A | |
| Current unfinished candle treatment | Not handled; `iloc[-1]` on yfinance daily (in-progress bar during session) | ✅ `src/modules/technicals.py:31,59` |
| Lookahead-bias risk | No MTF; N/A | |
| MTF summary / confluence output | ❌ | |

## 4. Indicators
- Full list (local, hand-written pandas in `src/utils/yahoo.py`; params hard-coded in the tool, not exposed): SMA 20/50 (`rolling().mean()` :35-36), EMA 12/26 (`ewm(span, adjust=False)` :38-39), RSI 14 (rolling-mean gains/losses :41-46), MACD 12/26/9 (:48-54), Bollinger 20/2 (`rolling().std()` ddof=1 :56-61), "pivot points" (`src/modules/technicals.py:56-67`). Count = 6 families. History fixed at `period="6mo"`, no `period` input. ✅ `src/modules/technicals.py:8-45`
- Moving averages: SMA, EMA only; no SMA200 at all; ❌ WMA/HMA/VWMA/DEMA/TEMA, ❌ crossovers, ❌ slope, ❌ price-vs-MA distance.
- Correctness:
  - EMA seeding: `adjust=False` → recursive EMA seeded with the **first close** (not SMA seed). Converges over 124 bars for EMA26; MACD signal seeded with first MACD value. ✅ `src/utils/yahoo.py:39`
  - RSI smoothing: simple rolling mean (Cutler), **not Wilder**. ✅ `src/utils/yahoo.py:43-44`
  - ATR smoothing: ❌ no ATR.
  - Warm-up: length guards (`len(close) >= 20`) but values tested by truthiness (`round(x) if x else None`) — NaN passes through, a genuine 0.0 RSI would become None. ✅ `src/modules/technicals.py:21-36`
  - History for long MAs: 6 months only; no SMA200; no weekly. ❌
  - Intended data path is dead code: `get_yf_history.__wrapped__` is checked but `get_yf_history` is undecorated, so the lambda always returns None and the tool falls back to a direct `yf.Ticker(f"{symbol}.NS")` (no timeout, `.NS` forced). ✅ `src/modules/technicals.py:13-16`, `src/utils/yahoo.py:25`
  - NaN serialization: possible NaN values in the dict; SDK serialization behaviour ❓.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Non-standard "pivot points": P=(max High of last 20 bars + min Low of last 20 bars + last close)/3, then classic R1-3/S1-3 formulas; includes today's partial bar. Not daily floor pivots | ✅ `src/modules/technicals.py:56-67` |
| Candlestick patterns | Last 30 bars: Doji / Hammer / Shooting Star (mutually exclusive `elif`), Bullish/Bearish Engulfing; no trend context; returns last 15 hits | ✅ `src/modules/technicals.py:89-115` |
| Chart patterns | ❌ | |
| Divergences | ❌ | |
| Volume analysis | ❌ (no VWAP/OBV) | |
| Relative strength | ❌ | |
| Signal scoring | ❌ (only PCR text interpretation) | ✅ `src/modules/derivatives.py:106-111` |
| Screener | `screen_stocks` filters NIFTY 50 snapshot by price/volume — the `sector` argument is accepted but **never used**, and price is read from key `last` (other repo reads `lastPrice` for the same endpoint ⇒ likely always 0 — ❓ not run). `screen_by_fundamentals` loops a hard-coded list of 20 large caps | ✅ `src/modules/additional.py:86-97,105-116` |
| Backtesting | ❌ | |
| Alerts | ❌ | |
| Chart images | ❌ | |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | |
| Expense ratio | ❌ (README claims expense ratio/AUM for MFs via `get_mf_details`, which doesn't exist) | 📄 `README.md:97` |
| AUM | `get_etf_quote` returns Yahoo `totalAssets` as `aum` (often missing for Indian ETFs — ❓) | ✅ `src/modules/additional.py:25` |
| NAV vs price (premium/discount) | ❌ no NAV / iNAV | |
| Tracking error | ❌ | |
| Sector/country exposure | ❌ | |
| ETF overlap | ❌ | |
| (ETF list) | `get_all_etfs` queries `equity-stockIndices?index=NIFTY ETF` — ❓ whether that index name exists on NSE (NSE has a separate `/api/etf`) | ✅ `src/modules/additional.py:13` |

Indices: `get_all_indices`, `get_index_constituents` (price read from `last`, see screener caveat), `get_sector_performance` (hard-coded sector name list); ❌ index history, ❌ TA on indices (`get_spot_price("NIFTY")` → `NIFTY.NS`, not `^NSEI`). ✅ `src/modules/indices.py:9-50`, `src/modules/derivatives.py:38-43`

## 7. LLM / MCP tool design
- Tool count: **60** (matches README count, but ~20 README tool names/features don't exist in code, e.g. `get_market_cap_ranking`, `get_stock_returns`, `get_delivery_volume`, `get_dividend_calendar`, `get_mf_details`, `get_atm_straddle_premium`, `get_itm_otm_options`, `get_sector_stocks`). ✅ counted `@mcp.tool` per module; 📄 `README.md:58-130`
- Tools (name → inputs):

| Module | Tools |
|---|---|
| stocks (11) | get_stock_quote(symbol), search_stocks(query), get_stock_history(symbol, period="1y"), get_top_gainers(count=10), get_top_losers(count=10), get_most_active(count=10), get_52week_high(), get_52week_low(), get_corporate_actions(symbol), get_company_financials(symbol), get_peer_comparison(symbol) |
| derivatives (15) | get_option_chain(symbol, expiry=""), get_expiry_dates(symbol), get_spot_price(symbol), calculate_greeks(S, K, T, r=0.07, sigma=0.2, option_type), calculate_iv(market_price, S, K, T, r, option_type), calculate_option_price(S, K, T, r, sigma, option_type), calculate_max_pain(symbol, expiry=""), get_pcr(symbol), get_oi_data(symbol), list_strategies(), build_strategy(strategy, symbol, expiry, strikes), get_futures_data(symbol), market_overview(), estimate_margin(strategy, lots=1), position_sizing(capital, risk_pct=2, entry_price, stop_loss) |
| indices (3) | get_all_indices(), get_index_constituents(index="NIFTY 50"), get_sector_performance() |
| mutual_funds (8) | search_mutual_funds(query), get_mf_nav(scheme_code), get_mf_history(scheme_code), compare_mutual_funds(scheme_codes[]), get_equity_scheme_performance(), analyze_mutual_fund(scheme_code), calculate_sip_returns(monthly_amount, annual_return_pct, years), calculate_xirr(cashflows[]) |
| market (11) | get_market_status(), get_fii_dii_data(), get_advances_declines(), get_upcoming_ipos(), get_past_ipos(), get_nse_announcements(), get_board_meetings(), get_market_news(count=10), get_bulk_deals(), get_block_deals(), get_market_holidays() |
| technicals (3) | get_technical_indicators(symbol), get_support_resistance(symbol), detect_candlestick_patterns(symbol) |
| additional (9) | get_all_etfs(), get_etf_quote(symbol), get_commodity_price(commodity="GC=F"), get_all_commodity_prices(), get_currency_rate(pair="USDINR=X"), get_all_currency_rates(), get_sovereign_gold_bonds(), screen_stocks(min_price, max_price, min_volume, sector), screen_by_fundamentals(min_pe, max_pe, min_roe) |

- Schema quality: auto-generated from hints; one-line docstrings, no parameter descriptions, no enums; `calculate_xirr(cashflows: list)` untyped items. Several stubs/placeholders: `build_strategy` returns a message pointing to a non-existent `calculate_payoff`; `estimate_margin` returns hard-coded rupee constants; `list_strategies` says `"total": 34` but lists 21; `market_overview` promises ATM IV/PCR/lot size but returns only index values. ✅ `src/modules/derivatives.py:144,153,179,165-173`
- Output format: reshaped dicts; many raw NSE passthroughs (`get_futures_data`, FII/DII, IPOs, holidays, 52w lists).
- Typical response size (rows × fields × ~6 tokens): technicals ≈ 150 tokens; get_stock_history 100 rows (silently truncated by `tail(100)` whatever `period`) ≈ 3.5k; get_index_constituents("NIFTY 500") ≈ 18k; get_option_chain 50 raw rows with full CE/PE dicts ≈ 10–15k (with `expiry` filter: every strike of that expiry, can exceed 30k); get_futures_data raw NSE quote-derivative JSON ≈ 20k+ (unbounded). ✅ `src/modules/stocks.py:57`, `src/modules/derivatives.py:18-21,157-162`
- MCP resources / prompts / structured output: ❌ none (server `instructions` only). ✅ `src/server.py:10-13`
- Error messages useful to an LLM?: Poor — generic "Data unavailable" / "No data found"; commodity/FX failures return nulls with no error at all.

Other notable bugs: `get_top_gainers` and `get_most_active` call `/api/topLosers` (comment "NSE uses topLosers for both") ✅ `src/modules/stocks.py:76,96`; bulk vs block deals hit the same endpoint and return the same list ✅ `src/modules/market.py:95,104`; advances/declines computed from NIFTY 50 only ✅ `src/modules/market.py:27-35`; **max pain = strike minimizing |CE OI − PE OI|** (not writer payout), overwritten across expiries ✅ `src/modules/derivatives.py:84-86`; Black-Scholes **put theta has the wrong sign** on the rK·e^(−rT)·N(−d2) term ✅ `src/utils/math.py:30`.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests | ❌ none (pytest only listed as dev dep) | ✅ `pyproject.toml:34` |
| CI | ❌ | |
| Typing | Hints on signatures, no checker | ✅ |
| Structure | `modules/` (tools) + `utils/` (nse, yahoo, cache, math) with `register(mcp)`; but imports bypass helpers (direct `yfinance` in tools), `sys.path` hacks, package named `src` | ✅ `src/server.py:20-44` |
| Docs | Short README; tool list largely mismatched with code | 📄 |
| Logging | ❌ none | grep |
| Error handling | Broad `except Exception` → `{"error": str(e)}` or `{}`; failures cached | ✅ `src/utils/yahoo.py:20-21`, `src/utils/cache.py:19-20` |
| Security | No secrets; stdio only; no network exposure. Cache dir written to whatever CWD the client launches from | ✅ `src/utils/cache.py:6` |

## 9. Verdict
- Strengths: compact and readable; good async hygiene in the yfinance helper (`to_thread` + timeout); NSE client with throttle + retry/backoff + session re-init; `.BO` aware symbol helper; a few genuinely useful calculators (SIP, XIRR, position sizing).
- Weaknesses: TA is minimal and fixed (6mo daily, no SMA200, Cutler RSI, odd 20-day "pivots"); helper bypassed by dead-code path in technicals; commodity/FX tools broken by `.NS` suffixing; wrong endpoints (gainers=losers), wrong max-pain and put-theta math; stub tools; README/tool-name drift; no license file; no tests.
- Gaps: intraday/weekly/monthly, MTF, broader indicator set, ETF NAV/iNAV, index TA, non-Indian markets, provider fallback.
- Design ideas worth reusing (ideas only): central symbol-normalization helper that respects explicit exchange suffixes (and should also respect `^`/`=F`/`=X`); wrapping blocking provider calls in `to_thread` with a hard timeout; minimum-interval throttle + session re-warm on 401/403/429; server-level `instructions` string.
- Mistakes to avoid: helpers that silently rewrite every symbol; checking `__wrapped__`-style indirection that is never true; truthiness tests on floats; silently truncating history (`tail(100)`) while echoing the requested period; README tool lists that drift from code; caching error payloads; placeholder tools that look functional to an LLM.

## Matrix row
```json
{"repo": "icharshal/india-market-mcp", "license": "none (README/pyproject say MIT, no LICENSE file)", "lang": "Python", "mcp_sdk": "mcp FastMCP (mcp[cli]>=1.0.0)", "transports": "stdio", "install": "source pip -e; Docker (likely broken)",
 "providers": "NSE website JSON (httpx), yfinance .NS/.BO, mftool/AMFI, Google News RSS", "free_data": "yes", "official_api": "no",
 "us_daily": "no", "us_intraday": "no", "india_daily": "yes", "india_intraday": "no", "other_top10": "no",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "1d only (TA fixed 6mo)", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 6, "indicator_engine": "hand-written pandas", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "no", "macd": "yes", "bollinger": "yes", "atr": "no", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "yes",
 "support_resistance": "yes", "candlestick_patterns": "yes", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "yes", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "yes", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 60, "output_style": "reshaped dicts + raw NSE passthrough; TA = latest values", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "150 (TA) to 15-30k (option chain/constituents/futures)",
 "tests": "no", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "yes", "adjusted_prices": "yes"}
```
Notes on matrix: `etf_expense_aum` = AUM only (Yahoo `totalAssets`), no expense ratio. `pivots`/`support_resistance` = non-standard 20-bar range pivots. `symbol_normalization` = `.NS` default with `.BO` passthrough, but it breaks non-equity Yahoo symbols. `adjusted_prices` = implicit yfinance default.
