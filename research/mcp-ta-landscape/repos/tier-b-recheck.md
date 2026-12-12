# Tier B re-check: does any reviewed repo combine all four features?

> Date: 2026-12-12. Covers the 24 reviewed Tier B repos ([part 1](tier-b-part1.md), [part 2](tier-b-part2.md)).
> Code was read in local shallow clones; nothing was installed or run. Paths are relative to each repo's root.
> ([Issue #2](https://github.com/denny771/mcp-ta-atlas/issues/2))

The four features, as in the report's executive summary:

1. free data (a key with a free tier counts, as it does in [matrix.csv](../matrix.csv));
2. indicators computed locally;
3. several timeframes in one tool call;
4. one combined verdict or score across those timeframes.

## Result

The earlier sentence ("24 reviewed Tier B did not either") was **wrong**. One repo meets all four, narrowly.

### Meets all four, narrowly: ajinkya-cs/rs-radar (commit `b59e0ed`)

One `find_signals` call (`src/rs_radar/server.py:130`) works like this:

- free data: Yahoo for stocks, CoinGecko and Binance for crypto (`src/rs_radar/providers/stocks.py:18-22`);
- local math on two bar sizes: 5, 15 and 60 minute momentum from 1-minute bars (`src/rs_radar/signals.py:92-144`), and
  EMA20, EMA50 and ATR on 1-hour bars for stocks, 4-hour for crypto (`signals.py:172-190`, `providers/stocks.py:45`);
- one verdict: a signal with a 0-100 confidence score and reasons is returned only when the 5-minute gates pass and the
  higher-timeframe trend is up (`signals.py:160-169`, `signals.py:208`, `src/rs_radar/scanner.py:156`).

Why it is narrow:

- It is a long-only momentum scanner, not an analysis of a symbol you choose. It returns nothing for a symbol that fails a gate.
- Stocks are a fixed list of about 100 large US names; tickers such as `RELIANCE.NS` are rejected (`providers/stocks.py:24-29`).
- The higher-timeframe EMAs include the still-forming bar (`signals.py:173-177`).
- It has no daily or weekly view in that verdict.

### Near misses

| Repo | Has | Misses |
|---|---|---|
| YoungCan-Wang/WyckoffTradingAgent (`234c340`) | `intraday_analysis` reads 1m, 5m and 15m bars in one call and scores them locally (`agents/engine_tools.py:73`, `core/intraday_analysis.py:418`) | Needs a TickFlow key; the README offers it as a paid data source (`README.md:327`) and I did not find whether a free tier serves minute bars. The 5m and 15m trends are small terms in a general strength score (`core/intraday_analysis.py:273`), not a per-timeframe verdict. Intraday only |
| Alorse/trading-cli | Five timeframes in one call, with alignment and divergent timeframes (`pkg/tools/mtf/mtf.go:22-69`) | TradingView computes the values (`pkg/client/tradingview.go:31-43`) |
| ankitjha67/TradingView-MCP (`a5acded`) | `multi_timeframe_analysis` over 1W, 1D, 4h, 1h and 15m (`src/tradingview_mcp/server.py:542`, `core/services/screener_service.py:1004`) | TradingView computes the values (`tradingview_ta`). Its local strategy engine is used by backtests (`core/services/backtest_service.py:513`), not by this tool |

### The other 20

| Repos | Why not |
|---|---|
| ravikant1918/mcp-server-upstox (`088715d`) | A daily plus hourly summary exists (`upstock_mcp/engines/context_engine.py:67`) but nothing calls it; the tools analyse one interval (`upstock_mcp/server.py:338`) |
| Tapetide-hq/nse-bse-indian-stock-market-data-mcp | All analysis runs on their server, so nothing is local; multi-timeframe support unknown |
| FinanceToolkit, financial-datasets, stock-sdk, aktools, agentic-trading-desk, fzn0x/idx, crypto-indicators-mcp, ta-lib-mcp-server, AStock-MCP, jquants-mcp, smc-mcp, quant-trader, mcp-stock-chart, edwiniac/mcp-finance, investing-com-mcp, mcp-massive, yfinance-ta-patterns, stock-research-mcp | No multi-timeframe read in one call |

## How far to trust this

- The last row rests on the light review notes plus a keyword search of each clone ("multi-timeframe", "mtf",
  "timeframes", and Chinese equivalents in three Chinese-language repos). It is not a full read of each repo.
- That search, and reading what it turned up, already changed one earlier mark (WyckoffTradingAgent had been marked as
  having no multi-timeframe read). Other marks could be wrong in the same way.
- The 34 unreviewed Tier B repos are not covered.
