# atilaahmettaner/tradingmcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `c442b0d 2026-12-02` (shallow clone in `_repos/atilaahmettaner__tradingmcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

> **Read this first: HEAD is not the TradingView server people know.** On 2026-12-02 (3 days before this review) commit `2b36b71` "Remove the tools that read TradingView data (#150)" deleted 26 of 39 tools, including `multi_timeframe_analysis`, `coin_analysis`, every scanner, `stock_screener` and the `tradingview-ta` / `tradingview-screener` dependencies (`CHANGELOG.md:31-44`). Then `c442b0d` renamed the package to `tradingmcp` 1.0.0. HEAD has 13 Yahoo/CoinGecko/Marketaux tools: no MTF, no indicator tool, no screener.
> Because the brief asks about the MTF tool, I also reviewed the **last commit with the TradingView code, `e107ad6` (2026-12-01)**. I fetched history into a scratch clone and ran nothing. Citations prefixed `e107ad6:` point to that commit (package path `src/tradingview_mcp/`). Citations without a prefix point to HEAD. The commit message gives no reason for the removal; ToS is not mentioned.
> Not read in depth: `e107ad6` `egx_service.py` (1,195 lines), `compute_stock_score` / `compute_trade_setup` / `compute_trade_quality` / Fibonacci in `indicators.py:836-1700`, `futures_*`, and HEAD `options_service.py`, `extended_hours_service.py`, `marketaux_service.py`, `bitcoin_market_service.py` (skimmed only; they are not TA).

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/atilaahmettaner/tradingmcp (homepage tradingmcp.ai) | tier_a_meta.json |
| License | MIT | `LICENSE`, tier_a_meta.json |
| Language | Python (3.10 to 3.13) | `pyproject.toml:6` |
| Stars / forks | 5,370 / 1,042 | (GitHub API, 2026-12-05) |
| Last commit | 2026-12-02 c442b0d "Rename the package… (1.0.0) (#152)" | tier_a_meta.json |
| Open issues / open PRs | 6 / 3 | tier_a_meta.json |
| Contributors | 26 | tier_a_meta.json |
| MCP SDK + version | `mcp[cli]>=1.14.0,<2`, using `mcp.server.fastmcp.FastMCP` | ✅ `pyproject.toml:29`, `src/tradingmcp/server.py:18` |
| Transports | stdio (default) + streamable-http, plus a `/health` route | ✅ `src/tradingmcp/server.py:411-488` |
| Install method | `pip install git+…` / `uvx --from git+…` / Docker (GHCR). The PyPI package is the old pre-removal release. | ✅ `Dockerfile:49-50`; 📄 `README.md:96`; commit `2b36b71` message |
| Remote hosting support | Yes: streamable-http, Docker binds `0.0.0.0:8000`, no auth layer in the repo. There is also a paid hosted version (tradingmcp.ai, $9 or $29.99 a month, with charts that are not in this repo). | ✅ `Dockerfile:50`; 📄 `README.md:14,50,85` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | **HEAD:** Yahoo Finance chart API v8 (unofficial `query1.finance.yahoo.com`), Yahoo options v7 with a cookie+crumb handshake, CoinGecko `/global`, Marketaux news. **e107ad6:** TradingView `scanner.tradingview.com` through `tradingview-ta>=3.3.0` and `tradingview-screener==3.0.0`, plus TradingView symbol-search, plus everything above. | ✅ `src/tradingmcp/core/services/backtest_service.py:30`, `options_service.py:51,92-99`, `bitcoin_market_service.py:26`, `marketaux_service.py:32`; `e107ad6:pyproject.toml:51-52`, `e107ad6:src/tradingview_mcp/core/services/screener_service.py:585` |
| Free or paid; free-tier limits | Yahoo and TradingView: free with no key. Marketaux: token required, free plan 100 requests/day; the code self-limits to 90/day. | ✅ `marketaux_service.py:9,53-58` |
| Official API or unofficial scraping (ToS risk) | **Unofficial throughout.** Yahoo v8/v7 endpoints are undocumented. The options path fakes a Chrome UA to pass Yahoo's anti-bot check (`options_service.py:62-68`). An optional Webshare rotating proxy (up to 250 sticky sessions) is described as getting past rate limits (`.env.example:20-24`, `proxy_manager.py:73-83`). The TradingView scanner is a private, undocumented endpoint hit without login. The code itself records TradingView "refusing" the hosted server's requests in bursts (`e107ad6:src/tradingview_mcp/core/services/screener_provider.py:566-572`). High ToS/fragility risk. I did not check the exact ToS clauses. | ✅ code; ❓ legal text |
| US daily / intraday | HEAD: daily + 1h through Yahoo (backtest, smart money), quote with 5-day range. e107ad6: 5m to 1M through TradingView. | ✅ `backtest_service.py:32-33`; `e107ad6:src/tradingview_mcp/core/utils/validators.py:7` |
| India (NSE/BSE) daily / intraday | HEAD: only by passing a Yahoo symbol (`RELIANCE.NS`) to backtest or smart money. There is no `.NS` mapping. e107ad6: NSE/BSE as TradingView venues (`india` screener, coinlists of 3,191 NSE and 4,770 BSE symbols), with NIFTY/BANKNIFTY/SENSEX aliases. | ✅ `smart_money_service.py:56-62`; `e107ad6:…/validators.py:127,189,239-241` |
| Other top-10 markets | HEAD: whatever Yahoo serves (pass-through). e107ad6: China (SSE/SZSE), HK, Taiwan (TWSE/TPEX), Euronext (Paris/Amsterdam/Brussels/Lisbon), Canada (TSX/TSXV), LSE, Xetra and others. **No Japan or Korea venue** in the TA tools; only `stock_screener(country="japan"/"korea")` covered them. | ✅ `e107ad6:…/validators.py:68-128`; `e107ad6:…/stock_screener_service.py:35-38` |
| Provider returns indicators natively? | HEAD: no, computed locally. e107ad6: **yes**. Every indicator came precomputed from TradingView's scanner columns (RSI, MACD, EMA/SMA 5..200, Stoch, ADX, CCI, ATR, pivots, Recommend.*). | ✅ `e107ad6:…/screener_provider.py:790-823` |
| Fallback between providers | No cross-provider fallback. e107ad6 had a venue fallback (KUCOIN→MEXC→…) and a stale-cache fallback. HEAD: direct request first, then the proxy. | ✅ `backtest_service.py:66-80`; `e107ad6:…/screener_service.py:543-548,766-778` |
| Symbol handling (AAPL, RELIANCE.NS, ^NSEI, 7203.T) | HEAD: raw Yahoo symbols pass through. Aliases cover only TAIEX→^TWII and spot metals→futures (`XAUUSD`→`GC=F`, flagged with a `note`). smart_money maps EGX→`.CA`, BIST→`.IS`, TADAWUL→`.SR`. e107ad6: `EXCHANGE:SYMBOL`, the prefix map, and Yahoo-suffix-to-TradingView conversion in `stock_prices`. | ✅ `src/tradingmcp/core/utils/validators.py:5-56`, `smart_money_service.py:43-62` |
| Adjusted vs unadjusted prices; corporate actions | HEAD backtest/smart money: OHLC scaled by `adjclose/close`, so prices are dividend+split adjusted, but only when Yahoo returns `adjclose` (daily). 1h bars stay split-adjusted only. e107ad6 TradingView: ❓ (the scanner's own convention). | ✅ `backtest_service.py:87-104` |
| Timezones; sessions; holiday calendars | Bar dates formatted in **UTC** (`datetime.fromtimestamp(ts, tz=utc)`). No exchange-timezone conversion, no session or holiday calendar. The extended-hours tool hardcodes US 9:30-16:00 ET logic. | ✅ `backtest_service.py:106`; 📄 `server.py:313-321` |
| Currency handling | The quote returns Yahoo's `meta.currency`, defaulting to "USD". There is no conversion. Backtest capital is labelled USD whatever the currency. | ✅ `yahoo_finance_service.py:143`, `server.py:192` |
| Caching | HEAD: none on Yahoo paths; Marketaux cached. e107ad6: 60 s fresh TTL + 6 h stale-while-error, LRU-bounded at 256 entries. | ✅ `e107ad6:…/screener_provider.py:115-120,251-304` |
| Rate-limit handling / retries | HEAD: one direct try, then the proxy; no backoff. e107ad6: a mature resilience layer: retries at 1 s and 4 s with ±20 % jitter, 2 calls in flight at most, 0.5 s spacing, a 15 s failure cooldown, a per-call 8 s deadline, a 30 s wall-clock budget for batched scans, `PARTIAL_DATA` envelopes, and an explicit "delayed" label on stale answers. | ✅ `backtest_service.py:66-80`; `e107ad6:…/screener_provider.py:88-120,307-412,555-663`; `e107ad6:…/screener_service.py:63-95,704-720` |

## 3. Timeframes & MTF
HEAD has **no MTF**. Everything below on MTF is about `e107ad6` (`multi_timeframe_analysis`).

| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | HEAD: `1d`, `1h` (backtest/smart money). e107ad6: `5m, 15m, 1h, 4h, 1D, 1W, 1M` plus aliases such as "24h"→1D. No 1m. | ✅ `backtest_service.py:33`; `e107ad6:…/validators.py:7-33` |
| Intraday history depth | HEAD: periods 1mo to 2y; 1h × 2y is near Yahoo's ~730-day cap. e107ad6: not applicable (snapshot values only, no bars returned). | ✅ `backtest_service.py:32` |
| Multi-timeframe in one call? | e107ad6: yes. 1W, 1D, 4h, 1h, 15m (fixed list, not configurable) in **one scanner POST** of about 470 columns (`col|1W`, `col|240`, …), ATR included. Earlier versions sent 10 requests and tripped throttling. | ✅ `e107ad6:…/screener_service.py:1148`, `e107ad6:…/screener_provider.py:754-824` |
| Higher TFs fetched natively or resampled? | Native. TradingView computes every timeframe server-side; nothing is resampled locally. | ✅ `e107ad6:…/screener_provider.py:790-791` |
| Timeframe alignment method | None needed and none done. All five TFs are one simultaneous snapshot of TradingView's per-resolution columns. Values are cut per TF by position (`values[i*len(keys):(i+1)*len(keys)]`) and rebuilt with `tradingview_ta.calculate`. | ✅ `e107ad6:…/screener_provider.py:811-823` |
| Current unfinished candle treatment | **Not handled.** Scanner values describe the current, forming bar of each TF: weekly RSI or EMA200 midweek, a 4h bar 10 minutes old. The per-TF "change" is the forming candle's `(close-open)/open` (`e107ad6:…/indicators.py:12-13,58`). Nothing flags bar completeness. A code comment in the consecutive-candles scan even claims it reads "ONE completed bar" (`e107ad6:…/screener_service.py:1042-1046`), which no code ensures. | ✅ (absence) |
| Lookahead-bias risk | MTF: none (a live snapshot, no history). HEAD backtest: the signal is evaluated on bar *i*'s close and filled at that same close (`backtest_service.py:142-147`), which is optimistic. Donchian was fixed to use the prior window (`:227-237`). The forming last bar is kept in backtests (no drop at `:97-112`). | ✅ |
| MTF summary / confluence output | Per TF: bias (Bullish/Bearish/Neutral → +1/-1/0), reasons, price, RSI, MACD state, EMA20/50/200, volume signal, structure. Totals: **unweighted sum** → FULLY ALIGNED / MOSTLY (|net|≥3) / LEAN / MIXED, plus confidence, a canned action ("STRONG BUY…"), and `divergent_timeframes` against the first available TF. See the correctness problems below. | ✅ `e107ad6:…/screener_service.py:1170-1273` |

**MTF correctness problems (e107ad6)**
1. **The 15m bias is always Neutral.** It requires `EMA9` (`e107ad6:…/indicators.py:807-814`). `EMA9` is not among tradingview_ta 3.3.0's default columns (verified by reading the library's `main.py` online: EMA5/10/20…, no EMA9 or VWAP), and the MCP adds only relative volume, average volume and ATR (`e107ad6:…/screener_provider.py:552,790`). So 15m always scores 0. "FULLY ALIGNED BULLISH/BEARISH" can therefore never fire while the 15m TF has data, because `all(s > 0)` fails (`e107ad6:…/screener_service.py:1225-1231`). The unit-test fixture has no EMA9 either (`e107ad6:tests/unit/services/test_multi_tf_alignment.py:27-34`), so this went unnoticed.
2. **VWAP is never present** for the same reason, so the 1h and 15m VWAP reasons (`e107ad6:…/indicators.py:797-801,815-819`) and the `vwap` block (`:333-339`) are dead code.
3. **The bias rule differs per TF, and RSI and MACD never move it.** 1W uses close vs EMA200; 1D uses the EMA50 vs EMA200 state; 4h uses close > EMA20 > EMA50; 1h uses close vs EMA20; 15m uses EMA9 vs EMA20 (`e107ad6:…/indicators.py:723-820`). RSI and MACD only add text. On 4h both MACD states are labelled "early reversal signal" (`:779-782`).
4. **No higher-TF weighting.** 15m counts as much as 1W. If only one TF returns data, a single +1 is reported as "FULLY ALIGNED BULLISH, Very High" (`all()` over a 1-element list).
5. Fixed in 0.9.0 (good regression lesson): scores used to shift onto the wrong TF key when one TF failed. They are now (tf, score) pairs (`e107ad6:…/screener_service.py:1171-1193`).

## 4. Indicators
- **Full list (HEAD, local, hand-written in pure Python, `core/services/indicators_calc.py`; no TA library):** SMA(n) → plain rolling mean (`:41-46`). EMA(n) → SMA seed, k=2/(n+1) (`:25-36`). RSI(14) → Wilder (`:51-87`). Bollinger(20, 2σ) → population σ (`:92-111`). MACD(12,26,9) → signal = EMA of the non-None MACD values (`:116-151`). ATR(14) → Wilder, SMA-seeded (`:156-185`). Supertrend(10, 3) (`:190-244`). Donchian(20) (`:249-268`). Inline in backtests: Keltner upper = EMA20 + 2·ATR14 (`backtest_service.py:266-289`). Smart-money (`smart_money_service.py`): MCDX-style RSI(50/40/14) rescaled to 0-20 (`:67-123`); "banker fund" oscillator = EMA13 of the 34-bar stochastic of (2C+H+L+O)/5 (`:128-189`); CMF(20), MFI(14) single-window, OBV 20-bar net normalised by volume, up/down volume ratio, averaged into a 0-100 score (`:194-275`). **Params are not configurable from MCP.** Indicators are not exposed as a tool; they live only inside backtests and smart money. The docstring advertises ADX (`indicators_calc.py:15`), which is ❌ not implemented.
- **e107ad6 (provider):** about 22 TradingView-computed indicators surfaced by `extract_extended_indicators` (`e107ad6:…/indicators.py:84-559`): RSI (+RSI[1] direction), SMA 10/20/30/50/100/200, EMA 10/20/30/50/100/200 (EMA9 is requested but always null), ATR, MACD, BB, Stoch K/D, StochRSI K, ADX ±DI, CCI20, W%R, AO, Momentum, PSAR, Ichimoku base line only, HullMA9, VWMA, UO, classic pivots, TradingView Recommend.All/MA/Other. Fixed TradingView defaults, not configurable. Mislabel: "OBV" is just the current candle's close vs open (`:114-123`).
- **Moving averages:** HEAD: SMA, EMA (+ crosses inside the `ema_cross` and `triple_ema` strategies, `backtest_service.py:184-199,292-315`). e107ad6: SMA, EMA, HullMA9 and VWMA from the provider. WMA, DEMA and TEMA are ❌. "Golden/Death Cross" is reported as a **state** (SMA50 > SMA200), not a cross event (`e107ad6:…/indicators.py:154-158,198-202`). MA slope is ❌. Price-vs-MA distance appears only as a risk warning, `|close-SMA20|/SMA20 > 5 %` (`e107ad6:…/multi_agent_service.py:108-113`). No general distance metric.
- **Correctness:**
  - EMA seeding: SMA of the first n values, then recursive. Matches TradingView/TA-Lib convention ✅ `indicators_calc.py:31-35`.
  - RSI smoothing: Wilder RMA, seeded with the SMA of the first 14 gains and losses ✅ `indicators_calc.py:66-85`. `avg_loss==0` → 100.
  - ATR smoothing: Wilder, seeded with the SMA of the first 14 TRs. The first TR starts at bar 1, so no H-L-only first bar ✅ `indicators_calc.py:169-183`.
  - Warm-up period handling: leading `None` values; strategies skip `None`. Per-strategy warm-up table for walk-forward, where test slices run warm on earlier history and too-short folds are flagged `insufficient_data` ✅ `backtest_service.py:334-344,778-791,886-900`.
  - Enough history for long MAs: HEAD SMA200 strategies refuse fewer than 220 bars and advise `period='1y'/'2y'` ✅ `backtest_service.py:55-57,638-641`. 1y daily is about 250 bars, which is enough. There is no weekly path. In e107ad6, TradingView computes server-side with its own full history, so weekly EMA200 is fine for listed symbols but null for young listings (bias then becomes Neutral).
  - NaN handling / serialization: Python `None` → JSON null. `profit_factor` can be `float("inf")` (`backtest_service.py:511`). How FastMCP serializes that (`Infinity`, null or an error) is ❓. e107ad6 ATR: NaN is converted to None (`e107ad6:…/screener_provider.py:919-921`).

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | HEAD ❌. e107ad6: nearest S/R taken from TradingView classic pivot columns `Pivot.M.Classic.*`, with distance %. The trade setup also uses Fibonacci pivots and EMAs as levels. | ✅ `e107ad6:…/indicators.py:562-603,1232-1250` |
| Candlestick patterns | HEAD ❌. e107ad6: no named patterns. There is a single-bar body/range + momentum "pattern score". `consecutive_candles_scan` ignores `candle_count` and inspects one bar (it says so in `basis`). The "multi-timeframe" `advanced_candle_pattern` reads one TF plus the *daily* RSI column, and `pattern_length` is unused. | ✅ `e107ad6:…/screener_service.py:367-439,465-475,1042-1047` |
| Chart patterns | ❌ | searched `pattern`, `head`, `triangle` |
| Divergences | ❌. Only a "volume divergence" text flag (high volume, low price move). | ✅ `e107ad6:…/scanner_service.py:322` |
| Volume analysis (VWAP, OBV, volume profile) | HEAD: CMF, MFI, OBV 20-bar net, up/down volume (smart money only). e107ad6: TradingView relative volume (10-bar); VWAP is dead code (see §3); no volume profile. | ✅ `smart_money_service.py:194-275` |
| Relative strength vs index/sector | ❌ | searched |
| Signal scoring / composite rating | HEAD: smart-money consensus votes (`smart_money_service.py:318-336`) and a walk-forward robustness verdict. e107ad6: Bollinger rating from -3 to +3, MTF alignment, a "multi-agent debate" (three heuristic score functions, no LLM agents, `e107ad6:…/multi_agent_service.py:25-120`), a 100-point stock score and a trade-quality score (EGX-oriented). | ✅ |
| Screener | HEAD: only `egx_smart_money_scanner` (EGX index constituents, Yahoo, 8 threads). e107ad6: whole-exchange scans in one scanner request per 5,000 symbols (top gainers/losers, BB squeeze, rating, volume breakout, smart volume) and `stock_screener` (country, share type, up to 2,000 rows, server-side sort). | ✅ `smart_money_service.py:364-426`; `e107ad6:…/screener_service.py:103-108,111-194` |
| Backtesting | ✅ Strongest part of HEAD. 9 strategies, costs on both sides, buy-and-hold benchmark charged the same costs, per-bar mark-to-market drawdown and Sharpe, forced exit flagged, walk-forward with warm slices, ranking that never crowns a zero-trade strategy, explicit caveat that no parameters are optimised. Limits: long-only, fills at the signal bar's close, fixed default params (the RSI strategy uses 40/60, not 30/70). | ✅ `backtest_service.py:118-344,412-561,682-773,794-992` |
| Alerts | ❌ | searched |
| Chart images | ❌ in repo. The hosted product draws charts (📄 `README.md:30`). | — |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | searched `holding` |
| Expense ratio | ❌ | |
| AUM | ❌ | |
| NAV vs price (premium/discount) | ❌ | |
| Tracking error | ❌ | |
| Sector/country exposure | ❌ | |
| ETF overlap | ❌ | |
ETFs are only quotable (`yahoo_price`; SPY/QQQ/GLD in `market_snapshot`, `yahoo_finance_service.py:186`). e107ad6 mapped NYSE Arca ETFs to the `AMEX:` prefix (`e107ad6:…/validators.py:94-97,145-147`).

## 7. LLM / MCP tool design
- **Tool count:** **13 at HEAD** (`src/tradingmcp/server.py`; grep shows 14 `@mcp.tool` hits, one of them in the module docstring). **39 at e107ad6** plus 1 resource `exchanges://list`.
- **Tools at HEAD (name → purpose → inputs):**

| Tool | Purpose | Inputs |
|---|---|---|
| smart_money_analysis | MCDX + banker oscillator + volume composite | symbol, exchange="EGX", period="6mo", interval="1d" |
| egx_smart_money_scanner | rank EGX index constituents | index="EGX30", limit=10, period="6mo", min_score=0 |
| market_sentiment | Marketaux entity sentiment | symbol, category="all", limit=20 |
| financial_news | Marketaux headlines | symbol=None, category="stocks", limit=10 |
| backtest_strategy | 1 of 9 strategies | symbol, strategy, period="1y", initial_capital, commission_pct, slippage_pct, interval="1d", include_trade_log, include_equity_curve |
| compare_strategies | all 9, leaderboard | symbol, period, initial_capital, interval |
| walk_forward_backtest_strategy | train/test folds + robustness | symbol, strategy, period="2y", capital, costs, n_splits=3, train_ratio=0.7, interval |
| yahoo_price | quote | symbol |
| market_snapshot | 14 fixed instruments | — |
| bitcoin_market_pulse | CoinGecko dominance + risk label | — |
| stock_extended_hours | pre/post-market | symbol |
| stock_options_chain | full chain for one expiry | symbol, expiry=None |
| stock_options_unusual_activity | V/OI ranking | symbol, top_n=10, min_volume=100, expiries=4 |

  e107ad6 additional 26 tools: top_gainers, top_losers, bollinger_scan, rating_filter, coin_analysis, consecutive_candles_scan, advanced_candle_pattern, volume_breakout_scanner, volume_confirmation_analysis, smart_volume_scanner, multi_agent_analysis, egx_market_overview, egx_sector_scan, egx_sector_scanner, egx_index_analysis, egx_stock_screener, egx_trade_plan, egx_fibonacci_retracement, multi_timeframe_analysis (symbol, exchange="KUCOIN"), combined_analysis, futures_market_overview, futures_top_movers, futures_category_snapshot, futures_watchlist, stock_screener, stock_prices (`e107ad6:src/tradingview_mcp/server.py:134-1219`).
- **Schema quality:** plain Python types with defaults. **No enums.** Strategies, periods and timeframes are listed only in docstrings and validated at runtime with a list of valid values (`backtest_service.py:618-623`). Docstrings are LLM-oriented and good: they say when to use a tool, name the non-existent tools that LLMs hallucinated ("there is no get_technical_analysis", `e107ad6:…/server.py:241-243`), and give examples. Every tool has `ToolAnnotations` (readOnlyHint, destructiveHint=False, openWorldHint) ✅ `server.py:77` etc.
- **Output format:** nested dicts mixing raw numbers with interpretation labels and canned advice. MTF and multi-agent tools return imperative text such as "STRONG BUY - …", which is a recommendation tone despite the disclaimer. Backtests return metrics plus `warnings` and `caveat` strings.
- **Typical response size** (estimated as fields × ~4 tokens + text strings): `backtest_strategy` with defaults is ~40 scalars + 5 recent trades × 8 fields ≈ 0.7-1k tokens; with trade_log and equity_curve on 2y it can reach 5-10k. `compare_strategies` is 9 rows × 11 ≈ 1-1.3k. `smart_money_analysis` (3 series tails × 10 values + ~25 fields) ≈ 0.8k. e107ad6 `multi_timeframe_analysis` (5 TFs × ~15 fields + reason strings + rules) ≈ 1.5-2k. `coin_analysis` ≈ 2-3k. `stock_screener` at its max of 2,000 rows × 12 fields ≈ 100k+ (there is a `compact` flag). `stock_options_chain` (100-300 contracts × 9) ≈ 5-15k, with no truncation (`options_service.py:237-250`).
- **MCP resources / prompts / structured output:** HEAD: none of the three. e107ad6: one resource (`exchanges://list`), no prompts, and no `outputSchema` (return types are `dict` or `list[dict] | dict`).
- **Error messages useful to an LLM?** Yes, this is a highlight. There is a typed envelope `{"error":{"code","message",retryable,retry_after_s,…}}` with stable codes (`core/errors.py:28-77`). `SYMBOL_NOT_FOUND` lists the venues that do list the symbol (`e107ad6:…/screener_service.py:646-701`). There are `PARTIAL_DATA` envelopes, "delayed" labels with `data_age_seconds` for stale data, and notes when metals are routed to futures. HEAD backtests still return the older flat `{"error": "<string>"}` (`backtest_service.py:619`), so the style is inconsistent.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | 17 unit test files at HEAD (72 at e107ad6). They are regression-style: metrics, ranking, walk-forward, Donchian off-by-one, stale quote, error envelopes, async offload. **No test checks RSI/EMA/ATR/MACD values against reference values.** Smart-money tests check direction only. | ✅ `tests/unit/services/test_smart_money.py:47-65`, `test_backtest_metrics.py:50-62` |
| CI | GitHub Actions: pytest on Python 3.10 to 3.13; Docker publish gated on tests; MCP Registry publish via OIDC | ✅ `.github/workflows/test.yml`, `publish-image.yml`, `mcp-registry-publish.yml` |
| Typing | Type hints throughout; no mypy or pyright config | ✅ |
| Structure | Thin routing `server.py` → `core/services/*` → `core/utils`. Clean. A blanket wrapper offloads every sync tool to a thread so it does not block the event loop. | ✅ `server.py:1-10,441-460` |
| Docs | README (heavy marketing for the hosted product), INSTALLATION, CHANGELOG (very candid about bugs), CONTRIBUTING, SECURITY | 📄 |
| Logging | `print(..., file=sys.stderr)` only (stdout is kept clean for stdio) | ✅ `e107ad6:…/screener_provider.py:521-527` |
| Error handling | Most tools use try/except → envelope. Some tools (backtests, sentiment) have no wrapper but return error dicts. | ✅ |
| Security (API keys, secrets in repo, risky deps, network exposure) | No secrets committed (`.env.example` holds placeholders). The proxy credentials come from env and are URL-encoded. Risks: the Docker image binds 0.0.0.0 with no auth. `proxy_manager` loads `.env` from a path relative to the package (`proxy_manager.py:30-35`). The deliberate UA spoofing and rotating proxies for scraping are a ToS concern. | ✅ |

## 9. Verdict
- **Strengths:** (1) Excellent operational lessons, all in code: TradingView throttling handled with a single request for all timeframes, a 60 s cache plus 6 h stale-while-error, a refusal cooldown and per-call deadlines, and stale answers that say so ("delayed", `data_age_seconds`). (2) A typed, LLM-oriented error envelope (`retryable`, `retry_after_s`, the venues that list a symbol, `PARTIAL_DATA`). (3) An honest, well-tested backtest design: costs on both sides, a benchmark charged the same costs, mark-to-market drawdown, warm walk-forward slices, zero-trade strategies that cannot win, and an explicit caveat.
- **Weaknesses:** (1) The current release dropped all TA, MTF and screeners, so the repo star count describes code that is gone. (2) It depends entirely on unofficial endpoints (Yahoo with UA spoofing and a rotating proxy; previously the TradingView private scanner). (3) The MTF confluence was shallow and partly broken: a single rule per TF, an unweighted sum, 15m always Neutral because EMA9 is missing, VWAP dead code, forming bars treated as final.
- **Gaps:** no indicator tool at HEAD; no configurable indicator params; no WMA/DEMA/TEMA, MA slope or proper price-to-MA distance; no unfinished-candle policy; no exchange timezones or calendars; no ETF data; no relative strength; no reference-value tests.
- **Design ideas worth reusing (ideas only):** fetch all timeframes in one upstream request when the provider allows it; return (tf, score) pairs, not positional lists; stale-while-error with an explicit age label; refuse SMA200 work when there are fewer than about 220 bars and say how to fix it; per-strategy warm-up tables; docstrings that name the tools LLMs hallucinate and say which sibling tool to use; `readOnlyHint` annotations; offload every sync tool off the event loop; flag substitutions in the result (spot metal → futures, venue fallback).
- **Mistakes to avoid:** relying on a provider's undocumented column set without checking that every field you read exists (EMA9/VWAP); an unweighted vote across timeframes, with "fully aligned" possible from one timeframe; different bias rules per timeframe that ignore momentum; treating the forming candle as a closed bar; labelling states as "crossovers"; calling close vs open "OBV"; canned "STRONG BUY" text; building a product on scraped data that can disappear overnight (it did, in #150).

## Matrix row
```json
{"repo": "atilaahmettaner/tradingmcp", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp[cli]>=1.14,<2 (FastMCP)", "transports": "stdio, streamable-http", "install": "pip/uvx from git, Docker (PyPI = old release)",
 "providers": "Yahoo Finance (unofficial), CoinGecko, Marketaux; TradingView scanner removed 2026-12-02", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "1d, 1h (HEAD); 5m-1M before removal", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 15, "indicator_engine": "hand-written pure Python (internal to backtest/smart-money)", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "yes",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "yes", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "yes", "ichimoku": "no", "obv": "yes", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "yes", "backtesting": "yes", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 13, "output_style": "nested dict, metrics + labels + canned verdicts", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "0.7-1.3k typical; options chain 5-15k",
 "tests": "yes", "indicator_value_tests": "no", "ci": "yes", "typing": "yes", "caching": "no", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "yes", "adjusted_prices": "yes"}
```
Notes on HEAD values: `screener` = EGX-only smart-money scanner; `obv` = 20-bar net OBV inside the smart-money composite; `ma_crossover` exists only as backtest entry rules; the India and other-market "yes" values mean a raw Yahoo symbol passes through.

Historical row for the last commit with TradingView code (`e107ad6`, 2026-12-01). It is a separate row so the MTF design can still be compared:
```json
{"repo": "atilaahmettaner/tradingmcp@e107ad6", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp[cli]>=1.14,<2 (FastMCP)", "transports": "stdio, streamable-http", "install": "pip/uvx (PyPI tradingview-mcp-server), Docker",
 "providers": "TradingView scanner via tradingview-ta/-screener (unofficial), Yahoo, CoinGecko, Marketaux", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "5m,15m,1h,4h,1D,1W,1M", "weekly_monthly": "yes", "mtf_one_call": "yes", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "yes",
 "indicators_count": 22, "indicator_engine": "provider (TradingView server-side) + hand-written backtest", "provider_indicators": "yes", "params_configurable": "no", "enough_history_long_ma": "yes",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "yes", "vwma": "yes", "dema_tema": "no", "ma_crossover": "yes", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "no", "adx": "yes", "stochastic": "yes", "supertrend": "yes", "ichimoku": "yes", "obv": "no", "pivots": "yes",
 "support_resistance": "yes", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "yes", "backtesting": "yes", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 39, "output_style": "nested dict, provider values + labels + canned advice", "structured_output": "no", "resources": "yes", "prompts": "no", "est_response_tokens": "1.5-3k single-symbol; screener up to 100k+",
 "tests": "yes", "indicator_value_tests": "no", "ci": "yes", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "yes", "adjusted_prices": "unknown"}
```
