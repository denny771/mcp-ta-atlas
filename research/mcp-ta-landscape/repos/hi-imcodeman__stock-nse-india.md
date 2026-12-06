# hi-imcodeman/stock-nse-india

> Reviewed inline (focused: MCP server, MCP tools, indicator helper, NSE session code), 2026-12-05. Commit `e3d3e5e 2026-05-27`. NOT read: REST/GraphQL routes, CLI, MCP AI client, memory manager.
> Marks: ✅ verified in code · 📄 README/docs only · ❌ absent · ❓ unknown.

## 1. Basics
MIT · TypeScript · 297 stars / 120 forks · 18 issues / 12 PRs · 7 contributors (`_raw/tier_a_meta.json`). Declares `@modelcontextprotocol/sdk ^1.17.5` (`package.json`) but the stdio server is hand-written JSON-RPC, protocol `2024-11-05` ✅ `src/mcp/server/mcp-server.ts:42-86`. stdio ✅. npm/source. 

## 2. Data layer
- nseindia.com and charting.nseindia.com web endpoints, with cookie warm-up and random User-Agent strings, sessions recycled after 10 uses/60 s ✅ `src/index.ts:90-260`. **Unofficial; designed to get past NSE's session checks: high ToS and breakage risk.**
- India (NSE) only. Free, no key. Unadjusted `chClosingPrice` is used for indicators ✅ `src/helpers.ts`; no corporate-action adjustment ❌ (splits/bonuses would distort MAs).
- History fetched in 66-day chunks in parallel ✅ `src/index.ts:711-731`. Trading/clearing holidays and market status tools ✅ `src/mcp/mcp-tools.ts`.
- Symbols are bare NSE codes (RELIANCE). No fallback provider ❌.

## 3. Timeframes & MTF
Indicators are daily only. Separate chart tool offers 1/5/15/30/60 min and daily candles ✅ `src/mcp/mcp-tools.ts:390-428`. No MTF, no resampling, no unfinished-candle handling ❌.

## 4. Indicators
Engine: `indicatorts ^2.2.2`. SMA/EMA (arrays of periods, default 5–200), RSI, MACD, Bollinger, Stochastic, Williams %R, ATR, OBV, CCI, MFI, ROC, A/D, VWAP ✅ `src/helpers.ts:130-182`.
**Correctness problems:**
1. **ADX is fabricated**: `new Array(closes.length).fill(0)` and returned as a real value ✅ `src/helpers.ts:174`.
2. **History window is `period` calendar days (default 200 ≈ 135 trading bars)** ✅ `src/helpers.ts:81`, `src/mcp/mcp-tools.ts:671`, yet SMA/EMA 200 are computed by default. In the library's current source, SMA averages whatever is available until the window fills, so "SMA200" is silently a ~135-bar mean (main-branch source of `cinar/indicatorts`; installed 2.2.2 behaviour ❓ not run).
3. `bb_std_dev`, `stochK/D`, MFI/CCI periods are accepted or declared but not passed to the library ✅ `src/helpers.ts:158-177`.
4. NaN/null values become `0` in full-series output ✅ `src/mcp/mcp-tools.ts:682`.
5. EMA seeds from the first value by default (library docs), unlike TA-Lib.
No crossover detection, MA slope or distance ❌.

## 5. Beyond / ETF
No S/R, patterns, divergences, scoring, screener on technicals, backtest or charts ❌. Option chain, gainers/losers, most active ✅. ETF-specific data ❌.

## 7. Tool design
32 tools ✅ `src/mcp/mcp-tools.ts`, mostly 1:1 wrappers of NSE endpoints. Responses are the raw NSE JSON, pretty-printed ✅ `mcp-server.ts:158`; historical data without a range pulls from listing date ✅ `src/index.ts:690-700`, which can be millions of tokens. Indicator tool defaults to latest values only (`show_only_latest: true`) — good. Empty resources/prompts. No outputSchema.

## 8. Engineering
Large unit + e2e test suites exist (`src/*.spec.ts`), typed, CI-style config; indicator values are not checked against a reference ❓ (helper body is marked `istanbul ignore`) ✅ `src/helpers.ts:74-93`. The optional AI client needs an OpenAI key.

## 9. Verdict
- Strengths: broad NSE coverage; holiday/market-status tools; latest-values-only default.
- Weaknesses: fake ADX; too little history; unofficial endpoints; unbounded raw responses.
- Reusable idea: expose exchange calendar/market status as tools; `show_only_latest` default.
- Avoid: placeholder indicator values; computing long MAs without checking bar count.

## Live test (added 2026-12-06; Node 26 portable)
- `package-lock.json` is out of sync with `package.json` (`npm ci` fails: dotenv missing), so I used `npm install` with scripts
  skipped. Builds in 25 s; 32 tools, about 2.2k tokens of descriptions. ✅
- `get_equity_technical_indicators` for RELIANCE and NIFTYBEES answered live (1.5-3 s, about 170 tokens); NSE did not block.
  Daily history for RELIANCE: 270 bars. The 1h chart call returned an empty list on a Sunday. ✅
- Compared with TA-Lib on the NSE closes the server itself serves (`_handson/ts_compare_nse.py`, RELIANCE, period 365):
  SMA 5-200, EMA 5-50, RSI14 (Wilder), MACD, Bollinger, Williams %R and ROC match to 0.01 or better. EMA100 and EMA200 differ by
  0.63 and 6.6 on a 248-bar window (seeding). ✅
- **ADX is 0 for every symbol, confirmed live** (TA-Lib: 31.8). Stochastic %D (23.8 vs 38.7) and ATR (29.04 vs 28.47) differ;
  CCI, MFI and OBV were not compared because their settings are unknown. ✅
- **`period` counts calendar days, and a 200-day period silently yields an "SMA200" over about 139 bars** (1288.61 returned;
  the mean of the last 200 calendar days is 1289.2; with `period: 365` it returns 1319.01 and TA-Lib gives 1319.01).
  No warning in the response. ✅ `src/helpers.ts:81`

## Matrix row
```json
{
 "repo": "hi-imcodeman/stock-nse-india",
 "license": "MIT",
 "lang": "TypeScript",
 "mcp_sdk": "hand-written JSON-RPC (sdk ^1.17.5 declared)",
 "transports": "stdio",
 "install": "npm/source",
 "providers": "nseindia.com web endpoints",
 "free_data": "yes",
 "official_api": "no",
 "us_daily": "no",
 "us_intraday": "no",
 "india_daily": "yes",
 "india_intraday": "yes",
 "other_top10": "no",
 "etf_support": "no",
 "index_support": "yes",
 "intervals": "1,5,15,30,60m, D",
 "weekly_monthly": "no",
 "mtf_one_call": "no",
 "resample_htf": "no",
 "unfinished_candle_handling": "no",
 "mtf_confluence": "no",
 "indicators_count": 15,
 "indicator_engine": "indicatorts",
 "provider_indicators": "no",
 "params_configurable": "yes",
 "enough_history_long_ma": "no",
 "sma": "yes",
 "ema": "yes",
 "wma": "no",
 "hma": "no",
 "vwma": "no",
 "dema_tema": "no",
 "ma_crossover": "no",
 "ma_slope": "no",
 "price_ma_distance": "no",
 "rsi": "yes",
 "rsi_wilder": "yes",
 "macd": "yes",
 "bollinger": "yes",
 "atr": "yes",
 "vwap": "yes",
 "adx": "no",
 "stochastic": "yes",
 "supertrend": "no",
 "ichimoku": "no",
 "obv": "yes",
 "pivots": "no",
 "support_resistance": "no",
 "candlestick_patterns": "no",
 "chart_patterns": "no",
 "divergence": "no",
 "volume_profile": "no",
 "relative_strength": "no",
 "signal_scoring": "no",
 "screener": "no",
 "backtesting": "no",
 "alerts": "no",
 "chart_images": "no",
 "etf_holdings": "no",
 "etf_expense_aum": "no",
 "etf_premium_discount": "no",
 "etf_overlap": "no",
 "tool_count": 32,
 "output_style": "raw JSON",
 "structured_output": "no",
 "resources": "no",
 "prompts": "no",
 "est_response_tokens": "latest indicators <1k; raw history unbounded",
 "tests": "yes",
 "indicator_value_tests": "no",
 "ci": "unknown",
 "typing": "yes",
 "caching": "no",
 "rate_limit_handling": "no",
 "fallback_providers": "no",
 "symbol_normalization": "no",
 "adjusted_prices": "no"
}
```
