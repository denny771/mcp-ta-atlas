# Code-search finds (light review, 2026-12-06)

Found by GitHub code search (`_raw/code_search.py`: 30 queries, 2,451 repos hit, 2,251 not already in `candidates.csv`). I cloned
the 192 strongest to `_repos_cs/` (shallow), scanned code for MCP use and TA functions (`_raw/code_search_scan2.py`), and read the
files below. Same depth as the Tier B notes: marks are ✅ verified in code, 📄 README/description only, ❓ unknown. Not installed or run.
Tiny repos (0 to 30 stars) are kept when they have a feature the Tier A set lacks.

## Worth knowing about

### harrydobbs/trader-mcp (0★, no license, created 2026-04-08, commit `f2887d8`)
- **The only server I found that combines free data, locally computed indicators, several timeframes in one call and an
  alignment verdict.** `multi_timeframe_analysis` fetches weekly (1y), daily (3mo) and hourly (5d) bars from yfinance, computes
  RSI14, SMA20/50, MACD histogram and ATR with `pandas_ta`, gives each timeframe a BULLISH/BEARISH/NEUTRAL bias from a 4-point
  vote, and returns STRONG_BULL / MODERATE_BULL / MIXED / MODERATE_BEAR / STRONG_BEAR. ✅ `src/trader_mcp/tools/analysis.py:323-420`
- Weaknesses: RSI below 40 counts as bullish and above 60 as bearish (a mean-reversion rule, undocumented in the output);
  the 50-bar average is shortened to `len - 1` bars on short histories (about 34 hourly bars from 5 days) with no warning; forming
  bars are included; no resampling; the alignment is a count of the three biases, with no weights. ✅ same lines
- Companion to the Alpaca MCP server: it contains no order tools itself but is built to feed one (`server.py` header). Also has
  risk sizing, market regime and trade-review tools (14 tools). ✅

### Shubhampm18/stock-agent-project, folder `Source-Code/indian-stocks-mcp` (0★, LICENSE file present, type not checked; created 2026-11-21, commit `cf280b3`)
- **Point-in-time design:** every tool takes `as_of`; rows after the cutoff are removed and an assertion fails if one leaks;
  adjusted close is rebuilt from corporate actions known at the cutoff, so a later split cannot change an earlier price;
  "as of tomorrow in IST" is rejected. ✅ `src/stock_analyst_mcp/data.py:1-12,58-75,222-309`
- India handling: bare `RELIANCE` becomes `RELIANCE.NS`, `.BO` must be explicit, and unknown symbols return "Did you mean" suggestions. ✅ `data.py:1-12,116`
- Every response carries `source`, `as_of` and `rows_used`. ✅ `server.py:67-85`. 7 tools, daily bars only; 24 h parquet cache. ✅
- Tests: 44 test functions, including leak tests (`tests/test_leak.py`) and split/dividend rebasing. ✅
- Indicators are plain pandas: RSI uses `ewm(alpha=1/14, adjust=False)` (Wilder, first-value seeded); ATR is a rolling mean (simple average, not Wilder); SMA200 only when 200 bars exist. ✅ `src/stock_analyst_mcp/technicals.py:9-81`
- "Unfinalised" handling drops placeholder rows (NaN or zero close), not an in-progress session bar. ✅ `data.py:191`, `tests/test_leak.py:114`

### altugikiz/bist100-mcp-trader (0★, no license, commit `954e6bb` 2026-12-02)
- Turkey (BIST100) via yfinance, 27 tools. Distinct ideas: `check_data_quality` returns PASS / PASS_WITH_WARNINGS / HARD_BLOCK from
  universe membership, NaN rate, look-ahead check on fundamental disclosure dates, peer availability and data freshness; session
  replay, human-review and evidence-bundle tools (from tool names). ✅ `src/mcptools/mcp_server.py:1506-1520`, tool list. No tests or CI found. Daily refresh script
  re-downloads rather than appends because auto-adjusted history changes retroactively. ✅ `scripts/refresh_data_2026.py:6`

### marketcalls/openalgo (3.1k★) MCP server, `mcp/mcpserver.py` (many copies of it exist on GitHub)
- India broker platform; self-hosted, needs a broker account, so I did not run it. The MCP file also has order tools
  (`place_order`, `place_options_order`, `cancel_all_orders` …), which your project excludes. ✅ `mcp/mcpserver.py:482-907`
- Research tools: one generic indicator tool that runs any `openalgo.ta` function with parameters (its docstring says 80+); a
  `multi_timeframe_analysis` that runs one indicator on several intervals (default 5m, 15m, 1h, D; 252 bars per interval) and returns
  the latest values with the bar count, with no verdict; screening; correlation and beta. ✅ `mcp/mcpserver.py:1722-2500`
- Idea: a registry-driven "any indicator" tool plus `bars` returned per timeframe.

## Other TA servers (less distinctive)
- **chen-star/stock_technical_indicator_mcp** (0★, MIT, `fd23134`, 2025-11): 14 tools on yfinance with the `ta` library (RSI, StochRSI,
  Williams %R, MACD, EMA, ADX, CCI, Bollinger, ATR, Keltner, Donchian, OBV, trend lines); fixed 1y/2y history; no tests. ✅ `src/server.py`, `src/indicators.py`
- **SigmaPilotAI/sigmapilot-mcp** (0★, license NOASSERTION, `5c07a37`, 2026-06): 18 tools on TradingView data (`tradingview-ta`,
  `tradingview-screener`): Ichimoku, Dow theory, VSA, Wyckoff, Elliott, Chan, harmonic and market-profile "analyzers", pivots,
  scanners; 65 test files and CI. Depends on the package that returned 404 on PyPI. ✅ `pyproject.toml:10-11`
- **pavel-rp/talib-mcp-server** (0★, `c1aea45`): 5 TA-Lib tools (rsi, macd, ema, sma, bbands), 2 test files. ✅
- **meet1785/tarding-skill**, `nse_server.py` (0★, no license, `be41e64`): a Claude "skill" bundle with a 6-tool NSE server (market status, indices,
  quote, indicators, Fibonacci, position sizing); no tests. ✅
- **firmmaple/a-share-mcp-server** (27★, `f508b50`, 2025-07) and **shouldnotappearcalm/a-share-mcp** (29★, `35d4080`, 2026-10): China A-share
  MCP servers on `baostock` (the second also lists `akshare`). Indicators not read. ❓
- **rgolabs/chart-mcp-python** (0★): 73 tools that build TradingView chart images through the Chart-IMG API; needs that service. 📄 `README.md`

## Surfaced, not reviewed
Platforms or crypto, forex and broker bridges where TA is a side part: OpenBB MCP extension (`openbb_platform/extensions/mcp_server`),
Open-Finance-Lab/AgenticTrading, Miasyster/QuantGPT, Jcstack/ashare-ai-analyst (A-share, multi-timeframe confirmation engine),
elidadutra187/nexus-trade-pro (`core/multi_timeframe.py`), bacha77/bias-trading-terminal, esolnguyen/trading-bot, ishan-parihar/metatrader-bridge,
DoRmAmMu1997/My-Algo-Trading-Code, dioschuarz/ai_utils (Brazil B3), DoanDuyLong212/opentrading-mcp (Vietnam), crypto servers
(`Aryanvirpsu/trading-terminal`, `CharafChnioune/tradingview-mcp`, `will21082/mcp-trading` and similar copies of tradingview-mcp servers).
The full hit list is in `_raw/code_search_hits.json`; scan results in `_raw/code_search_scan2.json`.
