# Open-source MCP servers for stock/ETF technical analysis: landscape report

Analysis date: 2026-12-05 (three repos, the TypeScript runs, the `pandas_ta` check and a GitHub code search added 2026-12-06). Scope: research only; nothing was built.
Basis for all "x of N" counts: **N = 25** deep-dived Tier A repos at their current commits ([matrix.csv](matrix.csv)).
`README-only` and `unknown` are never counted as "has it".
Detailed notes with file:line citations are in [repos/](repos/). Evidence summaries are in [_raw/](_raw/) and [_handson/accuracy.csv](_handson/accuracy.csv). Scripts, raw dumps and logs cited in the text (`_raw/*.py`, `_handson/*.py`, `_handson/results/`) are **not in this repository**; see the [research README](README.md).

## 1. Executive summary

**State of the landscape.** Many servers, little depth. Of 2,117 candidate repos, 25 made Tier A and 58 Tier B; a GitHub code search then surfaced 2,251 more repos, of which I read the strongest 11 ([notes](repos/code-search-finds.md)).
Most TA servers compute a daily-bar snapshot with fixed parameters on top of Yahoo or TradingView's unofficial
endpoints. In the 25: SMA, EMA and RSI are common (20, 20 and 19), but WMA/DEMA/TEMA appear in 3, HMA and VWMA in 1
each, MA crossover reporting in 5, multi-timeframe in one call in 4, and a multi-timeframe confluence result in 2.
Only 2 handle the unfinished candle, 6 test indicator values, and none reports price divergences.
**None of the 25 Tier A servers combines free data, locally computed indicators, several timeframes in one call and a
confluence output.** Among the 24 reviewed Tier B repos, one does, narrowly: ajinkya-cs/rs-radar, a long-only momentum
signal from 1-minute and 1-hour (crypto: 4-hour) bars ([re-check, 2026-12-12](repos/tier-b-recheck.md)). The other 34 Tier B repos were
not reviewed. GitHub code search also found one tiny repo that does ([harrydobbs/trader-mcp](repos/code-search-finds.md):
0 stars, no license, weekly/daily/hourly bias vote on yfinance data) with weak rules, so the gap is real but not empty.
Among the Tier A servers, the closest, momentum-mcp, reads RSI and MACD on five timeframes in one call, but TradingView
computes them and its alignment verdict is wrong when some timeframes are mixed.

**Correctness is the weak point.** Five servers use a simple average for RSI instead of Wilder smoothing; on identical
bars their RSI is up to 25.9 points from TA-Lib. One server returns an ADX that is always zero, another reports DX as
ADX, one can never produce SMA200 on one of its paths and another never returns it at all, one computes Supertrend
wrongly, one answers correlation questions from a hard-coded table, one swaps MACD signal and histogram, and two drop the
time of day from hourly bars. The always-zero ADX (stock-nse-india) was reproduced live on 2026-12-06.

**Unofficial sources can disappear.** tradingmcp (5k+ stars) removed 26 of its 39 tools, those that read
TradingView data, on 2026-12-02. On 2026-12-05 the `tradingview-screener` package returned 404 on PyPI and GitHub.
I do not know the reason for either, or whether they are related.

**Most worth studying** (for ideas, not code):

| Repo | Study it for | Main flaw |
|---|---|---|
| [wshobson/maverick-mcp](repos/wshobson__maverick-mcp.md) | Tested indicator math, calendar-validated price store, tool annotations | Daily only; rejects `.NS` (confirmed live) |
| [fiale-plus/tradingview-mcp-server](repos/fiale-plus__tradingview-mcp-server.md) | Multi-timeframe ranking, `{field, operator, value}` screen filters, structured output | TradingView only; no OHLCV, ratings not indicator values; ran live 4/4 on 2026-12-06 |
| [xang1234/stock-screener](repos/xang1234__stock-screener.md) | LLM-facing design: field dictionary, size budget, freshness stamps | Daily snapshot, not a TA server |
| [mphinance/momentum-mcp](repos/mphinance__momentum-mcp.md) | One-call multi-timeframe read; says why a long MA is missing | Verdict drops mixed timeframes; TradingView math; 101 tools |
| [Shubhampm18/stock-agent-project](repos/code-search-finds.md) (`indian-stocks-mcp`) | `as_of` on every tool, adjustment rebuilt as of the cutoff, leak tests, India symbol suggestions | Daily only; 0 stars; simple-average ATR |
| [aswathas/TradeMCP](repos/aswathas__TradeMCP.md) | Broad hand-written indicator set, India symbol resolver | Intraday timestamps cut to dates; wrong Supertrend (confirmed) |
| [atilaahmettaner/tradingmcp](repos/atilaahmettaner__tradingmcp.md) (older commit `e107ad6`) | Throttle handling, one request for all timeframes, typed errors | Current release has no indicator, MTF or screener tool |

**Biggest gaps your server can fill:** (1) honest multi-timeframe analysis (closed bars only, no lookahead,
explainable confluence); (2) a complete moving-average toolkit (all types, crosses with "bars since", slope,
distance); (3) provably correct indicators with stated conventions and warm-up; (4) India done properly
(NSE calendar, symbol resolution, ETF data) alongside US and other markets; (5) small, self-describing outputs.

**Recommendation in one line:** Python, official `mcp` SDK, TA-Lib as the calculation engine behind your own thin,
tested layer, Yahoo as primary data behind a provider interface with fallbacks, weekly/monthly resampled locally.

**One change to your plan to consider:** you intended to use provider indicators first. I recommend computing
locally by default (section 8 explains why). That is your call.

## 2. Comparison matrix

`Y` verified in code · `R` README only · `-` absent · `?` unknown. Multi-letter cells follow the header order.
`d/i` = daily/intraday, `W/M` weekly or monthly bars, `MTF` several timeframes in one call, `Conf` MTF confluence,
`DT` DEMA/TEMA, `ST` Supertrend, `Piv` pivots, `Scr` screener, `h/e` holdings / expense or AUM.
All 78 columns: [matrix.csv](matrix.csv) (it also has the historical `tradingmcp@e107ad6` row).

| Repo | Lang | US d/i | IN d/i | W/M | MTF | Conf | SMA EMA | WMA HMA VWMA DT | Cross Slope Dist | RSI/Wilder | MACD BB ATR | VWAP ADX Sto ST Ich OBV Piv | Scr | ETF info h/e | Value tests | Tools |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| [Alex2Yang97/yahoo-finance-mcp](repos/Alex2Yang97__yahoo-finance-mcp.md) | Py | YY | YY | Y | - | - | -- | ---- | --- | -/- | --- | ------- | - | -? | - | 9 |
| [Spoofkapoof/TradingViewMCPServer](repos/Spoofkapoof__TradingViewMCPServer.md) | Py | Y? | ?? | - | - | - | YY | ---- | --- | Y/- | YYY | YYY-Y-Y | - | -- | - | 33 |
| [ZhuLinsen/alphasift](repos/ZhuLinsen__alphasift.md) | Py | Y- | Y- | - | - | - | Y- | ---- | -YY | Y/- | Y-Y | ------- | Y | -- | - | 15 |
| [accelizero/stock_mcp](repos/accelizero__stock_mcp.md) | Py | YY | -- | Y | Y | - | -Y | ---- | --- | Y/Y | YYY | ------- | - | -- | - | 2 |
| [afthabvp/indian-market-mcp](repos/afthabvp__indian-market-mcp.md) | Py | -- | Y- | - | - | - | YY | ---- | --- | Y/- | YY- | Y-----Y | Y | -- | - | 79 |
| [alphavantage/alpha_vantage_mcp](repos/alphavantage__alpha_vantage_mcp.md) | Py | YY | -- | Y | - | - | YY | Y--Y | --- | Y/? | YYY | YYY--Y- | - | YR | - | 133 |
| [aswathas/TradeMCP](repos/aswathas__TradeMCP.md) | Py | -- | YY | Y | - | - | YY | ---- | --- | Y/Y | YYY | YYYYYYY | Y | -- | Y | 14 |
| [atilaahmettaner/tradingmcp](repos/atilaahmettaner__tradingmcp.md) | Py | YY | YY | - | - | - | YY | ---- | Y-- | Y/Y | YYY | ---Y-Y- | Y | -- | - | 13 |
| [ferdousbhai/investor-agent](repos/ferdousbhai__investor-agent.md) | TS | Y- | Y- | Y | - | - | YY | ---- | --- | Y/Y | YY- | ------- | - | -? | - | 7 |
| [fiale-plus/tradingview-mcp-server](repos/fiale-plus__tradingview-mcp-server.md) | TS | YY | YY | Y | Y | Y | YY | ---- | Y-Y | Y/? | --Y | YY----- | Y | -Y | - | 12 |
| [gadicc/yahoo-finance2](repos/gadicc__yahoo-finance2.md) | TS | YY | YY | Y | - | - | -- | ---- | --- | -/- | --- | ------- | - | -- | - | 12 |
| [hi-imcodeman/stock-nse-india](repos/hi-imcodeman__stock-nse-india.md) | TS | -- | YY | - | - | - | YY | ---- | --- | Y/Y | YYY | Y-Y--Y- | - | -- | - | 32 |
| [icharshal/india-market-mcp](repos/icharshal__india-market-mcp.md) | Py | -- | Y- | - | - | - | YY | ---- | --- | Y/- | YY- | ------Y | Y | -Y | - | 60 |
| [massive-com/mcp_massive](repos/massive-com__mcp_massive.md) | Py | YY | -- | Y | - | - | YY | ---- | --- | R/? | R-- | ------- | - | R? | Y | 3 |
| [mphinance/momentum-mcp](repos/mphinance__momentum-mcp.md) | Py | YY | YY | Y | Y | Y | YY | ---- | Y-- | Y/Y | YYY | -YY---- | Y | RR | - | 101 |
| [muxima127-arch/mcp-trading-research](repos/muxima127-arch__mcp-trading-research.md) | Py | -- | -- | - | - | - | YY | ---- | --- | Y/Y | --Y | ------- | - | -- | Y | 3 |
| [narumiruna/yfinance-mcp](repos/narumiruna__yfinance-mcp.md) | Py | YY | YY | Y | - | - | -- | ---- | --- | -/- | --- | Y------ | Y | YY | - | 15 |
| [phuihock/mcp-talib](repos/phuihock__mcp-talib.md) | Py | -- | -- | - | - | - | YY | Y--Y | --- | Y/Y | -Y- | ------- | - | -- | Y | 18 |
| [saidsurucu/borsa-mcp](repos/saidsurucu__borsa-mcp.md) | Py | Y- | ?- | Y | - | - | YY | ---- | --- | Y/- | YY- | ------Y | Y | -Y | - | 23 |
| [shahparthiv/chartink-mcp](repos/shahparthiv__chartink-mcp.md) | Py | -- | RR | R | R | - | RR | R--- | RRR | R/? | RRR | RRRRRRR | Y | -- | - | 5 |
| [twelvedata/mcp](repos/twelvedata__mcp.md) | Py | YY | ?? | Y | - | - | YY | Y--Y | --- | Y/? | YYY | YYYYYYY | - | YY | - | 27 |
| [vdalhambra/financekit-mcp](repos/vdalhambra__financekit-mcp.md) | Py | YY | YY | Y | - | - | YY | ---- | Y-- | Y/Y | YYY | -YY--Y- | - | -- | - | 17 |
| [whisperingotter29/tradingview-mcp](repos/whisperingotter29__tradingview-mcp.md) | Py | YY | YY | Y | Y | - | YY | -YY- | --- | Y/? | YY- | -YY-Y-Y | Y | -- | - | 6 |
| [wshobson/maverick-mcp](repos/wshobson__maverick-mcp.md) | Py | Y- | -- | - | - | - | YY | ---- | YYY | Y/Y | YYY | -YY---- | Y | -- | Y | 53 |
| [xang1234/stock-screener](repos/xang1234__stock-screener.md) | Py | Y- | Y- | - | - | - | YY | ---- | -YY | -/Y | -YY | ------- | Y | -- | Y | 10 |

Caveats: `Y` means the feature exists, **not that it is correct** (see section 7). tradingmcp's `Scr` is an
Egypt-only scanner. alphasift's technical fields were null in live US/India screens. whisperingotter29 could not be
installed on 2026-12-05. TradeMCP shows no US support because it is India-only by design, yet AAPL and SPY worked in
the live test. TradeMCP and financekit intraday bars carry dates but no times.
momentum-mcp's `MTF` and `Conf` cover only RSI and MACD computed by TradingView (see section 3); its requirements include
the package that returned 404. TradingViewMCPServer returns daily data when asked for `4h`.

## 3. Per-repo summaries

**Data layers and provider wrappers**
- [Alex2Yang97/yahoo-finance-mcp](repos/Alex2Yang97__yahoo-finance-mcp.md): 9 Yahoo tools, no indicators. Good option-chain trimming. Price history is uncapped and failures return `[]`.
- [narumiruna/yfinance-mcp](repos/narumiruna__yfinance-mcp.md): 15 tools, strong schemas, error codes and truncation metadata, ETF look-through. Indicators only inside chart images; its "VWAP" is not session VWAP.
- [gadicc/yahoo-finance2](repos/gadicc__yahoo-finance2.md): TypeScript Yahoo client with a 12-tool MCP. Validates provider responses. No indicators.
- [alphavantage/alpha_vantage_mcp](repos/alphavantage__alpha_vantage_mcp.md): official; 133 tools (about 33k tokens of schemas, note estimate). Good large-response preview policy. Free tier is 25 requests a day.
- [twelvedata/mcp](repos/twelvedata__mcp.md): official; 27 tools, one generic indicator tool covering 78 indicators, compact CSV. No license file found.
- [massive-com/mcp_massive](repos/massive-com__mcp_massive.md): official (ex-Polygon); 3 tools (search, call, SQL over stored results) front the whole API. Only SMA and EMA computed locally, EMA seeded with the first value. Accepts an API key as a tool argument.

**TA servers**
- [wshobson/maverick-mcp](repos/wshobson__maverick-mcp.md): 53 tools (38 without extras). Best-tested math and data integrity. Daily only, US and a few other markets, MA values not returned. VaR uses a hard-coded 2% volatility (`maverick/portfolio/risk.py:64-78`).
- [aswathas/TradeMCP](repos/aswathas__TradeMCP.md): India-first, 35 indicators, signals with notes. Intraday dates only (`src/trademcp/providers/yahoo.py:183`). Supertrend is wrong (section 7); the note also reports TSI, DeMark and tweezer errors (not re-checked). US analysis is benchmarked against NIFTY 50 without saying so.
- [vdalhambra/financekit-mcp](repos/vdalhambra__financekit-mcp.md): compact one-call daily snapshot using `ta`; fetches at least 1 year. No tests. Hourly history loses the time (`src/financekit/tools/technical.py:259`).
- [ferdousbhai/investor-agent](repos/ferdousbhai__investor-agent.md): TypeScript, local and Cloudflare entry points, 5 indicators, daily. No warm-up buffer.
- [saidsurucu/borsa-mcp](repos/saidsurucu__borsa-mcp.md): Turkey/US/crypto/funds. Excellent tool design and error remedies; weak TA (US MACD histogram always 0, `providers/yfinance_provider.py:721`; BIST SMA200 never computable).
- [Spoofkapoof/TradingViewMCPServer](repos/Spoofkapoof__TradingViewMCPServer.md): 33 tools on Alpha Vantage despite the name. Fetches only about 100 bars (no SMA200), maps `4h` to daily, returns hard-coded correlations (`tradingview_mcp/server.py:447-452`) and reports price gaps in the wrong direction (`tradingview_mcp/indicators/support_resistance.py:159-200`, reproduced).
- [phuihock/mcp-talib](repos/phuihock__mcp-talib.md): TA-Lib over inline price arrays. Registry pattern is clean; 3 of 18 tools broken (note).
- [muxima127-arch/mcp-trading-research](repos/muxima127-arch__mcp-trading-research.md): tiny, but validates input bars and **proves** no lookahead with prefix/perturbation tests. No data layer.

**Screeners**
- [fiale-plus/tradingview-mcp-server](repos/fiale-plus__tradingview-mcp-server.md): 13 timeframes in one request, weighted rank, cross operators, 40+ markets. Black-box provider values.
- [xang1234/stock-screener](repos/xang1234__stock-screener.md): precomputed, keyless, 12 markets incl. India. Its "8-point" trend template does not enforce the 52-week rules.
- [ZhuLinsen/alphasift](repos/ZhuLinsen__alphasift.md): YAML screens, source fallback and circuit breaker, session-aware cache. TA is thin; `diagnose_stock` fails with a `TypeError` for US/India (`alphasift/diagnose.py:433`, confirmed live).
- [shahparthiv/chartink-mcp](repos/shahparthiv__chartink-mcp.md): runs Chartink scan clauses (India). Needs your session cookie passed as a tool argument, so it goes through the model transcript.
- [whisperingotter29/tradingview-mcp](repos/whisperingotter29__tradingview-mcp.md): small MTF tool, no confluence computed, `1M` silently becomes 1 minute. Dependency unavailable on 2026-12-05.

**Multi-timeframe and India-focused**
- [mphinance/momentum-mcp](repos/mphinance__momentum-mcp.md): 101 tools (screens, TA, backtests, charts, options, ETF flows). `scan_analyze` reads RSI/MACD bias on 1h, 4h, 1d, 1w and 1 month with an alignment verdict, but one bullish plus four mixed timeframes returns "fully aligned bullish" (`mcp_server/scanline/tools.py:943`, reproduced).
- [atilaahmettaner/tradingmcp](repos/atilaahmettaner__tradingmcp.md): now 13 Yahoo/CoinGecko/news tools and backtests. Old MTF confluence was shallow and partly broken.
- [accelizero/stock_mcp](repos/accelizero__stock_mcp.md): native per-timeframe fetch plus TA-Lib. Needs a LongPort account; unadjusted prices; missing values printed as `0.0`.
- [afthabvp/indian-market-mcp](repos/afthabvp__indian-market-mcp.md): 79 tools, NSE with yfinance fallback. Simple-average RSI; SMA200 empty at default period.
- [icharshal/india-market-mcp](repos/icharshal__india-market-mcp.md): 60 tools; fixed 6-month daily TA, no SMA200, wrong endpoints in places.
- [hi-imcodeman/stock-nse-india](repos/hi-imcodeman__stock-nse-india.md): 32 tools, market-status tools. ADX is an array of zeros (`src/helpers.ts:174`).

**Code-search finds** ([notes](repos/code-search-finds.md), light review of 11 repos from 2,451 hits):
harrydobbs/trader-mcp (local weekly/daily/hourly alignment verdict on yfinance, mean-reversion RSI vote);
Shubhampm18/stock-agent-project (India, `as_of` cutoff with rebuilt adjustments and leak tests); altugikiz/bist100-mcp-trader
(Turkey, `check_data_quality` gate: PASS / WARN / HARD_BLOCK); marketcalls/openalgo (India broker platform; generic indicator
tool and one-indicator-per-timeframe tool, but it also has order tools); chen-star, SigmaPilotAI, pavel-rp and others (plain TA).
They are not in the matrix or the "x of 25" counts.

**Tier B** (light review, [part 1](repos/tier-b-part1.md), [part 2](repos/tier-b-part2.md)). Best ideas:
warm-up-widened fetching ([jquants-mcp](https://github.com/shigechika/jquants-mcp), [stock-sdk](https://github.com/chengzuopeng/stock-sdk));
dropping partial resampled buckets ([yfinance-ta-patterns](https://github.com/eminsk/yfinance-ta-patterns));
swings known only after confirmation ([smc-mcp](https://github.com/AkhileshSelvan/smc-mcp));
router tools plus discovery ([FinanceToolkit](https://github.com/JerBouma/FinanceToolkit), [aktools](https://github.com/akfamily/aktools));
family-weighted voting ([TradingView-MCP](https://github.com/ankitjha67/TradingView-MCP));
per-timeframe bias with "divergent timeframes" ([trading-cli](https://github.com/Alorse/trading-cli));
beta-adjusted relative strength and gap-aware series alignment ([rs-radar](https://github.com/ajinkya-cs/rs-radar));
India expectations such as delivery %, FII/DII flows and renamed-symbol search ([Tapetide](https://github.com/Tapetide-hq/nse-bse-indian-stock-market-data-mcp)).

### Benchmarks (closed source)
From the tool schemas of connectors attached to this research session; no tools were called
([notes](_raw/benchmarks_notes.md)).

- **Groww MCP:** 31 tools. TA-relevant: 17 indicators (SMA, EMA, DMA, RSI, MACD, Bollinger, Supertrend, VWAP, pivots, ATR,
  ADX, Williams %R, Stochastic, OBV, Keltner, Parabolic SAR, MFI) with configurable periods, one period per indicator
  per call; up to 10 instruments; `latest | summary | series` detail; coverage block; candlestick patterns; technical and
  ETF screeners (expense ratio, AUM, tracking error); market calendar tool. India only. No multi-timeframe tool.
- **Upstox MCP:** 17 tools in the connector seen, all account, holdings and order history. No candles, no indicators.
  (The connector's identity is inferred from its tool names.)
- **Yahoo Finance MCP:** chart, quote, quote summary (including ETF holdings and fund profile), search. Intervals 1m to 3mo,
  dividend and split events. No indicators, no screener.

What users will expect: latest value by default and series on request; global tickers; many intervals; calendar
awareness; ETF facts.

### Adjacent (not deep-dived)
Judged from repo descriptions only, code not read: [alpacahq/alpaca-mcp-server](https://github.com/alpacahq/alpaca-mcp-server)
(broker plus market data), [akfamily/akshare](https://github.com/akfamily/akshare) (China-centred data library),
[jackson-cmd/risk-aware-trading-agents](https://github.com/jackson-cmd/risk-aware-trading-agents) (idea: news backtests that
cannot see the future), [Bhala-Srinivash/nse-trading-skills](https://github.com/Bhala-Srinivash/nse-trading-skills)
(MTF and position sizing packaged as Claude skills), [stefanoamorelli/sec-edgar-mcp](https://github.com/stefanoamorelli/sec-edgar-mcp)
(filings), [staskh/trading_skills](https://github.com/staskh/trading_skills) (options). Code-reviewed adjacent ideas:
indicator plus signal pairs with one uniform schema ([crypto-indicators-mcp](https://github.com/kukapay/crypto-indicators-mcp));
plan, confirm, execute for anything with side effects ([quant-trader](https://github.com/zw008/quant-trader)).
All 273 are in [candidates.csv](candidates.csv).

## 4. Free data providers

"Tested" = probed from this machine on 2026-12-05. "Web" = vendor pages or third-party sources, not tested; limits change
often, so re-check before relying on them. Sources are listed in [_raw/providers.md](_raw/providers.md).

| Provider | Type | US | India | Other top markets | Daily depth | Free intraday | Free limits | Native indicators | ToS / reliability risk | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| Yahoo Finance | Unofficial | yes | `.NS` good; `.BO` broken for some large caps | `.SS .SZ .T .PA .AS .HK .TW .KS .TO` | decades | 1h ≈ 730 days; 1m ≈ 8 days | unpublished; throttles | no | **High**: personal use, can break | Tested |
| [Alpha Vantage](https://www.alphavantage.co/premium) | Official | yes | BSE; NSE limited | partial | 20+ yrs (full may be premium) | mostly premium | 25/day, 5/min | yes, 50+ | Low | Web |
| [Twelve Data](https://twelvedata.com/pricing) | Official | yes | listed, likely not on free plan | many (free coverage unknown) | long | yes | 8/min, 800/day | yes, 100+ | Low | Web |
| [Massive](https://massive.com/pricing) (ex-Polygon) | Official | yes | no | no | 2 yrs | no (end of day) | 5/min | SMA/EMA/RSI/MACD | Low | Web |
| [Finnhub](https://github.com/finnhubio/Finnhub-API/issues/546) | Official | quotes | limited | limited | candles reported premium | no | 60/min | some premium | Low | Web |
| [Tiingo](https://api.tiingo.com/products/iex-api) | Official | yes | no | no | decades | IEX only | 50/hr, 1,000/day | no | Low; personal use | Web |
| [Alpaca](https://docs.alpaca.markets/docs/market-data) | Official, account | IEX feed | no | no | since 2016 | yes, 1m+ | 200/min | no | Low | Web |
| [EODHD](https://eodhd.com/financial-apis/api-limits) | Official | yes | `.NSE .BSE` | 70+ exchanges | 1 yr | costs 5 calls | 20/day | paid | Low | Web |
| [FMP](https://site.financialmodelingprep.com/faqs) | Official | yes | partial | partial | unclear | no | 250/day | some | Low | Web |
| Stooq | Website | — | — | — | — | — | — | no | Now behind a JavaScript bot check: unusable | Tested |
| NSE India archive files | Official files | no | NSE end of day incl. ETFs, index closes | no | years of daily files | no | none published | no | Medium: website terms | Tested (HTTP 200) |
| [NSE JSON API](https://www.nseindia.com/static/nse-terms-of-use) | Unofficial | no | live and history | no | years | limited | bot blocking | no | High | Web + repo code |
| Indian broker APIs ([Upstox](https://upstox.com/developer/api-documentation/v3/get-historical-candle-data), Angel One, Fyers, Zerodha, Dhan) | Official, trading account | no | NSE/BSE incl. 1m | no | long | yes | per broker; some history paid | varies | Low for own use | Web |
| [J-Quants](https://jpx-jquants.com/en) | Official | no | no | Japan | 2 yrs, 12-week delay | no | 5/min | no | Low; no redistribution | Web |
| AKShare / baostock / tushare | Open-source scrapers or free APIs | partial | partial | China A, HK | long | partial | varies | no | Medium to high | Web + repo code |
| TradingView scanner | Unofficial | yes | yes | 40+ markets | current values only, no history | current values | throttles | yes | **Very high** (see section 1) | Repo code; endpoint answered through fiale-plus on 2026-12-06 for US, NSE and ETFs |

Adjustment matters: on the same data, SPY's latest SMA200 was 733.89 adjusted vs 731.58 unadjusted; RELIANCE.NS
1321.46 vs 1318.97 ([evidence](_raw/findings_handson.md)).

**Top-10 markets used** (by exchange; sources disagree below rank 3): Nasdaq, NYSE, Shanghai, Japan (JPX), Euronext,
Shenzhen, Hong Kong, BSE, NSE, Taiwan. Some lists include Korea or Canada (TMX). Sources:
[Wikipedia](https://en.wikipedia.org/wiki/List_of_countries_by_stock_market_capitalization),
[Dhan, June 2026](https://dhan.co/blog/stock-market/10-largest-stock-exchanges-in-the-world-by-market-cap-as-of-june-2026/),
[makemecharts](https://makemecharts.com/economy/largest-stock-exchanges/).

## 5. Cross-repo gaps (N = 25)

| Feature | Have it | Feature | Have it |
|---|---|---|---|
| SMA | 20 of 25 | Multi-timeframe in one call | 4 of 25 |
| EMA | 20 of 25 | MTF confluence output | 2 of 25 |
| WMA | 3 of 25 | Local resampling to higher timeframes | 2 of 25 |
| HMA | 1 of 25 | Unfinished-candle handling | 2 of 25 |
| VWMA | 1 of 25 | Weekly/monthly bars | 14 of 25 |
| DEMA/TEMA | 3 of 25 | US intraday / India intraday | 12 / 10 of 25 |
| MA crossover reported | 5 of 25 | US daily / India daily | 18 / 15 of 25 |
| MA slope | 3 of 25 | Configurable indicator parameters | 8 of 25 |
| Price-to-MA distance | 4 of 25 | Enough history for long MAs | 8 of 25 (5 unknown) |
| RSI | 19 of 25 | RSI verifiably Wilder | 10 of the 19 (5 simple average, 4 unknown) |
| MACD / Bollinger / ATR | 16 / 17 / 14 | Indicator-value tests | 6 of 25 |
| VWAP / ADX / Stochastic | 8 / 9 / 9 | Fallback between providers | 5 of 25 |
| Supertrend / Ichimoku | 3 / 4 | Adjusted prices | 10 of 25 (6 unknown) |
| OBV / Pivots | 6 / 7 | Symbol normalisation | 10 of 25 |
| Support/resistance | 7 of 25 | Structured output (outputSchema) | 7 of 25 (verified) |
| Candlestick / chart patterns | 4 / 3 | Caching / rate-limit handling | 13 / 13 of 25 |
| Price divergences | 0 of 25 | Screener (technical or fundamental) | 13 of 25 |
| Volume profile | 2 of 25 | Backtesting | 7 of 25 |
| Relative strength | 4 of 25 | Chart images | 2 of 25 |
| Alerts | 0 of 25 | ETF holdings / expense or AUM | 3 / 5 of 25 |
| ETF premium/discount | 0 of 25 | ETF overlap | 0 of 25 |

The counts cover the 25 Tier A repos only. Among the 11 code-search finds, one has local multi-timeframe alignment (trader-mcp), one has
`as_of` point-in-time handling with leak tests (indian-stocks-mcp), and none has price divergences or alerts.

Some zeros are not absolute: one Tier B repo (FinanceToolkit) has an ETF router with NAV, tracking and overlap, backed by a
paid/keyed provider.

## 6. Features to build that others lack

Effort: S (days), M (1–2 weeks), L (more), my estimates. "Have" is out of 25.

| Feature | Why it matters | Have | Effort | Value | Priority |
|---|---|---|---|---|---|
| Bar status on every response (`last_bar_complete`, bar timestamp with timezone, data age) | A forming candle silently changes every indicator | 2 (+1 partial: indian-stocks-mcp drops placeholder rows) | S | H | must-have |
| Exchange calendar and session awareness (NSE, NYSE first) | Needed for complete-bar logic, alignment, gaps | few (maverick, xang1234) | M | H | must-have |
| Automatic warm-up fetch, plus `insufficient_history` instead of a wrong or missing value | Section 7 shows errors up to 27.65 on EMA200 | 8 | S | H | must-have |
| Golden-value, prefix-invariance and no-lookahead tests | Most correctness bugs found would be caught | 6 (value tests; +1 code-search find with leak tests) | M | H | must-have |
| MTF analysis in one call from closed bars (e.g. 1wk, 1d, 1h) | Core purpose | 4 (none from verified closed bars; +1 code-search find that includes forming bars) | M | H | must-have |
| Full MA family (SMA, EMA, WMA, HMA, VWMA, DEMA, TEMA), configurable, several periods per call | Your first priority | SMA/EMA 20; others 1–3 | S | H | must-have |
| Cross events with date and "bars since" (50/200 and any pair), slope, distance % and in ATRs | States are often mislabelled as crosses | 3–5 | S | H | must-have |
| Symbol resolver (`RELIANCE`, `NSE:`, `.NS/.BO`, ISIN, index aliases) returning alternatives | Wrong symbol = wrong company | 10 partial | M | H | must-have |
| Stated conventions in the output (adjusted?, RSI/ATR smoothing, std-dev type, VWAP anchor, currency) | Same label, different numbers across servers | none seen doing all | S | H | must-have |
| Compact response with detail levels `latest / summary / series` and truncation metadata | Hourly dumps cost 5k+ tokens per symbol | few | S | H | must-have |
| Explainable confluence: per-timeframe `{indicator, value, signal, reason}`, family-weighted, "unavailable" not neutral | Three servers gave conflicting verdicts on the same AAPL data (two bearish, one Buy) | 2 (one opaque; one RSI/MACD only, verdict wrong) | M | H | differentiator |
| Local screener with `{field, operator, value}` filters, including cross-timeframe conditions | Provider-independent; no server screens across timeframes with local math (momentum-mcp does it on TradingView values) | 0 | M | H | differentiator |
| Relative strength vs the right local benchmark, named in the output | One server compares AAPL to NIFTY silently | 4 | S | M | differentiator |
| Divergence detection using only confirmed swings | None of the 25 has it | 0 | M | M | differentiator |
| Provider fallback with the source reported per series, never mixing adjustment bases | Free sources break | 5 | M | H | differentiator |
| Session-anchored and anchored VWAP | Cumulative-from-fetch VWAP is common and wrong | 8 (quality varies) | S | M | must-have for intraday |
| ETF facts: holdings, expense, AUM, NAV premium/discount, overlap | Investing use case; free data for India is the hard part | 0–5 | L | M | later |
| Pivots and support/resistance with method named | Users expect it | 7 | M | M | later |
| Chart images | Nice, but numbers must stay readable as text | 2 | M | L | later |
| Alerts | Needs a running service | 0 | L | L | later |

## 7. Common pitfalls found

### Accuracy test (fixed data: SPY and RELIANCE.NS daily, about 2 years, vs TA-Lib 0.8.4)
Each repo's own indicator function was run on the same bars (financekit, indian-market-mcp and borsa have inline math, so
the formula was **replicated**). Worst of the two symbols. SMA50, SMA200 and the Bollinger middle matched exactly wherever
computed. Full method and table: [_raw/findings_accuracy.md](_raw/findings_accuracy.md), [_handson/accuracy.csv](_handson/accuracy.csv).

| Repo | EMA20 early / last bar | RSI14 max over last 250 bars | MACD early / last bar | ATR14 early / last bar | Bollinger band, max |
|---|---|---|---|---|---|
| tradingmcp (backtest engine only) | 0 / 0 | 0 | 2.9 / 0 | 0 / 0 | 0 |
| TradeMCP | 0 / 0 | 0 | 2.9 / 0 | 0.90 / 0 | 0 |
| maverick-mcp | 0 / 0 | 0.000001 (23.8 in first rows) | 2.9 / 0 | 0.90 / 0 | 4.5 |
| mcp-trading-research | 0 / 0 | 0 | not offered | 0.90 / 0 | not offered |
| mcp-talib (hand-written SMA/EMA/RSI) | 0 / 0 | 0 | TA-Lib | TA-Lib | TA-Lib |
| financekit (replicated) | 11 / 0 | 0.000001 | 5.8 / 0 | 0.90 / 0 | 0 |
| stock-screener (xang1234) | not tested | 0.000001 | not tested | 0.90 / 0 | not tested |
| india-market-mcp (icharshal) | 11 / 0 | **25.9** | 5.8 / 0 | not offered | 4.5 |
| indian-market-mcp (afthabvp, replicated) | no EMA20 | **25.9** | 9.9 / 0 | not tested | 4.5 |
| borsa-mcp (replicated) | no EMA20 | **25.9** | 5.8 / 0 | not tested | 4.5 |
| alphasift | not offered | **25.9** | label only | ATR(20)% only | not offered |
| mcp_massive (local SMA/EMA) | 11 / 0 | not local | not local | not local | not offered |
| investor-agent (`trading-signals`, run live; unadjusted close) | 11 / 0 | 0 | 5.8 / 0 | not offered | 0 |
| stock-nse-india (run live, RELIANCE only, latest values) | 0 / 0 (EMA100 and EMA200 off by 0.63 and 6.6) | 0.005 | 0 | 29.04 vs 28.47 | 0 |
| momentum-mcp (`pandas_ta` 0.4.71b0, replicated) | 0 / 0 | 0.000001 (23.8 in first rows) | 2.9 / 0, **signal and histogram swapped** | 0.90 / 0 | 4.5 |

Differences are in price units (RSI in points). "0" means below 1e-6. Not tested: the TypeScript server fiale-plus (it returns TradingView ratings, not values) and
provider-computed values. The investor-agent and stock-nse-india rows come from their live tool output compared with TA-Lib
on the bars each server served (`_handson/ts_compare.py`, `ts_compare_nse.py`); the momentum-mcp row replicates its `pandas_ta`
calls (`pta_run.py`, `pta_compare.py`). In `pandas_ta` I also saw CCI far off the textbook value (-2,691 vs 1.05) in this beta.

TradingViewMCPServer was measured differently, the way its tools run (latest value from the newest 100 bars, over 100
end dates, SPY / RELIANCE.NS maximum): EMA20 0.73 / 1.63; RSI14 20.6 / 23.9; ATR14 3.09 / 4.47; MACD line 0.04 / 0.08;
MACD signal 2.34 / 11.2; SMA50 and Bollinger match; SMA200 never returned (script `_handson/accuracy_extra.py`, not in this repository).

- **Bug:** simple-average (Cutler) RSI labelled RSI-14. It never converges to Wilder.
- **Bug:** TradeMCP's Supertrend flips on the wrong band (`src/trademcp/analytics/indicators.py:600`). Against TA-Lib it
  differs on 259 of 491 SPY rows (latest value off by 55.8) and 267 of 485 RELIANCE.NS rows (latest off by 114.9). Its direction flips on 474
  of 490 SPY bars, against 17 for TA-Lib (RELIANCE.NS: 472 of 484 against 14).
- **Conventions, not bugs** (all converge or are documented): Bollinger sample vs population std dev (bands wider by
  √(20/19)); ATR seeded with or without the first bar; TA-Lib's MACD seeding; first-value vs SMA-seeded EMA
  (matters only on short history). State which one you use.

**Too little history** (latest value from the last N bars vs all bars, worst over 100 end dates):

| Bars | EMA20 SPY / RELIANCE | EMA50 | EMA200 | RSI14 |
|---|---|---|---|---|
| 30 | 1.99 / 8.54 | n/a | n/a | 8.60 / 5.83 |
| 60 | 0.10 / 0.35 | 4.25 / 12.40 | n/a | 0.97 / 1.04 |
| 125 | 0.00 / 0.00 | 0.69 / 0.63 | n/a | 0.01 / 0.01 |
| 250 | 0.00 / 0.00 | 0.00 / 0.01 | 4.39 / 27.65 | 0.00 / 0.00 |

### Hands-on test (7 no-key servers: 5 Python on 2026-12-05, 2 TypeScript on 2026-12-06)
Run on a Saturday or Sunday with markets closed, so unfinished-candle behaviour was **not observed live**
([details](_raw/findings_handson.md)).

| Server | Tools / schema tokens | Median, max latency (s) | Median, max response tokens | AAPL, SPY, RELIANCE.NS, NIFTYBEES.NS: daily | 1 hour |
|---|---|---|---|---|---|
| tradingmcp | 13 / 4.1k | 0.23, 0.97 | 488, 643 | 4/4 (quote, backtest; no indicator tool) | 4/4 (UTC times, unlabelled) |
| maverick-mcp | 38 / 6.1k | 0.37, 11.95 | 279, 4,554 | US 2/2; India 0/2 (rejected) | not offered |
| alphasift | 15 / 2.1k | 0.28, 13.37 | 410, 5,013 | diagnose 0/4 (empty, error); screens run but no technicals | not offered |
| TradeMCP | 14 / 6.8k | 0.18, 1.44 | 5,283, 5,469 | 4/4 | 4/4, date only, newest first |
| financekit-mcp | 17 / 3.0k | 0.13, 1.53 | 566, 1,505 | 4/4 | 4/4 history, date only |
| fiale-plus (Node) | 12 / 6.3k | 0.69, 0.78 | about 400, 409 | 4/4 as `NASDAQ:AAPL`, `AMEX:SPY`, `NSE:RELIANCE`, `NSE:NIFTYBEES`; five timeframes in one call | included (15, 60, 240) |
| stock-nse-india (Node) | 32 / 2.2k | 1.45, 2.95 | 174, 3,220 | RELIANCE and NIFTYBEES indicators 2/2; AAPL and SPY not offered (NSE only) | chart call returned an empty list with the arguments tried (not investigated) |

Latencies include provider caching; token figures are characters / 4. The fiale-plus and stock-nse-india rows are from a few calls,
not the full symbol grid. investor-agent was called only for SPY and RELIANCE.NS indicators and history (7 tools, 1.4k tokens).
The only multi-timeframe tool run was fiale-plus: whisperingotter29 would not install and accelizero needs a key. momentum-mcp
was not run as a server; only its alignment function was run, on a made-up row.

### Pitfall checklist (each seen in at least one repo)
1. Simple-average RSI/ATR (alphasift, three India/Turkey servers, TradingViewMCPServer).
2. Wrong hand-written recursion fed into a composite score (TradeMCP Supertrend). Placeholder indicator: ADX is `new Array(n).fill(0)` ([stock-nse-india](https://github.com/hi-imcodeman/stock-nse-india) `src/helpers.ts:174`).
3. Computing SMA200 on 6 months of data ([borsa-mcp](https://github.com/saidsurucu/borsa-mcp) `providers/borsapy_provider.py:606-620`), or on 100 bars with the key silently omitted (TradingViewMCPServer).
4. Hourly bars stripped to dates (TradeMCP, financekit); unlabelled UTC (tradingmcp).
5. Forming candle treated as closed (maverick `maverick/technical/service.py:193-198`, old tradingmcp, accelizero).
6. Timeframe silently changed: `1M` becomes `1m` (whisperingotter29); `4h` returns daily data (TradingViewMCPServer); `1m` means month in one tool and minute in another (momentum-mcp).
7. State reported as a cross; crosses checked only on the last bar (trading-cli, financekit; momentum-mcp's text calls a state a "bullish crossover").
8. Missing values as `0`, which silently skews a score (accelizero, trading-cli).
9. Unadjusted prices, or adjustment basis depending on which provider answered (accelizero, afthabvp).
10. `.BO` daily history from Yahoo is incomplete for some large caps (15–24 rows for RELIANCE.BO, INFY.BO, HDFCBANK.BO on 2026-12-05).
11. Unencoded `&` in `M&M.NS` fetched a different company's data ([FinanceToolkit](https://github.com/JerBouma/FinanceToolkit) `financetoolkit/cache/sqlite_model.py:198-203`).
12. Failures returned as success or `[]`; error payloads cached; unknown correlation returned as `0.0` "very weak" (TradingViewMCPServer).
13. Token-heavy output: 133 tools; full history by default; indented JSON duplicated into structured content.
14. Secrets passed as tool arguments (chartink-mcp session cookie, mcp_massive API key).
15. Advertising what is not delivered: "confluence" with none computed; fields the provider never returns.
16. Opaque composite verdicts: maverick "moderately bearish", financekit "MODERATELY BEARISH", TradeMCP "Buy" for AAPL
    on the same close, with nearly identical RSI and ADX.
17. Building on a scraped source that can vanish.
18. SDK major-version churn: `mcp` 2.x removed `mcp.server.fastmcp` (tradingmcp pins `<2`) and renamed client fields
    (my own test client broke on `inputSchema`).
19. Stored or invented numbers presented as market data (TradingViewMCPServer: correlation table; stock bid = ask = last).
20. Neutral or mixed timeframes dropped from the alignment verdict (momentum-mcp).
21. Newest-first bar order mishandled, so gap direction is reversed (TradingViewMCPServer).
22. A different quantity under a familiar name: DX reported as ADX, pivots from the current bar (TradingViewMCPServer).
23. A "period" that counts calendar days: stock-nse-india's default "SMA200" averages about 139 bars, with no warning (confirmed live).
24. Positional column reads from a library: momentum-mcp swaps MACD signal and histogram (in its indicator tool and its backtester), and takes ADXR as +DI.
25. A lockfile out of sync with `package.json` (stock-nse-india: `npm ci` fails).

## 8. Recommendations

### Language: Python

> **Update 2026-12-12:** the maintainer chose **Go**, for speed (see `.agents/DECISIONS.md` D8). The text below is the
> original recommendation and did not evaluate Go. Since then: there is an official MCP SDK for Go
> ([go-sdk](https://github.com/modelcontextprotocol/go-sdk)), and TA-Lib now lists a
> [native Go package](https://github.com/TA-Lib/ta-lib) (not tested here). See the [Go library survey](go-libraries.md).

- **SDK:** both are mature. Python `mcp` 2.3.0 (MIT, 2026-10) and `fastmcp` 4.x (Apache-2.0); TypeScript
  `@modelcontextprotocol/sdk` 1.32.2 (MIT). 21 of the 25 repos are Python, so there is more to learn from.
- **Indicators:** TA-Lib works directly (below). TypeScript has `trading-signals` and `indicatorts` (both MIT, active);
  `technicalindicators` has had no release since 2020. TA-Lib 0.8.4 (2026-12-04) also announced a new official `ta-lib`
  npm package (WebAssembly); that release is dated 2026-12-04 and I have not tested it.
- **Data and calendars:** `yfinance` 1.8.0 (Apache-2.0), `exchange-calendars` (Apache-2.0), `pandas-market-calendars` (MIT),
  and the China/India libraries seen in repos are Python. `yahoo-finance2` is a good TypeScript client. I did not survey
  TypeScript exchange-calendar libraries.
- **Performance:** not benchmarked. Observed latency was dominated by data fetching, so I would not expect language
  speed to decide this.
- **When TypeScript would win:** if a hosted edge deployment (as in investor-agent) is the main goal.

### Indicator engine: TA-Lib behind your own layer
Sources for the library facts in this section: [_raw/libraries.md](_raw/libraries.md).

- License: BSD-2 for the Python wrapper and BSD-style for the C library (checked in both LICENSE files).
- 0.8.4 ships Windows wheels (installed here on Python 3.14 with no compiler).
- It has SMA, EMA, WMA, HMA, VWMA, DEMA, TEMA, RSI, MACD, BBANDS, ATR, ADX, STOCH, OBV, VWAP, SUPERTREND and ICHIMOKU
  (checked with `talib.get_functions()`). It has no pivot-point function by that name; write pivots yourself (TA-Lib 0.8.4
  added `CPR`, central pivot range).
- **Recent additions need verification:** HMA, VWMA, VWAP and SUPERTREND arrived in 0.8.1 (2026-09) and ICHIMOKU in
  0.8.3 (2026-10). Pin the version and write reference tests. VWAP takes no timestamps, so split by session yourself.
  ICHIMOKU has a display-shifted output: test it for lookahead.
- Do not use `pandas-ta` as the base: no license declared on PyPI, its listed GitHub repository returned 404, and PyPI
  shows only 2 releases. Testing it on 2026-12-06 added a reason: version 0.4.71b0 returned a CCI of -2,691 where the textbook
  value is 1.05, and its `adx` gained an extra ADXR column that shifted positional reads in momentum-mcp. If you use any
  indicator library, read outputs by column name, pin the version and keep golden-value tests. `pandas-ta-classic` (MIT) is a community alternative; `ta` (MIT) last released 2023;
  `tulipy` is LGPL.
- Writing everything yourself is a good learning exercise but gains little; do write crosses, slope, distance, pivots,
  resampling, warm-up and bar-status logic.

### Data: compute locally by default
You planned "provider indicators first, local fallback". I suggest the reverse: free indicator quotas are tiny (Alpha
Vantage 25/day; one call per indicator per timeframe), conventions differ between sources, parameters are limited, and you
could not apply one unfinished-candle rule. Use provider indicators only as an optional cross-check.

| Market | Primary | Fallback order | Notes |
|---|---|---|---|
| US | Yahoo | Alpaca (free account, IEX) → Twelve Data → Tiingo (EOD) → Alpha Vantage | IEX volume is partial: do not mix VWAP/volume across sources |
| India | Yahoo `.NS` | your broker's official API if you have an account → NSE archive files (daily) | Prefer `.NS` over `.BO`. Broker APIs are the only free official intraday route I found |
| China | Yahoo `.SS/.SZ` | AKShare or baostock | scraper risk |
| Japan | Yahoo `.T` | J-Quants (12 weeks delayed: history checks only) | |
| Euronext, HK, Taiwan, Korea, Canada | Yahoo | EODHD (20 calls/day, 1 year) → Twelve Data (free coverage unverified) | thin fallback; say so in responses |

Yahoo is unofficial and for personal use. Put it behind a provider interface, cache aggressively, report `source` on
every series, and keep one official source working per priority market.

### Multi-timeframe approach
1. **Fetch two bases:** adjusted daily (as long as available) and intraday (1h; finer only on request).
2. **Resample** weekly and monthly from daily, and 4h from 1h, with buckets anchored to the exchange session (NSE hourly
   bars start 09:15 IST). This keeps one adjustment basis. I did not compare resampled bars with Yahoo's native weekly
   bars; do that as an early test. (Done 2026-12-12: see [the checks](yahoo-and-calendar-checks.md).)
3. **Flag, then exclude, forming bars.** Every bar carries `complete: bool` from the exchange calendar. Default analysis
   uses closed bars; `include_forming=true` is opt-in and labelled.
4. **No lookahead:** at time t a higher timeframe contributes only bars that closed at or before t. Prove it with a
   prefix-invariance test.
5. **Warm-up:** fetch about 5× the longest period where possible (supported by the table for 20 and 50; an extrapolation
   for 200). Weekly EMA200 would then need about 19 years: return the value with a `warmup: partial` flag, or
   `insufficient_history`.
6. **Confluence:** per timeframe, separate trend / momentum / volatility / volume readings with reasons; weight by family,
   not by indicator count; missing data is "unavailable", never neutral; neutral and mixed timeframes stay in the verdict. Report disagreement explicitly.

### Tool design sketch (about 9 tools)

| Tool | Purpose | Key inputs |
|---|---|---|
| `resolve_symbol` | name/ticker/ISIN to canonical symbol, with alternatives | `query`, `market?` |
| `get_ohlcv` | bars | `symbol`, `interval` (enum), `limit`, `adjusted` |
| `get_indicators` | any indicators, several symbols and timeframes | `symbols[]`, `intervals[]`, `indicators[{name, params}]`, `detail` |
| `get_ma_analysis` | MA values, distance, slope, crosses with bars since | `symbol`, `intervals[]`, `mas[]`, `pairs[]` |
| `analyze_mtf` | confluence across timeframes | `symbol`, `profile` (intraday/swing/positional/long-term) or `intervals[]` |
| `get_levels` | pivots, support/resistance | `symbol`, `interval`, `method` |
| `scan` | screen a universe | `universe`, `filters[{field, interval, op, value}]`, `limit` |
| `get_market_status` | session, holidays, last closed bar | `market` |
| `get_etf_info` (later) | ETF facts | `symbol` |

Enums for intervals and indicator names; `readOnlyHint`; `outputSchema`; per-item errors in batches; reject unknown arguments (mcp_massive does); an optional `as_of` date that cuts all data and rebuilds adjustments as known then (indian-stocks-mcp); a data-quality gate with PASS / WARN / BLOCK (bist100-mcp-trader); error messages that
say what to try next. Response shape:

```json
{"symbol": "RELIANCE.NS", "currency": "INR", "timezone": "Asia/Kolkata",
 "source": "yahoo", "adjusted": true, "detail": "latest",
 "timeframes": {
   "1d": {"bar_time": "2026-12-04", "complete": true, "bars_used": 1250,
          "values": {"sma_50": 0.0, "sma_200": 0.0, "rsi_14": 0.0},
          "events": [{"type": "cross_up", "pair": "sma_50/sma_200", "bars_since": 0}],
          "warnings": []},
   "1wk": {"error": "insufficient_history", "need_bars": 200, "have_bars": 150}},
 "conventions": {"rsi": "wilder", "ema_seed": "sma"}}
```
(Values are placeholders.)

## 9. Methodology and limits

**Discovery.** 58 GitHub repository-search queries (and 30 code-search queries on 2026-12-06) (script `_raw/gh_search.py`, not in this repository), punkpeye/awesome-mcp-servers,
the official MCP Registry API, npm and PyPI lookups, Glama, mcp.so, Hacker News and web search
([DISCOVERY.md](DISCOVERY.md)). 2,117 repos: 25 Tier A, 58 Tier B, 273 adjacent, 1,761 excluded
([candidates.csv](candidates.csv)).

**Review.** Tier A: shallow clones read at source level. 19 notes were written by parallel subagents and 6 by me; I
spot-checked some subagent claims (and ran several repos' indicator math), **not all of them**. Work was interrupted twice
by usage limits.

**Limits and what was not verified**
- **GitHub code search was run once, on 2026-12-06**, with the official `gh` 2.106.1 (`_handson/gh/`) and a read-only,
  no-permission fine-grained token you created (kept outside the project; delete it). 30 queries (Python, TypeScript, Go, Rust and
  README patterns), paced under 10 requests a minute, 2 pages each at most: 2,451 repos hit, 2,251 not already known. A query
  (`java`) failed with HTTP 503. I cloned 192 of the 230 strongest (33 skipped as over 60 MB, 5 failed to clone), scanned their code,
  and read 11. The other hits (platforms, crypto, forex, and copies of known repos) were not reviewed. Code search covers default
  branches only and skips files over 384 KB, and mostly excludes forks, so it is a sample, not a full census. Repos that only reveal themselves in code
  may be missing.
- PulseMCP returned nothing usable; Smithery only through registry entries.
- 222 excluded repos marked "low signal" were triaged from metadata only.
- The three notes added on 2026-12-06 (mcp_massive, TradingViewMCPServer, momentum-mcp) were not installed or run as
  servers. Large parts of momentum-mcp were not read (options, news, market-regime and ETF-flow internals), so a `-` for it
  means "not found by search and reading the TA modules".
- Tier B: 24 of 58 reviewed. **Not reviewed (34):** Weaxs/stock-analysis-plugin, ertugrul59/tradingview-chart-mcp,
  daviddme/TradingView-Unified-MCP, calvernaz/alphavantage, tradermonty/finviz-mcp-server, EodHistoricalData/eodhd-claude-skills,
  twolven/mcp-stockscreen, maxscheijen/mcp-yahoo-finance, danishashko/yahoo-finance-mcp, grahammccain/chart-library-mcp,
  bshada/nse-bse-mcp, QuantOracledev/quantoracle, yyordanov-tradu/stock-scanner-mcp, arkapravasinha/groww-mcp-server,
  turtlehq-tech/turtlestack-lite, bxxd/mcp-yfinance-ux, tickerdb/tickerdb-mcp, slimbiggins007/fintools-mcp,
  akshatbindal/finance-mcp-server, bullarc/bullarc, myanptl/etf-research-mcp, ferinator/bullrun-mcp, kitepon/stock-mcp,
  kame6493-del/kabu-mcp, matteoantoci/mcp-indicators, rohitpatill/stock-mcp-server, DiwakarReddy11/india-stock-mcp,
  Aarya-Mhatre69/india-markets-mcp, eqdoc/stock-market-mcp, ABWerks/pequod-mcp, therealMrFunGuy/mfg-charts-mcp,
  KhizarShabir1/portfolio-signals-mcp, xsf0221/pattern-vista-cli, yalcin/ta-lib-mcp.
- On 2026-12-06 I installed a portable Node 26 (checksum verified) and ran three TypeScript servers (fiale-plus,
  investor-agent, stock-nse-india), each built in a copy with install scripts skipped. The fourth, gadicc/yahoo-finance2, has no
  indicators and was not run.
- The `pandas_ta` check used one version (0.4.71b0, pandas 3.1.2). Other versions may order columns or compute CCI differently.
- No server needing an API key or login was run.
- Hands-on runs used a Saturday or Sunday (markets closed), one run each, one machine (4 GB RAM, one server at a time). Latency is indicative.
- The accuracy test ran in one reference environment (pandas 3.1.2, numpy 2.5.5), not each repo's pins, and tests the
  math only, not each server's data fetching.
- The provider table is partly web-sourced; Taiwan, Korea, Canada and Euronext fallbacks are the least verified.
- Servers ran from isolated virtual environments with a minimal environment (no user keys). uv downloaded Python 3.13.18
  into `_handson/pythons/`.
- All GitHub access was read-only (clones and public pages); nothing was starred, forked or posted.

**Reproduce** (the scripts named here are not in this repository; this is a record of how the numbers were produced)
- Accuracy: from `_handson/`, `ref-venv/Scripts/python.exe -I accuracy.py ta-0.11.0`, `... -I warmup.py`, `... -I supertrend_check.py`, `... -I flip_count.py` and `... -I accuracy_extra.py`; TypeScript servers: `ts_capture.py` then `ts_compare.py` (investor-agent), `ts_capture_nse.py` then `ts_compare_nse.py` (stock-nse-india); `pandas_ta`: `venvs/pandas_ta/Scripts/python.exe -I pta_run.py`, then `ref-venv/Scripts/python.exe -I pta_compare.py`. `ta-0.11.0/`
  is the PyPI source archive (sha256 `de86af43418420bd6b088a2ea9b95483071bf453c522a8441bc2f12bcf8493fd`), not installed.
- TypeScript servers: copy `src`, `package.json` and the lockfile to `_handson/ts/<name>/`, run `npm ci --ignore-scripts` (`npm install --ignore-scripts` for stock-nse-india; pnpm 10.27.0 with `npm_config_manage_package_manager_versions=false` for investor-agent), then `node node_modules/typescript/bin/tsc`. Plans are `plans/fiale.json`, `plans/nse.json`.
- Servers: `install.sh` (financekit was installed afterwards with the same `uv sync --frozen` method), then
  `make_plans.py` and `mcp_probe.py plans/<name>.json`.
- Code search: `_raw/code_search.py` (needs `GH_TOKEN`), `_raw/code_search_meta.py`, `_raw/code_search_clone.py`, `_raw/code_search_scan.py`, `_raw/code_search_scan2.py`; outputs `_raw/code_search_*.json`.
- Matrix: `PYTHONUTF8=1 python _raw/matrix.py`, then `... _raw/matrix_md.py` for the section 2 table.
