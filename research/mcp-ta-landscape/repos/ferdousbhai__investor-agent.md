# ferdousbhai/investor-agent

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `b3de9b1 2026-11-11` (shallow clone in `_repos/ferdousbhai__investor-agent`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: every file under `src/` (index, worker, server, 4 tools, 5 libs), `test/`, `package.json`, `pnpm-lock.yaml` (versions only), configs, README, AGENTS.md, plugin manifest, `commands/`, `skills/`. Not read: `tools/oxlint/anti-slop/*` (custom lint rules, not on the MCP path). The indicator maths lives in the npm dependency `trading-signals@7.4.3`, which is not vendored; I checked its published bundle (`unpkg.com/trading-signals@7.4.3/dist/index.mjs`) read-only for EMA/WSMA/RSI/MACD/BB behaviour. Those findings are marked "lib" below.

Note: the package is v3.0.0 (`package.json:3`). It is a full TypeScript rewrite of the old Python server. One `createServer()` serves both stdio and Cloudflare Workers.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/ferdousbhai/investor-agent | tier_a_meta.json |
| License | MIT | ✅ `LICENSE`, `package.json:39` |
| Language | TypeScript (ESM, strict) | ✅ `tsconfig.json`, `package.json:6` |
| Stars / forks | 350 / 60 | (GitHub API, 2026-12-05) |
| Last commit | 2026-11-11 `b3de9b1` "Point options traders at spicytrade (#21)" | tier_a_meta.json / git log |
| Open issues / open PRs | 0 / 0 | tier_a_meta.json |
| Contributors | 6 | tier_a_meta.json |
| MCP SDK + version | `@modelcontextprotocol/sdk ^1.12.0` (lock: 1.26.0), high-level `McpServer` + `server.tool()` with zod raw shapes. `zod ^3.24` (lock 3.25.76). Workers transport from Cloudflare `agents ^0.7.0` (lock 0.7.9) via `createMcpHandler` | ✅ `package.json:43-48`, `pnpm-lock.yaml:11-25`, `src/server.ts:1,100-103`, `src/worker.ts:1,12` |
| Transports | stdio (`src/index.ts:8`). Streamable HTTP on Workers (`src/worker.ts:12`). A fresh McpServer is built per request (stateless). The `/mcp` path is the `agents` default plus the README; no SSE | ✅ / 📄 path `README.md:19` |
| Install method | From source only: `pnpm install && pnpm run build`, then `node dist/index.js`. README says the package is not on npm | 📄 `README.md:40-60`, ✅ `package.json:7-9,14` |
| Remote hosting support | Yes. Cloudflare Workers (`cloudflare.config.ts`, `wrangler.config.ts` shims `__dirname` for yahoo-finance2). Public hosted instance at `https://investor.ferdousbhai.com/mcp`, no auth | ✅ `src/worker.ts:6-13`, `wrangler.config.ts:5-7`; 📄 hosted URL `README.md:19` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | Yahoo Finance via `yahoo-finance2@3.13.0` (`historical`, `quoteSummary`, `options`, `screener`). NASDAQ earnings API. CNN Fear & Greed. alternative.me crypto F&G | ✅ `src/lib/yahoo.ts:1,72-88`, `src/tools/earnings.ts:37`, `src/tools/fear-greed.ts:45,77` |
| Free or paid; free-tier limits | All free and keyless. No provider quotas are handled except a self-imposed 30 calls/min | ✅ `src/server.ts:15-35` |
| Official API or unofficial scraping (ToS risk) | Unofficial. Yahoo is reached through a scraping library. The NASDAQ and CNN endpoints are internal site APIs called with a spoofed Chrome User-Agent and Referer/Origin headers. ToS risk is higher on the shared hosted endpoint | ✅ `src/lib/fetch.ts:3-6`, `src/tools/fear-greed.ts:21-26`, `src/tools/earnings.ts:5` |
| US daily / intraday | Daily, weekly and monthly prices. **No intraday**: the interval enum is `1d/1wk/1mo` only | ✅ `src/server.ts:121`, `src/lib/yahoo.ts:61` |
| India (NSE/BSE) daily / intraday | Daily only, via Yahoo suffixes (`RELIANCE.NS`, `^NSEI`). The ticker allowlist accepts `.` and `^`. Not tested for India | ✅ `src/lib/validation.ts:8` (coverage is Yahoo's) |
| Other top-10 markets | Same: any Yahoo symbol (`7203.T`, `0700.HK`, `.TW`, `.KS`, `.TO`, `.PA`, `.SS`) passes the allowlist. No market-specific code | ✅ `src/lib/validation.ts:5-8` |
| Provider returns indicators natively? | No. Indicators are computed locally | ✅ `src/tools/technical-indicators.ts:1,62` |
| Fallback between providers | None | ❌ |
| Symbol handling | `toUpperCase().trim()` plus allowlist `^[A-Z0-9.^=-]{1,20}$`. This guards URL injection because Yahoo pastes the symbol into the path. No exchange mapping (RELIANCE → RELIANCE.NS) | ✅ `src/lib/validation.ts:3-15` |
| Adjusted vs unadjusted prices; corporate actions | Indicators use `row.close`, not `adjClose`. There is no option to pick the adjusted series. Whether Yahoo's `close` is split-adjusted is provider behaviour and was not checked | ✅ `src/tools/technical-indicators.ts:66`; ❓ provider semantics |
| Timezones; sessions; holiday calendars | Default dates are UTC `toISOString().slice(0,10)`. Bar dates are also rendered by slicing the UTC ISO string, which can mislabel bars for exchanges east of UTC if a bar's timestamp falls before 00:00 UTC. Only the earnings calendar resolves "today" in America/New_York. No session or holiday logic | ✅ `src/tools/technical-indicators.ts:32-35,42-43`, `src/tools/earnings.ts:27-30`; ❓ actual mislabel depends on yahoo-finance2 timestamps |
| Currency handling | None. Raw Yahoo values are passed through | ❌ |
| Caching | In-memory `Map` held in module scope, so one cache per Worker isolate or Node process. Max 500 entries; expired entries are swept first, then the oldest is evicted (FIFO). TTL per class: movers 60 s, F&G / quoteSummary / options 300 s, technicals and history 900 s, earnings 3600 s. In-flight promises are deliberately not shared across requests (Workers I/O rule). No KV or Cache API | ✅ `src/lib/cache.ts:1-49` |
| Rate-limit handling / retries | `withRetry`: 3 attempts, exponential backoff from 2 s ×2 (cap 30 s). Retries only on 429/5xx/"rate limit"/timeout/network markers. Options calls use 2 attempts with a 12 s per-attempt timeout. yahoo-finance2 queue concurrency is 2. The server-wide limiter is a sliding window of 30 calls/min that returns `isError` with a retry-after hint. On Workers that limiter is per isolate and shared by all users of the public endpoint | ✅ `src/lib/retry.ts:1-69`, `src/lib/yahoo.ts:73-77,155-158`, `src/server.ts:15-35,79-88` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | `historical_prices`: 1d / 1wk / 1mo (default **1wk**). `technical_indicator`: **daily only**, hard-coded | ✅ `src/server.ts:121,128`, `src/tools/technical-indicators.ts:62` |
| Intraday history depth | No intraday | ❌ |
| Multi-timeframe in one call? | No | ❌ |
| Higher TFs fetched natively or resampled? | Natively from Yahoo (1wk/1mo), and only for raw prices. No indicators on higher TFs | ✅ `src/server.ts:121` |
| Timeframe alignment method | N/A | ❌ |
| Current unfinished candle treatment | Not handled. `period2` defaults to today (UTC), so a live partial daily bar is included if Yahoo returns one | ✅ `src/tools/technical-indicators.ts:43` (no handling); ❓ whether Yahoo returns the partial bar via `historical` |
| Lookahead-bias risk | None from resampling (none is done). The partial-bar risk is above | ✅ |
| MTF summary / confluence output | None | ❌ |

## 4. Indicators
- Full list (5), all computed locally with the **`trading-signals` 7.4.3** npm library (not hand-written), on daily `close` only (`src/tools/technical-indicators.ts:1,66`):
  - SMA: `timeperiod` default **14** (odd for an MA). Configurable. `:78-82`
  - EMA: `timeperiod` default 14. Configurable. Values are nulled until `isStable`. `:83-88`
  - RSI: `timeperiod` default 14. Configurable. `:89-93`
  - MACD: 12/26/9. Configurable. `:94-104`
  - BBANDS: `timeperiod` default 14 (not 20), `nbdev` 2. Configurable. `:105-115`
- One indicator per call. The output is a time series of the last `numResults` rows (default 100) (`:125`).
- Moving averages: SMA and EMA only. ❌ WMA/HMA/VWMA/DEMA/TEMA. ❌ crossover detection (golden/death). ❌ slope. ❌ price-vs-MA distance. The LLM has to derive these from raw series.
- Correctness:
  - EMA seeding: lib `EMA` is **seeded with the first close** (`result ?? price`), α = 2/(n+1). `isStable` turns true after n inputs, and the repo emits values from then on (`:86-87`). This is not an SMA seed as in TA-Lib and TradingView. At bar n the first close still carries ~13.5% weight ((1−2/(n+1))^n ≈ e^-2). With the default 1-year window and the last 100 rows returned, EMA(100) output still carries ~5% seed weight on the earliest returned row. MACD's 12/26 EMAs are seeded the same way.
  - MACD signal: lib `MACD` emits from bar `slowperiod` without checking `signal.isStable`. The signal EMA is seeded with the first MACD value, so the first ~`signalperiod−1` signal and histogram values are unstable but returned as numbers. The repo nulls nothing here (`:97-103`). `minRequired` = slow + signal only guards the total length (`:69`).
  - RSI smoothing: ✅ Wilder. lib `RSI` defaults to `WSMA` (α = 1/n, seeded with the SMA of the first n changes) and returns 100 when avgLoss = 0. The first value arrives at bar n+1. Not tested in the repo.
  - ATR smoothing: N/A (no ATR) ❌
  - Bollinger: lib uses **population** standard deviation (÷N), which matches TA-Lib and TradingView.
  - Warm-up period handling: nulls are emitted during lib warm-up (SMA/RSI/BB return null; EMA gated by `isStable`). `minRequired` = {SMA n, EMA 2n, RSI n+1, MACD slow+signal, BB n}; with fewer bars the call throws "Insufficient data" (`:67-74`). **No extra lookback is fetched before `period1`.** The indicator is computed only inside the caller's window.
  - Enough history for long MAs: **No by default.** The default window is 1 year (~250 daily bars) (`:42`). SMA200 works, but ~47 of the 100 returned rows are null. EMA200 **throws** because it needs 2n = 400 bars, unless the caller widens `period1` to ~2 years. No weekly or monthly indicators at all.
  - NaN handling / serialization: upstream rows must have finite OHLCV or the **whole request fails** (strict zod, `src/lib/yahoo.ts:40-50,129-132`). This avoids NaN, but one null Yahoo row (common on some non-US symbols and holidays) kills the call. Warm-up values serialize as JSON `null`. Numbers are not rounded (full float precision).

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | — | ❌ |
| Candlestick patterns | — | ❌ |
| Chart patterns | — | ❌ |
| Divergences | — | ❌ |
| Volume analysis (VWAP, OBV, volume profile) | — | ❌ |
| Relative strength vs index/sector | — | ❌ |
| Signal scoring / composite rating | — | ❌ |
| Screener | Only Yahoo's fixed predefined lists (`day_gainers`/`day_losers`/`most_actives`), US-centric. No criteria screener | ✅ `src/tools/market-movers.ts:7-11,61` |
| Backtesting | — | ❌ |
| Alerts | — | ❌ |
| Chart images | — | ❌ |
| Other | Options chain filtered by strike and sorted by OI then volume (`src/server.ts:133-226`). NASDAQ earnings calendar. CNN and crypto Fear & Greed (the bulky `data` series is stripped to save tokens, `src/tools/fear-greed.ts:30-38,53-59`) | ✅ |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | `topHoldings` / `fundProfile` are **not** in the allowed `quoteSummary` module enum | ❌ `src/lib/yahoo.ts:8-36` |
| Expense ratio | Possibly present inside raw `defaultKeyStatistics` / `summaryDetail` payloads, which are passed through unparsed | ❓ |
| AUM | Same as expense ratio | ❓ |
| NAV vs price (premium/discount) | — | ❌ |
| Tracking error | — | ❌ |
| Sector/country exposure | — | ❌ |
| ETF overlap | — | ❌ |

## 7. LLM / MCP tool design
- Tool count: **7** (`src/server.ts:103-280`)

| Tool | Purpose | Inputs |
|---|---|---|
| `get_stock_info` | Yahoo quoteSummary, raw | `symbol`, `modules[]` (enum of 27 Yahoo modules, required) |
| `historical_prices` | OHLCV rows | `symbol`, `period1?`/`period2?` (YYYY-MM-DD regex), `interval?` 1d/1wk/1mo (default 1wk), `limit?` (default 100) |
| `get_options` | Expirations, or contracts for a date sorted by OI | `symbol`, `date?`, `option_type?` calls/puts, `strike_min?`, `strike_max?`, `limit?` (25) |
| `market_movers` | Yahoo gainers/losers/most-active | `category?` enum, `count?` 1-100 (25) |
| `earnings_calendar` | NASDAQ earnings for a day | `date?`, `count?` (25) |
| `fear_greed_index` | CNN or crypto F&G | `market?` stock/crypto |
| `technical_indicator` | One indicator time series, daily | `ticker`, `indicator` enum SMA/EMA/RSI/MACD/BBANDS, `period1?`, `period2?`, `timeperiod?`, `fastperiod?`, `slowperiod?`, `signalperiod?`, `nbdev?`, `numResults?` (100) |

- Schema quality: good. zod with enums, ISO-date regex, int/min/positive constraints and short `.describe()` strings that state defaults. Weak spots: parameter naming is inconsistent (`symbol` vs `ticker`; `limit` vs `count` vs `numResults`), and the `timeperiod` default of 14 is applied to SMA and BB too.
- Output format: raw JSON arrays or objects, **wrapped in a pseudo-XML tag** per tool (`<technical_analysis>…</technical_analysis>`) with `& < >` escaped inside the JSON (`src/server.ts:54-73,90`). No interpretation and no summary (no "latest value", no signal text).
- Typical response size (method: rows × fields × ~7 tokens per unrounded float, ~6 per date): `technical_indicator` SMA/EMA/RSI 100 rows × 2 fields ≈ 1.5–2k tokens; MACD/BBANDS ≈ 3.5–4.5k. `historical_prices` 100 rows × 7 fields (date, OHLC, adjClose, volume) ≈ 5–7k. `get_stock_info` varies by module, ~1k (price) to 15k+ (quarterly statements). Movers 25 rows ≈ 1k.
- MCP resources / prompts / structured output: ❌ resources, ❌ MCP prompts, ❌ `outputSchema`/`structuredContent`, ❌ tool annotations. The `commands/*.md` and `skills/` belong to a Claude Code plugin (`.claude-plugin/plugin.json`), not MCP prompts.
- Error messages useful to an LLM?: Mostly yes. "Insufficient data for EMA: 250 points, need 400", "Invalid ticker symbol", rate-limit text with seconds to wait, schema-error paths for malformed upstream data (`src/lib/validation.ts:17-21`). All errors come back as `isError: true`. The EMA message does not say "widen period1".

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | vitest with a mocked Yahoo client and fetch. 8 `calculateIndicator` cases check **shape only** (`expect.any(Number)`), the insufficient-data error and bad-input rejection. **No value checks. RSI is not tested at all** | ✅ `test/tools.test.ts:301-435`, `test/lib.test.ts` |
| CI | No GitHub Actions (`.github/` only has FUNDING.yml). A `workers-builds:build` script runs typecheck + lint + test + build, presumably in Cloudflare Workers Builds (configured outside the repo) | ✅ `package.json:20`; ❓ whether it is wired |
| Typing | Strict TS plus zod validation of every upstream payload. Custom oxlint "anti-slop" rules (no unsafe assertions, `SAFETY:` comments required) | ✅ `tsconfig.json`, `.oxlintrc.json`, `src/lib/cache.ts:28-30` |
| Structure | Small and clean: `server.ts` registers tools; `tools/` holds domain fetchers; `lib/` holds yahoo / cache / retry / fetch / validation. Injectable Yahoo client seam for tests (`src/lib/yahoo.ts:92-104`) | ✅ |
| Docs | Short README (setup, tool table), AGENTS.md code index. No indicator documentation | ✅ |
| Logging | `console.error` on tool failure only | ✅ `src/server.ts:92` |
| Error handling | Central `handleTool` wraps rate-limit and try/catch into `isError` | ✅ `src/server.ts:75-98` |
| Security | No secrets or keys needed. The ticker allowlist prevents path injection. The hosted endpoint is open (no auth), with the per-isolate 30/min limiter as the only abuse control. Spoofed browser UA. `.dev.vars` is git-ignored | ✅ `src/lib/validation.ts:3-8`, `src/lib/fetch.ts:3-6`, `.gitignore` |

## 9. Verdict
- Strengths:
  - One `createServer()` reused by a stdio entry and a stateless Cloudflare Workers entry (`createMcpHandler`). A clean template for "local + remote" from one TS codebase.
  - Defensive data hygiene: strict zod parsing of upstream data, a ticker allowlist, TTL-classed bounded cache, retry with timeout and selective retry markers, and warm-up values emitted as `null` instead of junk.
  - Token-conscious touches: the options chain is trimmed to the top-N by OI, the F&G historical series is stripped, and `numResults` limits rows.
- Weaknesses:
  - TA is thin: 5 indicators, daily only, one indicator per call, no crossovers or distance-from-MA, no MTF, no interpretation.
  - No lookback buffer. EMA is first-value seeded and marked stable after only n bars. EMA200 fails with defaults. SMA/BB default period is 14.
  - Unofficial scraping (Yahoo plus internal NASDAQ and CNN APIs with spoofed UA). The public hosted instance shares one per-isolate rate limit. No structured output, and responses are unrounded floats wrapped in XML.
- Gaps: intraday, weekly/monthly indicators, ATR/ADX/Stoch/VWAP/OBV/Supertrend/Ichimoku/pivots, India and other markets beyond "whatever Yahoo returns", adjusted-close option, provider fallback, value-level indicator tests.
- Design ideas worth reusing (ideas only, not code):
  - Build the server with a factory and wire it to both stdio and a stateless HTTP handler, with a fresh server instance per request.
  - Cache TTLs per data class (movers 60 s, fundamentals 5 min, technicals 15 min, calendar 1 h). Cache keys include every parameter. Size-bounded with expired-first eviction.
  - Validate upstream rows strictly, and say which field was malformed in the error.
  - Strip bulky upstream fields (historical series) before returning.
- Mistakes to avoid:
  - Computing indicators only on the user's requested window. Always fetch an internal warm-up buffer (e.g. ≥3× the longest period, or ≥250 bars beyond it) and trim afterwards.
  - Seeding EMA with the first price and declaring it stable after n bars. Use an SMA seed and longer warm-up to match TradingView and TA-Lib.
  - Emitting MACD signal and histogram before the signal EMA is stable.
  - One generic `timeperiod` default (14) applied to SMA and BB.
  - Failing the whole request because one upstream row has nulls. Drop or flag such rows instead.
  - Unrounded floats and XML-wrapped JSON (wasted tokens); no `structuredContent`.
  - A global, unauthenticated hosted endpoint whose rate limit is shared by all users.

## Live test (added 2026-12-06; Node 26 portable, built from `pnpm-lock.yaml`, scripts skipped)
Called `historical_prices` and `technical_indicator` (SMA 50, EMA 20, RSI 14, MACD, BBANDS 20) for SPY and RELIANCE.NS,
2024-12-02 to 2026-12-02, and compared with TA-Lib 0.8.4 on the bars the same server returned
(`_handson/ts_capture.py`, `_handson/ts_compare.py`). 7 tools, about 1.4k tokens of tool descriptions.
- Uses the **unadjusted** `close` (matches TA-Lib on `close`; on `adjClose` it differs by up to 14). ✅
- SMA50, Wilder RSI14 and Bollinger (population std) match TA-Lib to 1e-12 on both symbols. ✅
- EMA20 and MACD differ only in the early rows (EMA20 up to 1.84 on SPY and 11 on RELIANCE.NS; MACD up to 1.1 / 5.8); over
  the last 250 bars the difference is below 1e-6. MACD and its signal start 8 bars before TA-Lib's. ✅
- Bollinger starts one bar later than TA-Lib. Output is wrapped in `<technical_analysis>` tags. ✅

## Matrix row
```json
{"repo": "ferdousbhai/investor-agent", "license": "MIT", "lang": "TypeScript", "mcp_sdk": "@modelcontextprotocol/sdk ^1.12 (lock 1.26.0) McpServer + zod 3.25; agents 0.7 (Workers)", "transports": "stdio, streamable HTTP (Cloudflare Workers, stateless)", "install": "source (pnpm build); hosted remote URL",
 "providers": "Yahoo (yahoo-finance2), NASDAQ earnings API, CNN F&G, alternative.me", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "no", "india_daily": "yes", "india_intraday": "no", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "prices 1d/1wk/1mo; indicators 1d only", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 5, "indicator_engine": "trading-signals 7.4.3 (npm)", "provider_indicators": "no", "params_configurable": "yes", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "no", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "unknown", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 7, "output_style": "raw JSON rows wrapped in XML tag", "structured_output": "no", "resources": "no", "prompts": "no", "est_response_tokens": "TA 1.5-4.5k (100 rows); prices 5-7k; stock_info 1-15k+",
 "tests": "yes", "indicator_value_tests": "no", "ci": "unknown", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "no"}
```
