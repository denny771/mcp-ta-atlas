# gadicc/yahoo-finance2

> Narrow inline review (MCP server, chart module, crumb handling, validation), 2026-12-05. Commit `7cbcf45 2026-11-24`. Other modules not read.
> Marks: ✅ verified in code · 📄 README/docs only · ❌ absent · ❓ unknown.

## 1. Basics
MIT · TypeScript (Deno source, published to npm) · 821 stars / 107 forks · 81 issues / 12 PRs · 37 contributors. `@modelcontextprotocol/sdk ^1.32.0`, zod ✅ `deno.json:86-92`. stdio and streamable HTTP, embeddable handlers ✅ `src/mcp/server.ts`, `src/mcp/http.ts`. `npx -y -p yahoo-finance2 yahoo-finance-mcp` 📄 `docs/mcp.md`.

## 2. Data layer
Unofficial Yahoo endpoints; handles cookie + crumb including EU consent redirects ✅ `src/lib/getCrumb.ts:49-190`. Responses are validated against schemas and schema drift is reported/fixed upstream ✅ `src/lib/validateAndCoerceTypes.ts` (recent commit "repair Yahoo response drift"). Request queue with concurrency limit and minimum delay ✅ `src/lib/queue.ts:11-18`; no persistent price cache, no provider fallback ❌. Chart returns `adjclose`, dividends, splits, exchange timezone and gmtoffset ✅ `src/modules/chart.ts:183-298`. Same market coverage as Yahoo.

## 3. Timeframes
All Yahoo chart intervals, native only; no MTF or resampling ❌ `src/modules/chart.ts:304-330`.

## 4–6. Indicators / beyond / ETF
No indicators ❌. `screener` is Yahoo predefined screeners ✅. ETF data only via quoteSummary modules.

## 7. Tool design
12 curated read-only tools 📄✅ `docs/mcp.md`, `src/mcp/server.ts`; deprecated modules deliberately hidden; `enabledTools` allow-list; read-only annotations; `structuredContent` plus text; `isError` with error name ✅ `src/mcp/server.ts:15-90`. Weak input schemas: options are open `passthrough` objects described in prose, and the model can pass `moduleOptions` such as validation or fetch options. Output is raw JSON (full candle arrays).

## 8. Engineering
Tests (including MCP server and HTTP tests), typed, mature library ✅.

## 9. Verdict
- Strengths: most complete TypeScript Yahoo client; crumb/consent and schema-drift handling.
- Weaknesses: loose tool schemas; raw output.
- Reusable idea: schema-validate provider responses so breakage is loud, not silent.
- For the language choice: TypeScript has a solid Yahoo client, but no indicator library of TA-Lib's standing.

## Matrix row
```json
{
 "repo": "gadicc/yahoo-finance2",
 "license": "MIT",
 "lang": "TypeScript",
 "mcp_sdk": "@modelcontextprotocol/sdk ^1.32",
 "transports": "stdio, streamable HTTP",
 "install": "npx",
 "providers": "Yahoo (unofficial)",
 "free_data": "yes",
 "official_api": "no",
 "us_daily": "yes",
 "us_intraday": "yes",
 "india_daily": "yes",
 "india_intraday": "yes",
 "other_top10": "yes",
 "etf_support": "yes",
 "index_support": "yes",
 "intervals": "1m..3mo",
 "weekly_monthly": "yes",
 "mtf_one_call": "no",
 "resample_htf": "no",
 "unfinished_candle_handling": "no",
 "mtf_confluence": "no",
 "indicators_count": 0,
 "indicator_engine": "none",
 "provider_indicators": "no",
 "params_configurable": "no",
 "enough_history_long_ma": "no",
 "sma": "no",
 "ema": "no",
 "wma": "no",
 "hma": "no",
 "vwma": "no",
 "dema_tema": "no",
 "ma_crossover": "no",
 "ma_slope": "no",
 "price_ma_distance": "no",
 "rsi": "no",
 "rsi_wilder": "no",
 "macd": "no",
 "bollinger": "no",
 "atr": "no",
 "vwap": "no",
 "adx": "no",
 "stochastic": "no",
 "supertrend": "no",
 "ichimoku": "no",
 "obv": "no",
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
 "tool_count": 12,
 "output_style": "raw JSON + structuredContent",
 "structured_output": "yes",
 "resources": "no",
 "prompts": "no",
 "est_response_tokens": "large for long ranges",
 "tests": "yes",
 "indicator_value_tests": "no",
 "ci": "unknown",
 "typing": "yes",
 "caching": "no",
 "rate_limit_handling": "yes",
 "fallback_providers": "no",
 "symbol_normalization": "no",
 "adjusted_prices": "yes"
}
```

Matrix correction (synthesis pass, 2026-12-05): `indicators_count` set to 0; `screener` set to no (Yahoo predefined screeners are not a technical screener).
