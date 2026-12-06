# Benchmark MCPs — raw notes (from tool schemas exposed in this session, 2026-12-05)

Source: the tool definitions of the Groww, Upstox and Yahoo Finance connectors connected to this
Claude session (schemas read via ToolSearch; no tools were called, no account data read).

## Groww MCP (hosted, closed source)
Tools seen (names only): calculate_equity_margin, calculate_fno_margin, calculator, curate_symbols,
fetch_curated_fno, fetch_etf_screener, fetch_fundamentals_screener, fetch_historical_candle_data,
fetch_ipo_details, fetch_ipo_listings, fetch_market_movers_and_trending_stocks_funds,
fetch_stocks_fundamental_data, fetch_technical_screener, fno_mcx_contracts_search_tool,
get_atm_straddle_chart, get_available_margin_details, get_budget_announcement,
get_equity_portfolio_holdings, get_greeks_for_fno_contract, get_greeks_for_fno_symbol,
get_historical_candlestick_patterns, get_historical_technical_indicators, get_ltp,
get_mutualfund_details, get_my_trading_positions_today, get_open_interest_analysis,
get_order_details, get_payoff_chart_steps, get_quotes_and_depth, get_specific_stock_position,
resolve_market_time_and_calendar  (31 tools)

TA-relevant design (from schemas):
- get_historical_technical_indicators: 17 indicators (sma, ema, dma, rsi, macd, bollinger,
  supertrend, vwap, pivot_points, atr, adx, williams_r, stochastic, obv, keltner, parabolic_sar, mfi);
  every period configurable as a flat param (sma_period, rsi_period, st_multiplier, ...) but ONE
  period per indicator per call (no SMA50+SMA200 in one call). Up to 10 instruments per call,
  per-instrument errors don't fail batch. `detail` enum: latest (default, 1 row) / summary
  (latest + min/max over window) / series (downsampled >5000 rows). Column names embed params
  (sma_20, macd_12_26_9). `coverage.complete` block on every response. Interval in minutes 1–10080
  (1m..1W; no monthly). Span limits: intraday 90 days; daily 5y; weekly 20y. Instruments by
  NAME ("Reliance Industries"), not ticker. Segments CASH/FNO/COMMODITY/INDEX. India only.
  Optional `intent` field "logged for analytics".
- get_historical_candlestick_patterns: detail recent(20 latest hits)/summary(counts, last seen)/series.
  Warns to add 3–4 candles of buffer.
- fetch_technical_screener: filters RSI(14) >70/<30, MACD vs signal, near breakout (R1/R2/R3),
  price change 5m/15m/1h/1d, index, sector, mcap; sort by volume only. Fixed enum thresholds.
- fetch_historical_candle_data: returns {coverage, summary, candles}; summary = period open/close,
  change, high/low, volume -> answer without reading rows. 5000-row cap, truncation surfaced.
- fetch_etf_screener: category, AMC, expense ratio, AUM bucket, benchmark, sort incl.
  tracking_error_low_to_high -> exposes expense ratio, AUM, tracking error.
- resolve_market_time_and_calendar: authoritative IST date/time, market open/closed, trading
  days, holidays. "MUST be called before any date reasoning".
- No multi-timeframe tool; MTF requires N calls with different interval_in_minutes.

## Upstox MCP (hosted)
Tools seen: get-funds-margin, get-holdings, get-ipo-details, get-ipo-order-details, get-ipos,
get-mf-holdings, get-mf-order-book, get-mf-order-details, get-mf-sips, get-mtf-positions,
get-order-book, get-order-details, get-order-history, get-order-trades, get-positions,
get-profile, get-trades (17 tools).
- Account/portfolio/order-history read only. NO market data, NO candles, NO indicators.
  ("mtf" here = Margin Trading Facility, not multi-timeframe.)

## Yahoo Finance MCP (connector in this session)
Tools: get_chart (symbol, period1/period2, interval enum 1m,2m,5m,15m,30m,60m,90m,1h,1d,5d,1wk,1mo,3mo,
includePrePost, events div|split), get_quote (multi-symbol), quote_summary (module enum incl.
topHoldings, fundProfile, fundPerformance — ETF holdings/expense data), search.
- Raw OHLCV only; NO indicators, no screener. Ticker-based (AAPL, ^GSPC, RELIANCE.NS style).
- Shows users expect: global symbols, intervals down to 1m, dividends/splits events, ETF holdings.

## Takeaways
- Users already get "latest value by default, series on request" (Groww). Copy the idea.
- Nobody (incl. Groww) offers an MTF/confluence tool -> clear gap.
- Groww limits one period per indicator per call; 50/200 crossover needs 2 calls -> gap.
