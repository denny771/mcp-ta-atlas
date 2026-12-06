# afthabvp/indian-market-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `6a34165 2026-06-08` (shallow clone in `_repos/afthabvp__indian-market-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: every file in `src/indian_market_mcp/` (server, all 20 tool modules, `src/indian_market_mcp/sources/nse.py`, `amfi.py`, `mcx.py`, `cache.py`, broker modules skimmed for credentials/security), `pyproject.toml`, `Dockerfile`, `.mcp.json`, `test_all_tools.py`, README. Nothing executed.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/afthabvp/indian-market-mcp | |
| License | MIT | ✅ `LICENSE`, `pyproject.toml:6` |
| Language | Python ≥3.10 | ✅ `pyproject.toml:7` |
| Stars / forks | 7 / 3 | (GitHub API, 2026-12-05) |
| Last commit | 2026-06-08 `6a34165` (repo created same day; single-commit-day project) | tier_a_meta.json |
| Open issues / open PRs | 0 / 0 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | Official SDK `FastMCP` from `mcp[cli]>=1.0.0`. Floor is wrong: code uses `FastMCP(host=, port=)` and `transport="streamable-http"`, which need a much newer SDK (streamable HTTP arrived ~1.8) | ✅ `pyproject.toml:18`, `src/indian_market_mcp/server.py:6-10,44` |
| Transports | stdio (default) and streamable HTTP via `MCP_TRANSPORT=http` | ✅ `src/indian_market_mcp/server.py:41-46` |
| Install method | Source / pip (`indian-market-mcp` console script); Docker. PyPI + `uvx` claimed | ✅ `pyproject.toml:38-39`, `Dockerfile`; 📄 PyPI/uvx `README.md:62-72` |
| Remote hosting support | Docker image runs HTTP on `0.0.0.0:8000` with no auth; README advertises a public Render deployment | ✅ `Dockerfile` (ENV MCP_TRANSPORT=http, MCP_HOST=0.0.0.0), `src/indian_market_mcp/server.py:8`; 📄 Render URL `README.md:56` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | (1) NSE website private JSON API `www.nseindia.com/api/*`, scraped with `curl_cffi` Chrome TLS impersonation after a homepage cookie warm-up; (2) Yahoo Finance via `yfinance` (`.NS` suffix) for all technicals, candlesticks, financials, fallback quotes/history; (3) AMFI `NAVAll.txt` + `api.mfapi.in` for MFs; (4) Yahoo futures (`GC=F`, `CL=F`…) for "MCX" commodities; (5) Google News RSS. Optional Angel One / Zerodha broker APIs. No nsepython / jugaad-data / nsetools / nselib | ✅ `src/indian_market_mcp/sources/nse.py:8-39`, `src/indian_market_mcp/tools/technicals.py:10-14`, `src/indian_market_mcp/sources/amfi.py:6-7`, `src/indian_market_mcp/sources/mcx.py:7-18`, `src/indian_market_mcp/tools/news.py:9`; ❌ grep for jugaad/nsepython/nsetools/nselib returned nothing |
| Free or paid; free-tier limits | All free, no keys (broker tools optional). No documented limits; NSE blocks aggressively (code comments say "NSE blocked → use yfinance") | ✅ `src/indian_market_mcp/sources/nse.py:42,83,110,120` |
| Official API or unofficial scraping (ToS risk) | Unofficial: NSE website endpoints with browser impersonation (`impersonate="chrome"`) = ToS / anti-bot circumvention risk; yfinance is unofficial Yahoo scraping | ✅ `src/indian_market_mcp/sources/nse.py:18-21` |
| US daily / intraday | ❌ Every price path force-appends `.NS`; no US route | ✅ `src/indian_market_mcp/tools/technicals.py:11`, `src/indian_market_mcp/sources/nse.py:54,250` |
| India (NSE/BSE) daily / intraday | NSE daily only (NSE `historical/cm/equity` or yfinance `.NS` fallback). No intraday bars anywhere (only live snapshot quotes). BSE: only `.BO` probe inside search fallback; no BSE quotes/history/TA despite "NSE/BSE" branding | ✅ `src/indian_market_mcp/sources/nse.py:236-271`, `src/indian_market_mcp/sources/nse.py:96`; 📄 BSE claim `README.md:19,262` |
| Other top-10 markets | ❌ | searched |
| Provider returns indicators natively? | No — all indicators computed locally with pandas | ✅ `src/indian_market_mcp/tools/technicals.py:27-54` |
| Fallback between providers | NSE → yfinance for quote, search, stock history; index history/option chain/FII fall back to an error dict | ✅ `src/indian_market_mcp/sources/nse.py:44-49,85-90,242-245,281-284` |
| Symbol handling | `symbol.upper() + ".NS"`. Indices (`^NSEI`, "NIFTY 50") cannot be used with technicals/candlesticks; index tools take NSE index names ("NIFTY 50") | ✅ `src/indian_market_mcp/tools/technicals.py:11`, `src/indian_market_mcp/tools/indices.py:10-14` |
| Adjusted vs unadjusted; corporate actions | Mixed: yfinance `history()` called without `auto_adjust`, so library default (adjusted) applies to all TA; NSE native history is raw/unadjusted. `get_stock_history` therefore returns adjusted or unadjusted depending on whether NSE answered. Corporate actions exposed as raw NSE list, not applied | ✅ `src/indian_market_mcp/tools/technicals.py:13`, `src/indian_market_mcp/sources/nse.py:243-245`, `src/indian_market_mcp/tools/stocks.py:86-90` |
| Timezones; sessions; holiday calendars | No TZ handling; dates emitted as `%Y-%m-%d`. No holiday calendar; market status passthrough from NSE | ✅ `src/indian_market_mcp/sources/nse.py:264`, `src/indian_market_mcp/tools/market.py:10-12` |
| Currency handling | None. "MCX" commodity prices are actually COMEX/NYMEX futures in USD from Yahoo; history output carries no currency field | ✅ `src/indian_market_mcp/sources/mcx.py:7-18,71-88` |
| Caching | `diskcache` at `~/.cache/indian-market-mcp`, 500 MB, per-function TTL 60–3600 s, md5 key of args. Caches any non-None result, including fallback **error dicts** (e.g. "Option chain temporarily unavailable" cached 120 s). TA/candlestick tools are NOT cached | ✅ `src/indian_market_mcp/sources/cache.py:8-40`, `src/indian_market_mcp/sources/nse.py:122-127` |
| Rate-limit handling / retries | Single retry after 403 (re-warm session); no backoff, no throttle; yfinance calls are synchronous inside `async def` tools (block event loop) | ✅ `src/indian_market_mcp/sources/nse.py:32-36`, `src/indian_market_mcp/tools/technicals.py:13,21` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | Daily only. `period` string (1mo…2y) passed straight to yfinance; no `interval` parameter in any tool | ✅ `src/indian_market_mcp/tools/technicals.py:17`; ❌ no `interval` in tools (grep) |
| Intraday history depth | ❌ none | |
| Multi-timeframe in one call? | ❌ | |
| Higher TFs fetched natively or resampled? | ❌ neither | |
| Timeframe alignment method | N/A | |
| Current unfinished candle treatment | Not handled. All indicators and pivots use `iloc[-1]`; during NSE hours yfinance's last daily row is the in-progress day | ✅ `src/indian_market_mcp/tools/technicals.py:56,95-97` |
| Lookahead-bias risk | No MTF, so none from resampling; pivot tool mixes today's partial bar (see §5) | ✅ `src/indian_market_mcp/tools/technicals.py:95-104` |
| MTF summary / confluence output | ❌ | |

## 4. Indicators
- Full list (all local, hand-written pandas, defaults hard-coded, NOT configurable except history `period`) — `src/indian_market_mcp/tools/technicals.py`:
  - SMA 20/50/200 → `rolling(n).mean()` (:27-29)
  - EMA 12/26/50 → `ewm(span=n).mean()` (:31-33)
  - MACD 12/26/9 → EMA12−EMA26, signal `ewm(span=9)` (:35-37)
  - RSI 14 → `rolling(14).mean()` of gains/losses (:39-43)
  - Bollinger 20/2 → SMA20 ± 2·`rolling(20).std()` (:45-48)
  - "VWAP" → cumulative Σ(TP·V)/ΣV over the whole fetched daily period (:50-54)
  - Classic floor pivots P/R1-3/S1-3 (:99-104)
  - Labels: `trend` (price vs SMA50), `rsi_signal` (70/30) (:83-84)
  - Count = 7 indicator families.
- Moving averages: SMA, EMA only. ❌ WMA/HMA/VWMA/DEMA/TEMA. ❌ crossover detection (no golden/death cross), ❌ MA slope, ❌ price-vs-MA distance (only a binary "Bullish/Bearish vs SMA50").
- Correctness:
  - EMA seeding: pandas `ewm(span=n)` with default `adjust=True` (no SMA seed, no `adjust=False`). Differs from TA-Lib/TradingView during warm-up; with 6mo (~124 bars) EMA50 converges (~0.7 % residual weight), but with `period="1mo"` EMA50/EMA26/MACD are returned with no warm-up guard. ✅ `src/indian_market_mcp/tools/technicals.py:31-36`
  - RSI smoothing: simple rolling mean (Cutler's RSI), **not Wilder RMA** → values differ from TradingView/TA-Lib. ✅ `src/indian_market_mcp/tools/technicals.py:40-41`
  - ATR smoothing: ❌ no ATR.
  - Bollinger: `rolling().std()` uses ddof=1 (sample std) → bands ~2.6 % wider than the standard population-std definition. ✅ `src/indian_market_mcp/tools/technicals.py:46`
  - Warm-up handling: guards use `.empty` (series length), not NaN — so `sma_50`/`bb_*`/`rsi` can be NaN for short periods; only SMA200 uses `dropna()`. `trend` compares `last > NaN` → always "Bearish" when SMA50 is NaN. ✅ `src/indian_market_mcp/tools/technicals.py:62-63,83`
  - History for long MAs: default `period="6mo"` (~124 daily bars) ⇒ **SMA200 is always None by default**; caller must know to pass `1y`/`2y` (docstring doesn't say). No weekly TF at all. ✅ `src/indian_market_mcp/tools/technicals.py:10,17,64`
  - NaN handling / serialization: `round(float(nan),2)` passes NaN into the dict; how the SDK serializes it (NaN literal vs null) is ❓ (SDK version-dependent).
  - "VWAP" is an anchored-from-period-start VWAP on daily bars, labelled as plain VWAP — misleading. ✅ `src/indian_market_mcp/tools/technicals.py:53`

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Classic pivots only, computed from the **last row** (today's possibly unfinished candle) instead of the prior completed session; `period` param fetched but unused beyond last row. No swing-based S/R | ✅ `src/indian_market_mcp/tools/technicals.py:88-112` |
| Candlestick patterns | 12 hand-coded rules (Doji, Hammer, Inverted Hammer, Hanging Man, Shooting Star, Engulfing ×2, Morning/Evening Star, Marubozu, 3 White Soldiers, 3 Black Crows) + bulk scan ≤20 symbols. Flaws: Hammer vs Hanging Man and Inverted Hammer vs Shooting Star distinguished by candle colour, not prior trend; Morning/Evening Star compares candle-1 body to candle-3 range (`pp_body > total_range*0.5`); no trend context or volume | ✅ `src/indian_market_mcp/tools/candlestick.py:44-59,74,82,135-158` |
| Chart patterns | ❌ | |
| Divergences | ❌ | |
| Volume analysis (VWAP, OBV, volume profile) | Only the cumulative "VWAP" above; ❌ OBV, ❌ volume profile | ✅ `src/indian_market_mcp/tools/technicals.py:50-54` |
| Relative strength vs index/sector | ❌ (only sector % change table) | `src/indian_market_mcp/tools/indices.py:79-91` |
| Signal scoring / composite rating | Per-tool labels only (trend, RSI zone, candlestick bull/bear count "bias", PCR label). MF "consistency score" is a composite but for mutual funds | ✅ `src/indian_market_mcp/tools/technicals.py:83-84`, `src/indian_market_mcp/tools/candlestick.py:107-132`, `src/indian_market_mcp/tools/mf_analysis.py:123-199` |
| Screener | Snapshot screener over an NSE index payload (price, %chg, volume, sector keyword, near 52w hi/lo) + yfinance fundamentals screener (≤100 sequential `.info` calls) + 8 presets. No technical-indicator screening | ✅ `src/indian_market_mcp/tools/screener.py:10-192` |
| Backtesting | ❌ | |
| Alerts | ❌ | |
| Chart images | ❌ | |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | |
| Expense ratio | ❌ | |
| AUM | ❌ | |
| NAV vs price (premium/discount) | ❌ `get_all_etfs` docstring promises "prices and NAV" but only price fields are mapped from NSE `/api/etf`; no NAV / iNAV | ✅ `src/indian_market_mcp/tools/etfs.py:10-23` (📄 claim in docstring :11) |
| Tracking error | ❌ | |
| Sector/country exposure | ❌ | |
| ETF overlap | ❌ | |
| (ETF price/TA) | ETF list, quote and history reuse the equity paths; ETFs work in technicals because `NIFTYBEES.NS` is a valid Yahoo ticker | ✅ `src/indian_market_mcp/tools/etfs.py:28-56` |

Indices: live snapshot, constituents, all-indices table, NSE index history (no fallback), sector ranking ✅ `src/indian_market_mcp/tools/indices.py`. No TA on indices (technicals append `.NS`).

## 7. LLM / MCP tool design
- Tool count: **79 registered** (68 always + 11 broker-gated when `ANGEL_API_KEY`/`KITE_API_KEY` set). README's "68 tools" = the unconditional set. ✅ counted `@mcp.tool` per file; `src/indian_market_mcp/server.py:34-38`.
- Tools (name → inputs). Unconditional 68:

| Module | Tools (inputs) |
|---|---|
| stocks (9) | get_stock_quote(symbol), search_stocks(query), get_stock_history(symbol, from_date="", to_date="" DD-MM-YYYY), get_top_gainers(), get_top_losers(), get_52week_high(), get_52week_low(), get_most_active_stocks(by="volume"), get_corporate_actions(symbol) |
| derivatives (5) | get_option_chain(symbol, is_index=True), get_pcr(symbol), get_max_pain(symbol), get_futures_data(symbol), get_oi_data(symbol) |
| indices (5) | get_index(name), get_index_constituents(name), get_all_indices(), get_index_history(index, from_date, to_date), get_sector_performance() |
| mutual_funds (6) | search_mutual_funds(query), get_mf_nav(scheme_code), get_mf_history(scheme_code, from_date, to_date YYYY-MM-DD), get_mf_categories(), compare_mutual_funds(scheme_codes[]), get_top_funds_by_category(category, limit=10) |
| etfs (3) | get_all_etfs(), get_etf_quote(symbol), get_etf_history(symbol, from_date, to_date) |
| commodities (3) | get_commodity_price(commodity), get_all_commodity_prices(), get_commodity_history(commodity, period="1mo") |
| currency (3) | get_currency_rate(pair), get_all_currency_rates(), get_currency_history(pair, period="1mo") |
| ipo (2) | get_upcoming_ipos(), get_past_ipos() |
| bonds (3) | get_sovereign_gold_bonds(), get_sgb_quote(symbol), get_sgb_history(symbol, from_date, to_date) |
| market (3) | get_market_status(), get_fii_dii_data(), get_advances_declines() |
| technicals (2) | get_technical_indicators(symbol, period="6mo"), get_support_resistance(symbol, period="3mo") |
| screener (3) | screen_stocks(index="NIFTY 500", min/max_price, min/max_change_percent, min_volume, sector, near_52w_high, near_52w_low, sort_by, sort_order, limit=20), screen_by_fundamentals(min/max_pe, min/max_pb, min_market_cap, min_dividend_yield, min_roe, sector, limit), run_preset_screen(preset) |
| news (5) | get_market_news(limit), get_stock_news(symbol, limit), get_sector_news(sector, limit), get_nse_announcements(symbol=""), get_board_meetings(symbol) |
| financials (6) | get_income_statement(symbol, quarterly=False), get_balance_sheet(symbol, quarterly), get_cash_flow(symbol, quarterly), get_key_ratios(symbol), get_peer_comparison(symbol), get_nse_financial_results(symbol) |
| candlestick (2) | detect_candlestick_patterns(symbol, period="3mo"), scan_patterns_bulk(symbols[], pattern_filter="") |
| shareholding (3) | get_shareholding_pattern(symbol), get_company_profile(symbol), get_bulk_deals() |
| mf_analysis (5) | analyze_mutual_fund(scheme_code), find_best_mutual_funds(category, investment_horizon, risk_appetite, top_n), find_hidden_gems(category, min_age_years, top_n), mf_sip_returns(scheme_code, monthly_amount, years), compare_mf_detailed(scheme_codes[]) |

  Broker-gated 11: place_order, cancel_order, get_order_book, create_gtt_order, get_gtt_orders (`src/indian_market_mcp/tools/trading.py`), get_holdings, get_positions, get_margins, get_broker_profile (`src/indian_market_mcp/tools/portfolio.py`), get_market_depth, get_ltp (`src/indian_market_mcp/tools/market_depth.py`).
- Schema quality: FastMCP auto-schemas from type hints; all strings/floats/bools, **no enums** (period, by, sort_by, preset, risk_appetite are free strings), no Field descriptions — parameter docs live only in docstrings with examples. Two date formats coexist (DD-MM-YYYY for NSE, YYYY-MM-DD for MF). Several docstrings over-promise (quote "market cap", ETF "NAV", `get_bulk_deals` actually returns pre-open advances/declines: ✅ `src/indian_market_mcp/tools/shareholding.py:45-47`).
- Output format: mostly reshaped dicts with friendly keys; many tools pass raw NSE JSON through untouched (52w high/low, most active, IPOs, SGBs, FII/DII, announcements, corporate actions, NSE history with `CH_*` keys). Technicals return latest values + simple labels, no series.
- Typical response size (est. rows × fields × ~6 tokens incl. JSON keys): get_technical_indicators ≈ 250 tokens; get_support_resistance ≈ 80; get_index_constituents("NIFTY 500") ≈ 500×7×6 ≈ 20k; get_all_etfs (~250+ ETFs ×8) ≈ 12k; get_stock_history yfinance fallback 6mo ≈ 125×6×8 ≈ 6k, NSE native rows (~20 fields) for 1y ≈ 30k+; get_mf_history full (thousands of rows) ≈ 30–50k; get_option_chain 50 rows × full CE/PE dicts ≈ 10–15k. No pagination except a few `[:15]`/`[:50]` caps.
- MCP resources / prompts / structured output: ❌ none; no explicit output models (any outputSchema would come implicitly from the SDK version installed — ❓).
- Error messages useful to an LLM?: Mixed. Good: unknown preset/commodity lists valid values (`src/indian_market_mcp/tools/screener.py:192`, `src/indian_market_mcp/sources/mcx.py:34`). Bad: NSE failures become generic "temporarily unavailable… try during market hours" (and get cached); `get_index_constituents` silently returns `[]` when NSE falls back; technicals return only "No data found".

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | `test_all_tools.py` is a live-network smoke script (not pytest): checks non-empty results; "technicals" test re-implements RSI inside the test and asserts `0 < RSI < 100` — no reference values | ✅ `test_all_tools.py:222-236` |
| CI | ❌ no `.github/` | |
| Typing | Type hints on tool signatures; no mypy config | ✅ |
| Structure | Clean modular layout: `src/indian_market_mcp/sources/` (data) vs `src/indian_market_mcp/tools/` (MCP) with `register(mcp)` per module | ✅ `src/indian_market_mcp/server.py:12-38` |
| Docs | Long marketing README with comparison table vs other MCPs; several claims not backed by code (BSE, MCX, ETF NAV, market cap) | 📄 `README.md:19-43` |
| Logging | ❌ none (no `logging` import) | grep |
| Error handling | Broad `except Exception` → canned error dicts; errors cached | ✅ `src/indian_market_mcp/sources/nse.py:46-49,126-127` |
| Security | HTTP mode binds 0.0.0.0 with no auth; if broker env vars are present the same unauthenticated endpoint exposes `place_order`/`cancel_order`. Angel login stores password + TOTP secret in env and auto-generates TOTP. `.mcp.json` commits author's local paths (no secrets). curl_cffi browser impersonation. | ✅ `src/indian_market_mcp/server.py:8,34-38`, `src/indian_market_mcp/sources/broker/angel.py:31-38`, `.mcp.json` |

Other notable bugs (non-TA): MF risk metrics run on mfapi's newest-first list without reversing → daily returns sign-flipped, Sharpe/Sortino/max-drawdown wrong (`src/indian_market_mcp/tools/mf_analysis.py:13,57,71`); yfinance `dividendYield` multiplied by 100 (may double-scale on newer yfinance — ❓) (`src/indian_market_mcp/tools/financials.py:85`).

## 9. Verdict
- Strengths: broadest India coverage of the three (equity, indices, F&O, MF, SGB, IPO, news) with zero keys; sensible `src/indian_market_mcp/sources/` vs `src/indian_market_mcp/tools/` split; NSE→yfinance fallback; disk cache with per-endpoint TTLs; optional streamable-HTTP + Docker.
- Weaknesses: TA is a thin single-call snapshot (daily only, fixed params, no ATR/ADX/Stoch/Supertrend etc.); Cutler RSI instead of Wilder; SMA200 None at default period; partial-candle pivots; no BSE/US/other markets; README over-claims; blocking yfinance calls in async tools; error dicts cached; unauthenticated HTTP + order tools.
- Gaps: intraday/weekly/monthly, MTF, MA cross/slope/distance, ETF NAV/iNAV/premium, holidays/sessions, adjusted-price policy, tests with reference values.
- Design ideas worth reusing (ideas only): per-domain `register(mcp)` modules; provider fallback chain hidden behind one source function; TTL tiers per data volatility (60 s quotes → 1 h MF); bulk-scan tool with hard cap (≤20 symbols); "preset" screens as named parameter bundles; gating dangerous tool groups behind env presence (but for us: never expose order tools).
- Mistakes to avoid: computing pivots from `iloc[-1]` while the session is open; returning SMA200 from 6 months of data; SMA-based RSI labelled RSI-14; `.empty` instead of NaN checks; caching failure payloads; promising fields (NAV, market cap) the code never returns; labelling Yahoo COMEX futures as "MCX"; mixing adjusted/unadjusted history depending on which provider answered.

## Matrix row
```json
{"repo": "afthabvp/indian-market-mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp FastMCP (mcp[cli]>=1.0.0, floor too low)", "transports": "stdio, streamable-http", "install": "pip/source, Docker (PyPI/uvx per README)",
 "providers": "NSE website JSON (curl_cffi), yfinance .NS, AMFI/mfapi.in, Google News RSS, optional Angel/Zerodha", "free_data": "yes", "official_api": "no",
 "us_daily": "no", "us_intraday": "no", "india_daily": "yes", "india_intraday": "no", "other_top10": "no",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "1d only (period 1mo-2y)", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 7, "indicator_engine": "hand-written pandas", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "no", "macd": "yes", "bollinger": "yes", "atr": "no", "vwap": "yes", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "yes",
 "support_resistance": "yes", "candlestick_patterns": "yes", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "yes", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 79, "output_style": "reshaped dicts + raw NSE JSON passthrough; TA = latest values + labels", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "80-250 (TA) to 20-50k (constituents/history/MF)",
 "tests": "yes", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "yes", "rate_limit_handling": "no", "fallback_providers": "yes", "symbol_normalization": "yes", "adjusted_prices": "yes"}
```
Notes on matrix: `tool_count` 79 = 68 unconditional + 11 broker-gated. `tests` = live smoke script only. `adjusted_prices` = implicit yfinance default for TA; NSE-native history is unadjusted. `symbol_normalization` = uppercase + `.NS` only.
