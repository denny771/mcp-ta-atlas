# Step 1: Discovery and triage (checkpoint)

Analysis date: 2026-12-05. Status: Step 2 approved; results are in [REPORT.md](REPORT.md).

## Numbers
- 2,117 unique repos collected (`candidates.csv`): **25 Tier A**, **58 Tier B**, 273 adjacent (crypto/broker/fundamentals), 1,761 excluded.
- Most exclusions are keyword false positives (e.g. "mcp screener" also matches screen-capture tools), forks, or China A-share-only data servers.
- Tier C rows marked "low signal" (222) were triaged from name, description, stars and last push only. **Their code was not reviewed.**

## Sources used
- GitHub repo search API, 58 queries (listed in `_raw/gh_search.py`): "mcp" plus each of your keywords, "mcp-server" / "model context protocol" plus stock/TA terms, 8 topic combinations, and provider/indicator names.
- punkpeye/awesome-mcp-servers, finance section: 535 entries parsed, 144 relevant.
- Official MCP Registry API (`registry.modelcontextprotocol.io/v0/servers`), 14 searches.
- npm registry search (8 queries), PyPI JSON lookups, Glama "best stock-market", mcp.so search, Hacker News (Algolia API), and web search (11 queries).
- Benchmarks: tool schemas of the Groww, Upstox and Yahoo Finance connectors attached to this session (`_raw/benchmarks_notes.md`).

## Limits so far
- `gh` CLI is not installed and there is no GitHub token, so I used the **unauthenticated** REST API. **GitHub code search needs authentication and was not run.** That means the "imports an MCP SDK AND an indicator library" query is not done. Fix: install `gh` and run `gh auth login`, or accept repo search alone.
- PulseMCP returned no usable results. Smithery was covered only through registry entries (the `ai.smithery/*` names).
- "last_push" is GitHub's `pushed_at` (last push to any branch). It is a proxy for the last commit date.
- Renamed repos are resolved: atilaahmettaner/tradingview-mcp → **atilaahmettaner/tradingmcp**, polygon-io/mcp_polygon → **massive-com/mcp_massive**.
- Notable demotions: wshobson/mcp-trader is archived and its code was removed (README only). eqdoc/stock-market-mcp is docs only (hosted, closed source). Tapetide and tickerdb are thin clients of hosted paid services. All three moved to B or C.

## Top-10 stock markets by market cap (for scope)
Sources disagree below rank 3. The ranking used, by exchange, from WFE-based lists of Apr–Sep 2026: 1 Nasdaq, 2 NYSE, 3 Shanghai, 4 Japan Exchange Group, 5 Euronext, 6 Shenzhen, 7 Hong Kong (HKEX), 8 BSE India, 9 NSE India, 10 Taiwan (TWSE).
- Korea Exchange and TMX (Canada) enter the top 10 in some June 2026 lists.
- Sources: [Wikipedia country list](https://en.wikipedia.org/wiki/List_of_countries_by_stock_market_capitalization), [Dhan, June 2026](https://dhan.co/blog/stock-market/10-largest-stock-exchanges-in-the-world-by-market-cap-as-of-june-2026/), [makemecharts 2026](https://makemecharts.com/economy/largest-stock-exchanges/).
- I did not check WFE's own statistics page directly.

Suffixes for the later symbol and provider work: US (none), India `.NS`/`.BO`, China `.SS`/`.SZ`, Japan `.T`, Euronext `.PA`/`.AS`/`.BR`/`.LS`, Hong Kong `.HK`, Taiwan `.TW`, Korea `.KS`, Canada `.TO`.

## Tier A (deep dive) and Tier B (light review)
| Tier | Repo | Stars | Last push | Lang | Why |
|---|---|---|---|---|---|
| A | [atilaahmettaner/tradingmcp](https://github.com/atilaahmettaner/tradingmcp) | 5370 | 2026-12-02 | Python | Most popular TA MCP (5k+ stars); multi-timeframe tool, screeners, backtests; stocks+crypto |
| A | [gadicc/yahoo-finance2](https://github.com/gadicc/yahoo-finance2) | 821 | 2026-12-01 | HTML | Most-used TS Yahoo Finance library (800 stars) now with MCP; TS data-layer reference |
| A | [wshobson/maverick-mcp](https://github.com/wshobson/maverick-mcp) | 738 | 2026-11-13 | Python | Popular (700+ stars) yfinance TA server: indicators, screening, backtesting, no key |
| A | [saidsurucu/borsa-mcp](https://github.com/saidsurucu/borsa-mcp) | 715 | 2026-09-24 | Python | Popular (700 stars) Turkish+US exchange MCP with technical analysis; non-US/India market reference |
| A | [ZhuLinsen/alphasift](https://github.com/ZhuLinsen/alphasift) | 674 | 2026-12-05 | Python | Popular (670 stars) 7-market screener incl. India, 14-tool stdio MCP |
| A | [xang1234/stock-screener](https://github.com/xang1234/stock-screener) | 435 | 2026-12-05 | Python | Popular (430 stars) CANSLIM/Minervini screener, 12 markets incl. India, uvx MCP, breadth |
| A | [massive-com/mcp_massive](https://github.com/massive-com/mcp_massive) | 405 | 2026-11-20 | Python | Official Massive (ex-Polygon) MCP (400 stars); native SMA/EMA/RSI/MACD endpoints; US |
| A | [Alex2Yang97/yahoo-finance-mcp](https://github.com/Alex2Yang97/yahoo-finance-mcp) | 375 | 2026-09-19 | Python | Most popular Yahoo Finance data-layer MCP (375 stars); OHLCV base layer |
| A | [ferdousbhai/investor-agent](https://github.com/ferdousbhai/investor-agent) | 350 | 2026-11-11 | TypeScript | Popular (350 stars); v2 TypeScript on Cloudflare Workers; technical_indicator tool; TS reference |
| A | [hi-imcodeman/stock-nse-india](https://github.com/hi-imcodeman/stock-nse-india) | 297 | 2026-10-31 | TypeScript | Popular (300 stars) NSE API (TypeScript) with MCP server and indicators |
| A | [alphavantage/alpha_vantage_mcp](https://github.com/alphavantage/alpha_vantage_mcp) | 231 | 2026-12-02 | Python | Official Alpha Vantage MCP; provider returns indicators natively; global symbols incl. .BSE |
| A | [narumiruna/yfinance-mcp](https://github.com/narumiruna/yfinance-mcp) | 213 | 2026-12-01 | Python | Popular yfinance data-layer MCP (210 stars), active |
| A | [twelvedata/mcp](https://github.com/twelvedata/mcp) | 92 | 2026-11-16 | Python | Official Twelve Data MCP; native indicator endpoints; covers NSE/BSE |
| A | [Spoofkapoof/TradingViewMCPServer](https://github.com/Spoofkapoof/TradingViewMCPServer) | 64 | 2026-06-26 | Python | Multi-asset MCP with 20+ indicators (64 stars) |
| A | [fiale-plus/tradingview-mcp-server](https://github.com/fiale-plus/tradingview-mcp-server) | 54 | 2026-10-19 | TypeScript | TradingView screener API MCP; crossover (golden/death) screening conditions |
| A | [mphinance/momentum-mcp](https://github.com/mphinance/momentum-mcp) | 37 | 2026-10-21 | Python | Screening + OHLCV + TA + chart generation; momentum focus |
| A | [vdalhambra/financekit-mcp](https://github.com/vdalhambra/financekit-mcp) | 10 | 2026-04-17 | Python | Stocks TA via `ta` lib with documented defaults (RSI14, MACD 12/26/9, BB20, ADX, ATR) |
| A | [afthabvp/indian-market-mcp](https://github.com/afthabvp/indian-market-mcp) | 7 | 2026-06-08 | Python | India NSE/BSE/ETF MCP with technical-analysis module (indicators + support/resistance) |
| A | [phuihock/mcp-talib](https://github.com/phuihock/mcp-talib) | 7 | 2025-11-20 | Python | Pure TA-Lib indicator engine as MCP (stdio/HTTP); engine design reference |
| A | [shahparthiv/chartink-mcp](https://github.com/shahparthiv/chartink-mcp) | 5 | 2026-06-30 | Python | India screener: runs Chartink scan clauses/backtests (unique India TA screener) |
| A | [icharshal/india-market-mcp](https://github.com/icharshal/india-market-mcp) | 1 | 2026-07-28 | Python | India NSE/BSE/ETF MCP (60 tools) with technicals module (SMA, EMA, RSI, MACD, BB); original of a fork |
| A | [whisperingotter29/tradingview-mcp](https://github.com/whisperingotter29/tradingview-mcp) | 1 | 2026-03-16 | Python | Small but has explicit get_multi_timeframe confluence tool (unique MTF feature) |
| A | [muxima127-arch/mcp-trading-research](https://github.com/muxima127-arch/mcp-trading-research) | 1 | 2026-11-30 | Python | Small; validates OHLCV and runs look-ahead checks (unique correctness feature) |
| A | [aswathas/TradeMCP](https://github.com/aswathas/TradeMCP) | 1 | 2026-12-05 | Python | India NSE/BSE, 57 indicators, screener, no API keys; avoids NSE bot protection via static CSVs |
| A | [accelizero/stock_mcp](https://github.com/accelizero/stock_mcp) | 0 | 2025-11-17 | Python | Small; multi-timeframe indicator calculation with TA-Lib (unique MTF feature) |
| B | [JerBouma/FinanceToolkit](https://github.com/JerBouma/FinanceToolkit) | 5594 | 2026-12-05 | Python | 5.6k-star finance library with technical indicators; MCP integration |
| B | [financial-datasets/mcp-server](https://github.com/financial-datasets/mcp-server) | 2333 | 2025-06-05 | Python | Popular (2.3k stars) prices+fundamentals; paid API |
| B | [chengzuopeng/stock-sdk](https://github.com/chengzuopeng/stock-sdk) | 2017 | 2026-12-05 | TypeScript | 2k-star zero-dep TS stock SDK (A/HK/US) with MCP |
| B | [akfamily/aktools](https://github.com/akfamily/aktools) | 1589 | 2026-12-03 | Python | AKShare MCP (1.6k stars) - global data incl. US/HK; China focus |
| B | [YoungCan-Wang/WyckoffTradingAgent](https://github.com/YoungCan-Wang/WyckoffTradingAgent) | 786 | 2026-12-04 | Python | 786 stars; Wyckoff volume-price screener (A-share) with MCP tools |
| B | [Oft3r/agentic-trading-desk](https://github.com/Oft3r/agentic-trading-desk) | 345 | 2026-10-19 | Python | Deterministic scoring engines for stocks/ETFs (consumes Robinhood MCP) |
| B | [fzn0x/idx](https://github.com/fzn0x/idx) | 281 | 2026-12-04 | Rust | Indonesia MCP with TA (non-target market reference) |
| B | [Tapetide-hq/nse-bse-indian-stock-market-data-mcp](https://github.com/Tapetide-hq/nse-bse-indian-stock-market-data-mcp) | 154 | 2026-11-25 | TypeScript | India, 62 tools incl. technicals/screener; but thin npx client of a hosted paid service (7-day free) |
| B | [kukapay/crypto-indicators-mcp](https://github.com/kukapay/crypto-indicators-mcp) | 131 | 2025-12-06 | JavaScript | ADJACENT crypto-only but popular (131 stars) indicator+strategy tool design |
| B | [Weaxs/stock-analysis-plugin](https://github.com/Weaxs/stock-analysis-plugin) | 112 | 2026-12-02 | Python | 73 tools, A/HK/US/JP/KR/TW, screening + backtesting |
| B | [ertugrul59/tradingview-chart-mcp](https://github.com/ertugrul59/tradingview-chart-mcp) | 104 | 2026-03-14 | Python | Chart image capture (TradingView via Selenium) |
| B | [daviddme/TradingView-Unified-MCP](https://github.com/daviddme/TradingView-Unified-MCP) | 88 | 2026-10-21 | JavaScript | Browser-based TradingView MCP, 185 tools, security regression tests |
| B | [calvernaz/alphavantage](https://github.com/calvernaz/alphavantage) | 74 | 2026-02-28 | Python | Community Alpha Vantage MCP |
| B | [tradermonty/finviz-mcp-server](https://github.com/tradermonty/finviz-mcp-server) | 71 | 2026-11-19 | Python | Finviz screening MCP (71 stars) |
| B | [EodHistoricalData/eodhd-claude-skills](https://github.com/EodHistoricalData/eodhd-claude-skills) | 57 | 2026-11-26 | Python | EODHD official MCP (80 tools, 70+ exchanges; native technicals endpoint) |
| B | [twolven/mcp-stockscreen](https://github.com/twolven/mcp-stockscreen) | 49 | 2026-08-30 | Python | Stock screening MCP (49 stars) |
| B | [maxscheijen/mcp-yahoo-finance](https://github.com/maxscheijen/mcp-yahoo-finance) | 30 | 2026-11-27 | Python | Yahoo Finance data MCP |
| B | [danishashko/yahoo-finance-mcp](https://github.com/danishashko/yahoo-finance-mcp) | 27 | 2026-11-07 | Python | Yahoo Finance data MCP (TS, 18 tools, npm) |
| B | [grahammccain/chart-library-mcp](https://github.com/grahammccain/chart-library-mcp) | 24 | 2026-09-10 | Python | Hosted; unique: visual chart-pattern similarity search with forward returns |
| B | [bshada/nse-bse-mcp](https://github.com/bshada/nse-bse-mcp) | 14 | 2025-12-24 | TypeScript | India NSE/BSE data MCP (Show HN) |
| B | [QuantOracledev/quantoracle](https://github.com/QuantOracledev/quantoracle) | 14 | 2026-11-21 | TypeScript | Deterministic quant tools incl. indicators_crossover |
| B | [yyordanov-tradu/stock-scanner-mcp](https://github.com/yyordanov-tradu/stock-scanner-mcp) | 8 | 2026-11-30 | TypeScript | 49-tool scanner incl. technicals; 7 modules keyless |
| B | [arkapravasinha/groww-mcp-server](https://github.com/arkapravasinha/groww-mcp-server) | 8 | 2025-06-10 | JavaScript | Community Groww MCP with candlestick patterns + Fibonacci tools |
| B | [turtlehq-tech/turtlestack-lite](https://github.com/turtlehq-tech/turtlestack-lite) | 6 | 2025-07-19 | JavaScript | Multi-broker India (Kite/Groww/Dhan) + 40 indicators claim |
| B | [bxxd/mcp-yfinance-ux](https://github.com/bxxd/mcp-yfinance-ux) | 6 | 2026-11-07 | Python | Unique output design: dense terminal-style tables instead of raw JSON (token efficiency) |
| B | [tickerdb/tickerdb-mcp](https://github.com/tickerdb/tickerdb-mcp) | 5 | 2026-12-05 | TypeScript | Thin client of hosted API; unique idea: precomputed indicator *state transitions* per timeframe (trend_stage history) |
| B | [slimbiggins007/fintools-mcp](https://github.com/slimbiggins007/fintools-mcp) | 5 | 2026-07-28 | Python | Indicators, position sizing, trade stats |
| B | [akshatbindal/finance-mcp-server](https://github.com/akshatbindal/finance-mcp-server) | 5 | 2025-07-16 | Python | PyPI finance-mcp-server, `ta` library indicators |
| B | [bullarc/bullarc](https://github.com/bullarc/bullarc) | 4 | 2026-03-01 | Go | TA engine (11 indicators), signal fusion, backtesting, MCP |
| B | [hanai/ta-lib-mcp-server](https://github.com/hanai/ta-lib-mcp-server) | 3 | 2025-07-15 | Python | TA-Lib MCP server |
| B | [Alorse/trading-cli](https://github.com/Alorse/trading-cli) | 3 | 2026-10-25 | Go | Go CLI/MCP: TA, screening, backtesting |
| B | [GOODDAYDAY/AStock-MCP](https://github.com/GOODDAYDAY/AStock-MCP) | 3 | 2026-05-09 | Python | A-share; composite technical scoring engine (MA/RSI/MACD/OBV) |
| B | [shigechika/jquants-mcp](https://github.com/shigechika/jquants-mcp) | 3 | 2026-12-02 | Python | Japan (J-Quants official API) prices, screeners, candlestick charts |
| B | [AkhileshSelvan/smc-mcp](https://github.com/AkhileshSelvan/smc-mcp) | 3 | 2026-06-14 | Python | Smart-money concepts (BOS/CHoCH, order blocks, FVG) |
| B | [zw008/quant-trader](https://github.com/zw008/quant-trader) | 3 | 2026-03-16 | Python | 39 tools: stock analysis, backtesting |
| B | [dcaoyuan/mcp-stock-chart](https://github.com/dcaoyuan/mcp-stock-chart) | 2 | 2026-03-11 | JavaScript | Generates stock chart + TA images |
| B | [BeaverNest/investing-com-mcp](https://github.com/BeaverNest/investing-com-mcp) | 2 | 2026-10-21 | Python | investing.com data incl. technicals (global) |
| B | [edwiniac/mcp-finance](https://github.com/edwiniac/mcp-finance) | 1 | 2026-03-25 | Python | MAs, RSI, MACD, support/resistance |
| B | [NimbleBrainInc/mcp-massive](https://github.com/NimbleBrainInc/mcp-massive) | 1 | 2026-11-13 | Python | Massive/Polygon MCP incl. technical indicators |
| B | [ajinkya-cs/rs-radar](https://github.com/ajinkya-cs/rs-radar) | 1 | 2026-12-01 | Python | Relative strength / momentum radar (beta-adjusted) for US stocks |
| B | [eminsk/yfinance-ta-patterns](https://github.com/eminsk/yfinance-ta-patterns) | 1 | 2026-11-29 | Python | Candlestick+chart pattern scanner with confluence scoring |
| B | [ankitjha67/TradingView-MCP](https://github.com/ankitjha67/TradingView-MCP) | 1 | 2026-09-17 | Python | Claims confluence across many quant models |
| B | [ravikant1918/mcp-server-upstox](https://github.com/ravikant1918/mcp-server-upstox) | 1 | 2026-02-20 | Python | Community Upstox MCP with technical-analysis tool |
| B | [mz462/stock-research-mcp](https://github.com/mz462/stock-research-mcp) | 1 | 2026-01-06 | Python | SMA/EMA/RSI/MACD/BB via Alpha Vantage/Finnhub |
| B | [myanptl/etf-research-mcp](https://github.com/myanptl/etf-research-mcp) | 0 | 2026-10-24 | TypeScript | ETF-specific: expense ratios, full holdings from SEC N-PORT, overlap |
| B | [ferinator/bullrun-mcp](https://github.com/ferinator/bullrun-mcp) | 0 | 2026-10-29 | TypeScript | Global stock + UCITS ETF screens, ETF costs/overlap |
| B | [kitepon/stock-mcp](https://github.com/kitepon/stock-mcp) | 0 | 2026-08-14 | Python | Japan+US TA (RSI, MACD, BB, ATR, Fibonacci) + brokers (archived) |
| B | [kame6493-del/kabu-mcp](https://github.com/kame6493-del/kabu-mcp) | 0 | 2026-04-04 | JavaScript | Japanese & global stocks, technicals |
| B | [matteoantoci/mcp-indicators](https://github.com/matteoantoci/mcp-indicators) | 0 | 2025-05-05 | TypeScript | Indicator-only MCP (SMA, EMA, RSI, MACD, BB, Stoch) |
| B | [rohitpatill/stock-mcp-server](https://github.com/rohitpatill/stock-mcp-server) | 0 | 2026-05-02 | Python | NSE intraday momentum/swing scanner MCP |
| B | [DiwakarReddy11/india-stock-mcp](https://github.com/DiwakarReddy11/india-stock-mcp) | 0 | 2026-10-19 | Python | India NSE/BSE indicators over streamable HTTP |
| B | [Aarya-Mhatre69/india-markets-mcp](https://github.com/Aarya-Mhatre69/india-markets-mcp) | 0 | 2026-11-26 | Python | India MCP with 'transparent technical signals' |
| B | [eqdoc/stock-market-mcp](https://github.com/eqdoc/stock-market-mcp) | 0 | 2026-12-03 | - | India hosted server; repo is docs only (source not published). Tool design worth noting: indicator_screen with 'crosses in N sessions' |
| B | [ABWerks/pequod-mcp](https://github.com/ABWerks/pequod-mcp) | 0 | 2026-08-15 | Python | ETF holdings from SEC N-PORT; two-ETF overlap workflow |
| B | [therealMrFunGuy/mfg-charts-mcp](https://github.com/therealMrFunGuy/mfg-charts-mcp) | 0 | 2026-03-27 | Python | 22 indicators + 12 chart-pattern detectors |
| B | [yalcin/ta-lib-mcp](https://github.com/yalcin/ta-lib-mcp) | 0 | 2026-03-11 | Python | TA-Lib discovery+compute MCP (indicator catalogue tools) |
| B | [KhizarShabir1/portfolio-signals-mcp](https://github.com/KhizarShabir1/portfolio-signals-mcp) | 0 | 2026-11-16 | Python | Golden/death cross + RSI/MACD with neutral classification output |
| B | [xsf0221/pattern-vista-cli](https://github.com/xsf0221/pattern-vista-cli) | 0 | 2026-11-05 | Python | EOD S&P500/NDX distance-from-200DMA, breadth, chart patterns with win rates |
