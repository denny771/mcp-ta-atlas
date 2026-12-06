# saidsurucu/borsa-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `e3b45b2 2026-09-24` (shallow clone in `_repos/saidsurucu__borsa-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope: ~55k lines (incl. lockfile and regulation text). I read the whole MCP entry point `unified_mcp_server.py`, `app.py`, deploy configs, and everything reachable from the price/TA tools:
- `providers/market_router.py`: search, historical, TA, pivots, fan-out, index
- `borsa_client.py`: TA/history delegates
- `providers/yfinance_provider.py`: history, `get_teknik_analiz`, pivots
- `providers/borsapy_provider.py`: history, `get_teknik_analiz`, pivots
- the TA functions of `btcturk_provider.py` / `coinbase_provider.py`
- `providers/borsapy_scanner_provider.py`, `token_optimizer.py`, `providers/response_shaper.py`, `providers/markdown_renderer.py`
- the header of `providers/compare.py`, the ETF presets in `providers/yfscreen_provider.py`, and the test list.

**Not read in depth:** fundamentals (`financial_ratios_provider.py`, `buffett_analyzer_provider.py`), TEFAS, EVDS/TCMB/FRED macro, KAP/Mynet news, the doviz.com and BtcTurk/Coinbase non-TA code, fund-regulation text, and the `docs/superpowers` plans (grepped only). The project is Turkish-first: code identifiers and many output values are Turkish (`yukselis`, `AL/SAT/TUT`), and tool descriptions are English.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/saidsurucu/borsa-mcp | |
| License | MIT | `tier_a_meta.json`; ✅ `LICENSE` |
| Language | Python ≥3.11 | ✅ `pyproject.toml` |
| Stars / forks | 715 / 82 | (GitHub API, 2026-12-05) |
| Last commit | 2026-09-24 `e3b45b2` (merge PR #18, mynet URL map) | `tier_a_meta.json` |
| Open issues / open PRs | 4 / 4 | `tier_a_meta.json` |
| Contributors | 2 | `tier_a_meta.json` |
| MCP SDK + version | `fastmcp>=4.0.3` (locked 4.0.3), on `mcp` 2.2.0 | ✅ `pyproject.toml`, `uv.lock:594-595,1167-1168` |
| Transports | stdio (`app.run()` default) and streamable HTTP via `app.http_app(stateless_http=True)` under uvicorn | ✅ `unified_mcp_server.py:2144`, `app.py:34` |
| Install method | `uvx --from git+https://github.com/saidsurucu/borsa-mcp borsa-mcp` (console script), Docker, Fly.io, Cloud Run | ✅ `pyproject.toml` `[project.scripts]`, `Dockerfile`, `fly.toml`, `deploy-cloudrun.sh`; 📄 `README.md:136,155-160` |
| Remote hosting support | Yes. Public hosted endpoint `https://borsa.surucu.dev/mcp`. Stateless HTTP was chosen after OOMs from unclosed sessions (`app.py:27-33`). A "migration mode" swaps all tools for one `borsa_mcp_has_moved` tool | ✅ `app.py:27-34`, `unified_mcp_server.py:2066-2128`; 📄 `README.md:21-37` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | **US stocks/ETFs/indices:** yfinance (`yfinance_provider.py:6,61`), US screener `yfscreen`. **BIST:** borsapy for prices/fundamentals/TA (over a TradingView websocket per `borsapy_provider.py:188-190`) and the borsapy TradingView scanner. **Crypto:** BtcTurk and Coinbase public APIs. **Other:** KAP/Mynet (news), TEFAS (funds), TCMB/EVDS, FRED and World Bank (macro), doviz.com/borsapy (FX) | ✅ `providers/` imports, `market_router.py:552-717` |
| Free or paid; free-tier limits | All free and keyless. The only exception is EVDS data actions, which need a free `EVDS_API_KEY` (`unified_mcp_server.py:143-149`). Yahoo and TradingView rate limits are not documented or handled beyond one retry loop | ✅ |
| Official API or unofficial scraping (ToS risk) | **Mostly unofficial:** yfinance (Yahoo scraping), TradingView websocket/scanner via borsapy, Mynet/KAP HTML. Official: BtcTurk, Coinbase, EVDS. High ToS and breakage risk for the price data the TA uses | ✅ |
| US daily / intraday | Daily only. `get_historical_data` has no interval parameter and US TA always uses `history(period="6mo")` daily (`yfinance_provider.py:640`). No US intraday anywhere | ✅ `unified_mcp_server.py:410-440`; ❌ intraday |
| India (NSE/BSE) daily / intraday | Not advertised. `market="us"` passes the symbol verbatim to yfinance (suffix "" for US, `yfinance_provider.py:24-29,54-61`), so `RELIANCE.NS` / `^NSEI` would probably resolve, but nothing documents or tests it | ❓ |
| Other top-10 markets | Same pass-through (`7203.T`, `0700.HK`) works by accident at best. Not advertised | ❓ |
| Provider returns indicators natively? | Only the BIST scanner: TradingView computes RSI, MACD, ADX, ATR, Stoch, Ichimoku, VWMA, Supertrend, T3, SMA/EMA at many periods server-side (`borsapy_scanner_provider.py:175-197`). `get_technical_analysis` computes everything locally in pandas | ✅ |
| Fallback between providers | Financial statements fall back from borsapy to Yahoo (`borsa_client.py:440-478`). **None for prices or TA** | ✅ / ❌ |
| Symbol handling | BIST: upper-case plus `.IS` suffix for Yahoo (`market_router.py:135-140`). Crypto: exchange inferred from the pair (`BTCTRY`→BtcTurk, `BTC-USD`→Coinbase) via `resolve_market` (`models/unified_base.py:67-77`). FX assets resolved through a registry (`market_router.py:695-703`). US: verbatim, upper-cased. `get_index_data` prefixes `^` for US index codes (`yfinance_provider.py:1913-1915`) | ✅ |
| Adjusted vs unadjusted prices | **History:** deliberately "split-adjusted, NOT dividend-adjusted" everywhere. US uses `auto_adjust=False` (`market_router.py:597-610`); BIST uses `adjust=True` by default (`unified_mcp_server.py:437-440`). **TA is inconsistent with this:** BIST TA uses `adjust=False`, raw prices (`borsapy_provider.py:606`). US TA uses yfinance's default `auto_adjust` (split+dividend adjusted), not the history basis (`yfinance_provider.py:640`) | ✅ |
| Timezones; sessions; holiday calendars | Dates are rendered as ISO strings. No session or holiday logic in TA. `MARKET_TIMEZONES` exists (`yfinance_provider.py:31-36`) but is only used elsewhere (`:544`). The README's "all timestamps converted to Europe/Istanbul" is not enforced on the TA path | ✅ / 📄 `README.md:263` |
| Currency handling | `compare_assets` normalizes every asset to TRY, then USD, using the FX rate **on the day the asset traded**. It never divides a USD-quoted asset by USDTRY (`providers/compare.py:1-40`). Quotes carry a `currency` field (`market_router.py:180,193`). TA output has no currency | ✅ |
| Caching | FastMCP `ResponseCachingMiddleware`, 1 h TTL, only for `search_symbol`, `get_profile`, `get_index_data` (`unified_mcp_server.py:118-128`). Exchange-info and FX/CPI in-memory caches in the providers. **No caching of OHLCV or TA** | ✅ |
| Rate-limit handling / retries | BIST history retries 3× with linear backoff, using **blocking `time.sleep`** in the async path (`borsapy_provider.py:191-214`). The TEFAS allocation has 429 backoff (`tefas_allocation.py:5`). Errors are classified for the LLM, e.g. "rate limiting. Retry once…" (`unified_mcp_server.py:152-153`). No retries for yfinance | ✅ |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | **TA:** the schema offers `1m,5m,15m,30m,1h,4h,1d,1W` (`unified_mcp_server.py:89,505-508`), but **daily is always used**. For bist/us the timeframe is explicitly ignored with a warning (`:234-241`). For crypto the router never forwards it either: `get_kripto_teknik_analiz(symbol)` / `get_coinbase_teknik_analiz(symbol)` take provider defaults "1D"/"ONE_DAY" (`market_router.py:994,1022`; `borsa_client.py:867,897`). The warning text "Timeframe applies to crypto markets only" is therefore false. **History:** daily bars, auto-resampled to W / ME / QE when the window exceeds 30/180/730 days (`token_optimizer.py:22-25,56-63`). **BIST scanner:** `1d,1h,4h,1W` genuinely forwarded to TradingView (`borsapy_scanner_provider.py:170,453`; `market_router.py:2042`) | ✅ |
| Intraday history depth | ❌ for stocks. Crypto OHLC through `get_historical_data` maps intervals to Coinbase granularity, but the tool exposes no interval and the router uses the default `"1d"` (`market_router.py:498,848-857`) | ✅ |
| Multi-timeframe in one call? | ❌. Multi-*ticker* fan-out exists (up to 10 symbols via `asyncio.gather`, `market_router.py:1295-1326,2405-2417`), but not multi-timeframe | ❌ |
| Higher TFs fetched natively or resampled? | History: resampled locally with pandas `resample` (first/max/min/last/sum), **for token budget, not analysis** (`token_optimizer.py:96-143`). TA: no HTF at all. Scanner: native (TradingView) | ✅ |
| Timeframe alignment method | Resampled bars are relabeled with the **last observation actually in the bucket**, not pandas' right edge. This avoids future-dated monthly bars (`token_optimizer.py:133-143`). Weekly uses pandas `'W'` (= W-SUN). `bar_interval` is inferred from the median gap so a partial last bucket does not mislabel the series (`market_router.py:860-889`) | ✅ |
| Current unfinished candle treatment | Not handled. TA `current_price = Close.iloc[-1]` and every indicator includes the forming bar (`yfinance_provider.py:659`; `borsapy_provider.py:615`). **Pivots assume `iloc[-1]` is today's live bar** and use `iloc[-2]` as "previous day" (`yfinance_provider.py:1543-1550`; `borsapy_provider.py:724-734`). After the close or at weekends this computes pivots from the wrong session (off by one) | ✅ |
| Lookahead-bias risk | No MTF, so no HTF lookahead. The partial last resampled bucket (e.g. a 12-day-old month) is included with no "partial" flag; only the relabeling mitigates date confusion | ✅ |
| MTF summary / confluence output | ❌ | ❌ |

## 4. Indicators
- Full list (`get_technical_analysis`; all **hand-written pandas**, no TA library; no parameter is configurable by the caller). Columns: US (`yfinance_provider.py:631-958`), BIST (`borsapy_provider.py:602-718`), Crypto (`btcturk_provider.py:659+`, `coinbase_provider.py:383+`), and whether the value reaches the LLM via `market_router.py:893-1066`.

  | Indicator | US | BIST | Crypto | Reaches the LLM? |
  |---|---|---|---|---|
  | SMA 5/10 | computed | – | computed | crypto only |
  | SMA 20/50 | computed | computed | computed | yes |
  | SMA 200 | computed but always None (6 mo history) | always None (6 mo) | None on BtcTurk (180 bars); OK on Coinbase (300 bars) | Coinbase only |
  | EMA 12/26 | computed | computed | computed | crypto as ema_12/26; **BIST mislabeled as ema_20/ema_50** (see below); US dropped |
  | RSI 14 (SMA-smoothed) | ✅ | ✅ | ✅ | yes |
  | MACD 12/26/9 | **broken** (see below) | ✅ | ✅ | yes |
  | Bollinger 20/2 | computed | computed | computed | **crypto only** (key mismatches drop it for US and BIST) |
  | Stochastic 14/3 | computed | – | computed (BtcTurk) | **never** (not mapped) |
  | Volume ratio / avg volume | computed | – | computed | never |
  | Classic pivots PP/R1-3/S1-3 + nearest level | ✅ | ✅ | – | yes, with `include_pivots` (bist/us) |
  | Trend label / signal | SMA5/10, 20/50, 50/200 trends + composite score | price>SMA20>SMA50 + RSI/MACD "AL/SAT/TUT" | – | BIST: trend + AL/SAT/TUT + Turkish explanation; US: `trend` only (from SMA20 vs SMA50) |

  The tool docstring also promises "SMA/EMA 5, 10, 20, 50, 200 … Stochastic … ATR" (`unified_mcp_server.py:516-520`). **ATR is not computed anywhere on the TA path** (grep finds ATR only as a scanner field, `borsapy_scanner_provider.py:187`).
  BIST scanner (`scan_stocks`) uses TradingView-native fields for **filtering only**: RSI/rsi_7/rsi_14, MACD, ADX±DI, AO, Mom, CCI, Stoch, StochRSI, W%R, Ichimoku lines, VWMA, ATR, BB, Aroon, Donchian, SMA/EMA at many periods, Supertrend, T3 (`borsapy_scanner_provider.py:165-197`). Results return only price, change, volume, market cap, RSI and MACD values (`borsapy_scanner_provider.py:460-470`; `models/scanner_models.py:10-20`).
- Moving averages: SMA and EMA only. No WMA, HMA, VWMA (scanner filter only), DEMA or TEMA.
  - Golden/death cross is computed for US (`yfinance_provider.py:813-815`), but it can never be true (no SMA200) and is not forwarded.
  - Distance to MA: none. Only distance to pivot level and to the 52-week high/low (computed for US, not forwarded).
  - MA slope: none.
- Correctness:
  - **US MACD is wrong:** the signal line is an EWM over a one-element series, so `macd_signal == macd` and `macd_histogram == 0` for every US stock (`yfinance_provider.py:720-723`):
    `macd_signal_series = pd.Series([macd]).ewm(span=9).mean().iloc[-1]`
    The US composite score then always takes the "bearish" MACD branch (`:890-894`), though the router does not forward that score.
  - **BIST EMA mislabeling:** `"ema_20": ma.get("ema_20") or ma.get("ema_12")` and `"ema_50": ma.get("ema_50") or ma.get("ema_26")` (`market_router.py:935-936`). The provider only computes EMA12/26 (`borsapy_provider.py:621-622`), so the LLM receives EMA12 labeled "ema_20" and EMA26 labeled "ema_50".
  - **Dropped Bollinger bands:** the router reads `bb_upper/bb_middle/bb_lower` (`market_router.py:921-923,971-973`). The BIST provider emits `bollinger_ust/orta/alt` (`borsapy_provider.py:697-699`). The US client reads `bollinger_ust` (`borsa_client.py:1398-1400`) while the US provider emits `bollinger_upper` (`yfinance_provider.py:751-753`). Bollinger therefore silently disappears for both stock markets, and `strip_nulls` hides the gap (`response_shaper.py:11-21`).
  - EMA seeding: US and crypto use pandas `ewm(span=n)` with the default `adjust=True` (weighted-average form, no SMA seed) (`yfinance_provider.py:690-691`; `coinbase_provider.py:490-491`; btcturk similar). BIST uses `adjust=False` (seeded with the first close) (`borsapy_provider.py:621-622,639-640`). Neither matches TA-Lib/TradingView's SMA seed. With ~125 daily bars, EMA26 is close to converged; EMA200 would not be.
  - RSI smoothing: **simple rolling mean of gains/losses (Cutler's RSI), not Wilder RMA**, in all four providers (`yfinance_provider.py:709-712`; `borsapy_provider.py:628-631`; `coinbase_provider.py:495-498`; `btcturk_provider.py:779-780`). Values differ noticeably from TradingView/broker RSI. Division by zero (no losses) gives `inf`, so RSI 100, which is acceptable.
  - ATR smoothing: N/A. ATR is claimed but not implemented.
  - Bollinger std: pandas `.std()`, sample (ddof=1), not the population std most platforms use (`yfinance_provider.py:731`; `borsapy_provider.py:650`). This is minor.
  - Warm-up period handling: length guards return `None` (`if len(close) >= 200 else None`), and the response shaper then removes the null keys. A missing SMA200 therefore **vanishes silently** with no "insufficient history" note.
  - **Not enough history fetched for long MAs:** US fetches `period="6mo"` (about 125 bars) while its comment claims that is "enough data for 200-day SMA" (`yfinance_provider.py:639-640`). BIST fetches `period="6ay"`, also about 125 bars at most (`borsapy_provider.py:606`). "6ay" is a Turkish token that is not in the repo's own whitelist of borsapy periods, and the repo's comment says borsapy silently falls back to about 30 bars for unknown periods (`borsapy_provider.py:24-31`). Whether borsapy accepts "6ay" is ❓; if it does not, SMA50 and the MACD signal are also degraded. **SMA200 is never available for any stock.** The US `year_high` uses `rolling(252)` on about 125 bars, giving NaN (`:666-667`, not forwarded).
  - NaN handling / serialization: US explicitly converts NaN to None (`yfinance_provider.py:694-700,747-755`). BIST passes raw numpy floats, guarded only by length checks (`borsapy_provider.py:618-622`). The markdown renderer prints NaN/inf as the strings "nan"/"inf" (`markdown_renderer.py:29-30`).
  - Truthiness bugs: `if rsi_14:` and `if macd and macd_signal:` treat 0.0 as missing (`borsapy_provider.py:666,674`). This is minor.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Classic daily pivots (PP, R1–R3, S1–S3), the current position between levels, nearest support/resistance and % distance (bist/us, opt-in `include_pivots`). Subject to the off-by-one-session issue above | ✅ `unified_mcp_server.py:542-554`; `market_router.py:1070-1151`; `borsapy_provider.py:720-811`; `yfinance_provider.py:1524+` |
| Candlestick patterns | ❌ | ❌ |
| Chart patterns | ❌ | ❌ |
| Divergences | ❌ | ❌ |
| Volume analysis (VWAP, OBV, volume profile) | US computes current volume vs 10/30-day averages (`yfinance_provider.py:758-777`), but it is not forwarded. No VWAP, OBV or profile. The scanner can filter on relative volume. The history path sanitizes "no volume published" to avoid fake zeros (`market_router.py:726-729,771-774`) | ✅ / ❌ |
| Relative strength vs index/sector | ❌ as an indicator. `compare_assets` compares period returns across assets in TRY and USD (`unified_mcp_server.py:1033-1098`). `get_sector_comparison` compares valuation multiples, not price RS | ✅ (return comparison only) |
| Signal scoring / composite rating | BIST: "AL/SAT/TUT" from RSI<30/>70 first, else MACD sign (`borsapy_provider.py:662-682`), surfaced as `rsi_signal` plus a Turkish `macd_signal` text (`market_router.py:941-946`). US: weighted score over RSI, MACD, SMA trends, cross and analyst rating (`yfinance_provider.py:873-952`), **computed but not forwarded** and biased bearish by the MACD bug | ✅ |
| Screener | US `screen_securities` via yfscreen (24 presets plus custom filters, equities/ETFs/mutual funds). BIST fundamental screener. BIST technical `scan_stocks` (22 presets plus a condition language, 14 BIST indices, 1d/1h/4h/1W) | ✅ `unified_mcp_server.py:870-1030`; `borsapy_scanner_provider.py:25-170` |
| Backtesting | ❌ | ❌ |
| Alerts | ❌ | ❌ |
| Chart images | ❌ (README images are screenshots of chats) | ❌ |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ for ETFs. TEFAS (Turkish mutual funds) has an asset-type allocation breakdown (`unified_mcp_server.py:1401-1404`), not security holdings | ❌ |
| Expense ratio | Only as a screener filter (`low_expense_etfs`: `annualreportnetexpenseratio < 0.2`). No per-ETF lookup | ✅ `yfscreen_provider.py:268-276` |
| AUM | Only as a screener filter (`fundnetassets > 10B`) | ✅ `yfscreen_provider.py:251-258` |
| NAV vs price (premium/discount) | ❌ | ❌ |
| Tracking error | ❌ | ❌ |
| Sector/country exposure | ❌ | ❌ |
| ETF overlap | ❌ | ❌ |

US ETFs (SPY, QQQ) work in TA and history through the yfinance pass-through, and `get_index_data` treats SPY/QQQ as "indices" (`unified_mcp_server.py:1688-1712`).

## 7. LLM / MCP tool design
- Tool count: **23** ✅ (enumerated `@app.tool` in `unified_mcp_server.py:253-1901`; asserted by `tests/test_tool_merges.py:36-45`). The README says 26/28 (`README.md:5,83,170`) and the server `instructions` and startup log say 28 (`unified_mcp_server.py:67,2141`), both stale. Migration mode replaces all 23 with 1.
- Tools:
  | Tool | Purpose | Inputs (enums in brackets) |
  |---|---|---|
  | `search_symbol` | Find tickers/funds/pairs | `query` (str ≥2), `market` [bist,us,crypto,fx,fund], `limit` 1–50 |
  | `get_profile` | Company/fund profile (+ Islamic compliance) | `symbol` str\|list≤10, `market` [bist,us,fund], `include_islamic` bool |
  | `get_quote` | Current price + P/E etc.; FX, metals, crypto | `symbol` str\|list≤10, `market` [bist,us,fx,crypto], `exchange` [btcturk,coinbase]? |
  | `get_historical_data` | OHLCV (auto-resampled >30 days) | `symbol` str\|list≤10, `market` [bist,us,fx,crypto,fund], `period` [1d…max] XOR `start_date`/`end_date` (regex), `exchange`?, `adjust` bool |
  | `get_technical_analysis` | SMA/EMA/RSI/MACD/BB + signals (+ pivots) | `symbol` str\|list, `market` [bist,us,crypto], `exchange`?, `timeframe` [1m…1W] (ignored), `include_pivots` bool |
  | `get_analyst_data` | Ratings, targets | `symbol` str\|list, `market` [bist,us] |
  | `get_earnings` | Earnings dates, EPS | `symbol` str\|list, `market` [bist,us] |
  | `get_financial_statements` | Balance/income/cash flow | `symbol`, `market`, `statement_type` [balance,income,cashflow,all], `period` [annual,quarterly], `last_n` 1–40 |
  | `get_financial_ratios` | Valuation/Buffett/health/advanced | `symbol`, `market`, `ratio_set` [5 values] |
  | `get_corporate_actions` | Dividends, splits, capital increases | `symbol`, `market`, `year` |
  | `get_news` | KAP news list/detail | `symbol` (regex) or `news_id` (URL, SSRF allow-listed), `limit`, `page` |
  | `screen_securities` | US/BIST screener | `market`, `preset` [24], `security_type` [equity,etf,mutualfund,index,future], `custom_filters` list, `limit` 1–250, `help` |
  | `scan_stocks` | BIST technical scanner | `index` [14 BIST indices], `condition` str, `preset` [22], `timeframe` [1d,1h,4h,1W], `help` |
  | `compare_assets` | Cross-asset returns in TRY+USD | `assets` list 1–10, `start_date`, `end_date`, `base_currency` [TRY,USD], `initial_amount` |
  | `get_sector_comparison` | Sector peers and multiples | `symbol` str\|list, `market` [bist,us] |
  | `get_crypto_market` | Ticker/orderbook/trades/info/OHLC | `symbol` (regex), `exchange`, `data_type` [5] |
  | `get_economic_calendar` | Macro events | `country` [7], `importance` [high,medium,low], `period` str |
  | `get_bond_yields` | TR 2/5/10Y yields | `country` [TR] |
  | `get_fund_data` | TEFAS fund data/compare/regulations | `symbol`, `data_type` [fund,regulations], flags, dates |
  | `screen_funds` | TEFAS fund screener | `fund_type` [YAT,EMK], `category`, min returns, `sort_by` [6], `limit` |
  | `get_index_data` | Index value (+ components) | `code` (regex), `market` [bist,us], `include_components` |
  | `get_macro_data` | Inflation TR/US/EU + calculator | `data_type`, `region`, `inflation_type`, dates/years/months, `basket_value`, `limit` |
  | `get_evds_data` | TCMB EVDS catalog/series | `action` [11] + per-action params, `frequency`/`aggregation`/`formula` enums, `limit` ≤5000 |
- Schema quality: **very good** overall.
  - `Annotated` + `Field` with `Literal` enums that are narrowed per tool to the markets each tool really serves. The comment explains why: "a wide enum plus a runtime rejection trades a schema error the model cannot make for a runtime error it cannot see coming" (`unified_mcp_server.py:70-83`).
  - Also: ge/le bounds, date regexes, `examples`, docstrings with examples, `title`, and `readOnlyHint/idempotentHint/openWorldHint` annotations.
  - Up-front validators enforce mutually exclusive params (`:202-221`) and the EVDS action→required-param map (`:166-199`).
  - Flaws: `get_technical_analysis` advertises a `timeframe` enum that is never honored. The `search_symbol` market description lists `crypto_tr`/`crypto_global` while the enum says `crypto` (`:267-269`). "Max 10" symbols is not enforced on the TA path (no check found).
- Output format:
  - Every tool returns **compact Markdown**: `key: value` lines, `##` headings for nested dicts, and homogeneous lists as TSV code blocks (`markdown_renderer.py:52-133`).
  - Nulls are stripped recursively (`response_shaper.py:11-21`). Warnings render as `> Not:` blockquotes. Floats are capped at 4 decimals (2 for ratio-like keys).
  - TA output is a summary of last values plus labels (no series).
  - History is downsampled to ≤300 points with a guidance note, keeping the last point exact (`response_shaper.py:71-99`). It is also resampled to W/ME/QE beyond 30 days, with an explicit "These are NOT daily candles" warning (`market_router.py:758-769`). That warning tells the LLM to "pass an explicit start_date/end_date range" for daily bars, but date-range mode is resampled by the same day-count rule (`borsapy_provider.py:238-249,285-290`; `yfinance_provider.py:203-215,248`), so the advice is wrong.
- Typical response size (method: count rendered lines × ~8–10 tokens/line; TSV rows × ~25–30 tokens):
  - `get_technical_analysis` single symbol: ~20 lines ≈ **150–250 tokens**; +~100 with pivots; 10 symbols ≈ 1.2–1.5k.
  - `get_historical_data`: 1mo daily ≈ 21 rows ≈ **~700 tokens**; 1y comes back as ~13 monthly rows ≈ 400 tokens; hard cap 300 rows ≈ 8–9k tokens.
- MCP resources / prompts / structured output: ❌ / ❌ / ❌. Every tool sets `output_schema=None` and returns a string (`unified_mcp_server.py:258,306,…`).
- Error messages useful to an LLM?: **Yes, among the best seen.**
  - `classify_tool_error` appends a "| Try: …" remedy: verify the symbol with `search_symbol`, retry on 429/timeout, or get an EVDS key (`unified_mcp_server.py:135-159`).
  - Empty results raise instead of returning "successful but empty" (`market_router.py:731-742,1048-1055`).
  - The Coinbase 350-candle cap is explained (`:657-669`).
  - The scanner rejects unknown fields with "Did you mean" suggestions and the valid SMA/EMA periods (`borsapy_scanner_provider.py:419-445`).
  - Ignored params produce warnings (`unified_mcp_server.py:224-241`).

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | 32 test modules plus conftest. Many are contract or regression tests (parameter enums, error contract, history contract, markdown renderer, SSRF, compare-assets arithmetic). Network tests are `@live` and excluded by default (`pyproject.toml` `addopts = "-m 'not live'"`). **No test checks any indicator value.** The only TA tests check that "rsi" and the pivot labels appear in text (`tests/test_tool_merges.py:50-62`) | ✅ |
| CI | ❌ no `.github/` workflows | ❌ |
| Typing | Tool signatures fully typed (`Annotated`, `Literal`, Pydantic `Field`). Providers mostly return untyped `Dict[str, Any]`. Many Pydantic models in `models/` (Turkish names). Ruff configured with rules aimed at swallowed exceptions (`pyproject.toml` `[tool.ruff.lint]`) | ✅ |
| Structure | Layers: server (tool surface, validation, shaping) → `MarketRouter` (3.8k lines, per-market branches) → `BorsaApiClient` (delegation, Turkish↔English key mapping) → providers. **The extra mapping layers are where the TA key-mismatch bugs live.** Leftovers: `database.py` (SQLAlchemy, unused by the server), Mynet methods stubbed as disabled (`borsa_client.py:526-537`) | ✅ |
| Docs | Turkish README (partly stale: tool counts, "FastMCP 2.14 … Background Tasks"; no background tasks found in code). `MIGRATION.md`. Detailed design specs and plans under `docs/superpowers/`. Unusually candid "why" comments in code | ✅ / 📄 |
| Logging | `logging.basicConfig` to a stream handler (stderr). Per-tool info logs, `logger.exception` on failures | ✅ `unified_mcp_server.py:52-60` |
| Error handling | Mixed. The server layer is good (ToolError with remedies). Providers often swallow into `{"error": str(e)}` dicts. Sync, blocking yfinance/borsapy calls run inside `async` functions without `to_thread`: `get_teknik_analiz` (`borsa_client.py:514-516,1377`) and `time.sleep` retries (`borsapy_provider.py:213`). These block the event loop, so the multi-ticker `gather` is effectively serial. `screen_funds` does correctly use `run_in_executor` (`unified_mcp_server.py:1551-1571`) | ✅ |
| Security | **TLS verification disabled process-wide:** `ssl._create_default_https_context = ssl._create_unverified_context`, `REQUESTS_CA_BUNDLE=''`, and `verify=False` on the shared httpx client (`unified_mcp_server.py:42-49`; `borsa_client.py:109`; `financial_ratios_provider.py:1188`). This enables MITM for every provider. Good: SSRF allow-list plus private-IP block for the `news_id` URL (`market_router.py:32-66`), null JSON-RPC id rejection patch (`unified_mcp_server.py:7-20`). No secrets in the repo (EVDS key from env). Public hosted HTTP endpoint with no auth (read-only data). Uvicorn `--forwarded-allow-ips='*'` (`Dockerfile`) | ✅ |

## 9. Verdict
- Strengths:
  - Excellent LLM-facing tool design: per-tool narrowed enums, mutually-exclusive-parameter validation, `| Try:` remedies in errors, warnings instead of silent drops, "did you mean" field suggestions, compact markdown/TSV output with null stripping and explicit downsampling notes.
  - Careful data-semantics thinking for returns: one adjustment basis (split-adjusted, no dividends) across markets, a FX-on-trade-day conversion in `compare_assets`, resampled bars relabeled to their last real observation, and an inferred `bar_interval` with a warning.
  - Free, keyless, broad coverage (BIST, US, crypto, FX, funds, macro), a hosted remote endpoint, and a real BIST technical scanner on TradingView-native indicators with 1h/4h/1W.
- Weaknesses:
  - The TA core is weak and partly broken:
    - US MACD signal = MACD, so the histogram is always 0 (`yfinance_provider.py:721`).
    - BIST EMA12/26 is labeled ema_20/ema_50 (`market_router.py:935-936`).
    - Bollinger is dropped for stocks by key mismatches.
    - RSI uses SMA smoothing, not Wilder.
    - ATR is claimed but absent.
    - SMA200 is never available (6 months of history).
  - The `timeframe` parameter is ignored for every market, including crypto despite the warning text. No intraday stocks, no MTF.
  - Unofficial data sources (Yahoo, TradingView websocket), process-wide TLS verification disabled, blocking I/O in async handlers, no CI, no indicator-value tests.
- Gaps: India and other markets (not designed for them), WMA/HMA/VWMA/DEMA/TEMA, crosses, MA distance and slope, ADX, Stochastic output, Supertrend/Ichimoku values, VWAP/OBV, divergences, patterns, MTF confluence, ETF holdings/premium.
- Design ideas worth reusing (ideas only):
  - Narrow each tool's enum to what it truly serves, and turn every silently ignored or contradictory parameter into a schema error or a visible warning.
  - Error strings with "| Try: <next action>" remedies. Raise on empty data instead of returning "successful_count: 1" with nothing.
  - Markdown key/value + TSV rendering with null stripping, 2/4-decimal formatting and "> Note:" warnings, a cheap and readable format for LLMs.
  - When resampling, relabel buckets with their last real bar date and report `bar_interval` plus raw count. Keep the last point exact when downsampling.
  - Declare one price-adjustment basis per output and state it in the tool description. Also note the fund-NAV-lags-by-a-day asymmetry.
  - Scanner condition language validated against a field whitelist with fuzzy suggestions.
- Mistakes to avoid:
  - Multiple dict-mapping layers with renamed keys (`bollinger_ust` vs `bollinger_upper` vs `bb_upper`). Use one typed result model end to end and test that every advertised field arrives.
  - Never compute a signal line from a scalar. Test indicator values against a reference library (TA-Lib/TradingView).
  - Fetch enough history for the longest lookback plus warm-up (SMA200 daily needs ≥ ~260 bars; weekly ~5 years). Report "insufficient history" rather than silently dropping the key.
  - Don't advertise a `timeframe` enum you don't honor. Don't relabel one MA period as another.
  - Pivots must use the last *completed* session, determined by timestamp, not by `iloc[-2]`.
  - Don't disable TLS verification globally. Don't run blocking SDK calls or `time.sleep` inside async tools.

## Matrix row
```json
{"repo": "saidsurucu/borsa-mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "fastmcp>=4.0.3 (locked 4.0.3, mcp 2.2.0)", "transports": "stdio, streamable HTTP (stateless)", "install": "uvx git+, Docker, hosted remote URL",
 "providers": "yfinance, borsapy (TradingView/IsYatirim/TEFAS), yfscreen, KAP/Mynet, BtcTurk, Coinbase, TCMB EVDS, FRED, World Bank, doviz.com", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "no", "india_daily": "unknown", "india_intraday": "no", "other_top10": "unknown",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "TA: 1d only (timeframe ignored); history: 1d auto-resampled W/ME/QE >30d; BIST scanner 1d/1h/4h/1W", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "yes", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 7, "indicator_engine": "hand-written pandas (rolling/ewm); TradingView-native for BIST scanner filters", "provider_indicators": "yes", "params_configurable": "no", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "no", "macd": "yes", "bollinger": "yes", "atr": "no", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "yes",
 "support_resistance": "yes", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "yes", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "yes", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 23, "output_style": "compact markdown (key: value + TSV tables), nulls stripped, warnings as blockquotes; TA = last-value summary + labels", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "TA ~150-250/symbol; history ~400-700 typical, cap ~9k",
 "tests": "yes", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "yes", "symbol_normalization": "yes", "adjusted_prices": "yes"}
```
Matrix caveats:
- `bollinger` is yes only for crypto; it is dropped for stocks.
- `ema` values are mislabeled for BIST.
- `adjusted_prices` is yes for history; BIST TA uses raw prices.
- `fallback_providers` covers fundamentals only, not prices.
- ADX, ATR, Stochastic, Supertrend, Ichimoku and VWMA exist only as BIST scanner filter fields (TradingView-native), with no values returned.
- `indicators_count` = 7 locally computed types: SMA, EMA, RSI, MACD, BB, Stochastic, pivots. Stochastic never reaches the output.
