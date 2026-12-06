# shahparthiv/chartink-mcp

> Reviewed inline (not by subagent), 2026-12-05. Commit `a1fefdd 2026-07-01`. All code is `server.py` (303 lines), read in full; skill docs skimmed.
> Marks: ✅ verified in code · 📄 README/docs only · ❌ absent · ❓ unknown.

## 1. Basics
MIT · Python · 5 stars / 4 forks · 0 issues / 0 PRs · 1 contributor (`_raw/tier_a_meta.json`). MCP SDK `mcp>=1.0.0`, low-level `Server` ✅ `server.py:13,21`. stdio only ✅ `server.py:297`. Install from source (`requirements.txt`). No remote hosting ❌.

## 2. Data layer
- Provider: chartink.com's own web endpoints `/screener/process` and `/backtest/process` ✅ `server.py:18-19`. **Not an official API**: it reuses the user's browser session cookies and XSRF token and sends a spoofed Chrome User-Agent ✅ `server.py:23-51`. High terms-of-service and breakage risk.
- India only (NSE/BSE) 📄. No OHLCV, no symbol handling, no caching, no rate limiting, no retries ❌.
- Timeframes, adjustment, calendars: all decided by Chartink, ❓.

## 3. Timeframes & MTF
Expressed inside the scan-clause language (daily/weekly/monthly/intraday offsets) 📄 `skills/chartink-query/SKILL.md`. Computed server-side by Chartink; unfinished-candle and lookahead behaviour ❓. A single clause can combine timeframes 📄. No confluence output ❌.

## 4. Indicators
None computed locally ❌. The query reference lists SMA, EMA, WMA, RSI, MACD, ADX, Stochastic, Bollinger, ATR, Supertrend, Ichimoku-type, VWAP, OBV, pivots 📄 (`skills/chartink-query/reference.md`). Correctness ❓ (Chartink's).

## 5–6. Beyond / ETF
Screener ✅ `server.py:230-255`; backtest ✅ `server.py:257-268`; run a saved public screener by slug (scrapes the page for the clause) ✅ `server.py:270-289`. No patterns computed locally, no alerts or charts. ETF features ❌.

## 7. Tool design
5 tools ✅ `server.py:90-212`: `set_cookies(cookie_string)`, `run_screener(scan_clause,max_rows,name)`, `run_multiple_screeners(screeners[])`, `run_backtest(...)`, `run_saved_screener(slug,max_rows)`. Raw JSON rows with `indent=2`; default 160 rows ≈ 6–8k tokens (estimate: 160 × ~45 tokens). Errors are returned as plain text `Error: ...` without `isError` ✅ `server.py:241`.
Ships a Claude **skill** that teaches the model the scan-clause grammar, with examples: the tools stay tiny and the knowledge lives in docs 📄.

## 8. Engineering
No tests, no CI, no logging ❌. Blocking `requests` calls inside async handlers ✅ `server.py:62-86`. **Security:** the user must paste a live session cookie as a tool argument, so it passes through the model conversation and transcript ✅ `server.py:93-110,218-225`.

## 9. Verdict
- Strengths: tiny; very expressive screening; multiple screens per call.
- Weaknesses: cookie-through-LLM; unofficial endpoints; no validation of clauses.
- Reusable idea: a compact screening expression language plus a skill/MCP prompt that teaches it.
- Avoid: secrets as tool arguments; browser impersonation.

## Matrix row
```json
{
 "repo": "shahparthiv/chartink-mcp",
 "license": "MIT",
 "lang": "Python",
 "mcp_sdk": "mcp>=1.0.0",
 "transports": "stdio",
 "install": "source",
 "providers": "Chartink web endpoints (session cookie)",
 "free_data": "yes",
 "official_api": "no",
 "us_daily": "no",
 "us_intraday": "no",
 "india_daily": "readme",
 "india_intraday": "readme",
 "other_top10": "no",
 "etf_support": "no",
 "index_support": "readme",
 "intervals": "Chartink-side: intraday/daily/weekly/monthly (docs)",
 "weekly_monthly": "readme",
 "mtf_one_call": "readme",
 "resample_htf": "unknown",
 "unfinished_candle_handling": "unknown",
 "mtf_confluence": "no",
 "indicators_count": 0,
 "indicator_engine": "provider (Chartink)",
 "provider_indicators": "readme",
 "params_configurable": "readme",
 "enough_history_long_ma": "unknown",
 "sma": "readme",
 "ema": "readme",
 "wma": "readme",
 "hma": "no",
 "vwma": "no",
 "dema_tema": "no",
 "ma_crossover": "readme",
 "ma_slope": "readme",
 "price_ma_distance": "readme",
 "rsi": "readme",
 "rsi_wilder": "unknown",
 "macd": "readme",
 "bollinger": "readme",
 "atr": "readme",
 "vwap": "readme",
 "adx": "readme",
 "stochastic": "readme",
 "supertrend": "readme",
 "ichimoku": "readme",
 "obv": "readme",
 "pivots": "readme",
 "support_resistance": "no",
 "candlestick_patterns": "no",
 "chart_patterns": "no",
 "divergence": "no",
 "volume_profile": "no",
 "relative_strength": "no",
 "signal_scoring": "no",
 "screener": "yes",
 "backtesting": "yes",
 "alerts": "no",
 "chart_images": "no",
 "etf_holdings": "no",
 "etf_expense_aum": "no",
 "etf_premium_discount": "no",
 "etf_overlap": "no",
 "tool_count": 5,
 "output_style": "raw JSON rows",
 "structured_output": "no",
 "resources": "no",
 "prompts": "no",
 "est_response_tokens": "~6-8k at 160 rows",
 "tests": "no",
 "indicator_value_tests": "no",
 "ci": "no",
 "typing": "no",
 "caching": "no",
 "rate_limit_handling": "no",
 "fallback_providers": "no",
 "symbol_normalization": "no",
 "adjusted_prices": "no"
}
```
