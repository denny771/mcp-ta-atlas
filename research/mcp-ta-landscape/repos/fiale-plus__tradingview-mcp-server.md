# fiale-plus/tradingview-mcp-server

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `02b0f89 2026-10-19` (shallow clone in `_repos/fiale-plus__tradingview-mcp-server`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: `src/index.ts` (MCP entry, all 12 tool schemas), `src/api/{client,transport,ta,validation,schemas,metainfo,search}.ts`, `src/tools/{screen,ta,fields}.ts` (field catalogue skimmed for names and categories), `src/resources/presets.ts`, `src/utils/*`, `src/config.ts`, the test file list and test names, workflows, README, CHANGELOG, `docs/API_REFERENCE.md` / `docs/SPEC-core-path.md` (targeted greps). Skimmed only: `src/cli.ts` and `src/cli/*` (CLI front-end reusing the same tool classes, `src/cli.ts:9-19`), `.claude/commands`, notebook.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/fiale-plus/tradingview-mcp-server (homepage fiale.plus/tradingview) | tier_a_meta.json |
| License | MIT | ✅ `LICENSE`, `package.json:39` |
| Language | TypeScript (ESM, `strict: true`) with `any` used in tool wrappers | ✅ `tsconfig.json`, `src/tools/ta.ts:13,24` |
| Stars / forks | 54 / 27 | (GitHub API, 2026-12-05) |
| Last commit | 2026-10-19 `02b0f89` "fix(ta): daily technical analysis columns; release 0.7.2 (#64)" | tier_a_meta.json / git log |
| Open issues / open PRs | 4 / 1 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | `@modelcontextprotocol/sdk ^1.32.1` (lock 1.32.1). Uses the **low-level `Server`** with `setRequestHandler` and **hand-written JSON Schema**; no zod in its own code (zod 4.3.5 is only a transitive SDK dependency). Runtime validation is hand-rolled | ✅ `package.json:41-44`, `package-lock.json:482-483,1829-1830`, `src/index.ts:8-15,66-77,105`, `src/api/validation.ts` |
| Transports | stdio only | ✅ `src/index.ts:763-766` |
| Install method | npm (`npm i -g` / `npx tradingview-mcp-server`), or source with `local-setup.sh/.bat`. Two bins: `tradingview-mcp-server`, `tradingview-cli`. The example config pins a stale `@0.3.0` | ✅ `package.json:7-10`, `.mcp.json.example`; 📄 `README.md:61-80` |
| Remote hosting support | None | ❌ |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | TradingView only. `POST scanner.tradingview.com/{global,forex,crypto}/scan` (bonds and futures methods exist but are unused by tools), `POST scanner.tradingview.com/{market}/metainfo`, `GET symbol-search.tradingview.com/symbol_search/v3` | ✅ `src/api/client.ts:16,108-126`, `src/api/metainfo.ts:5,18,105`, `src/api/search.ts:18,172-185` |
| Free or paid; free-tier limits | Free, unauthenticated, no key. Self-imposed limit `RATE_LIMIT_RPM` default 10 (1–60) | ✅ `src/config.ts:6-7,27-46` |
| Official API or unofficial scraping (ToS risk) | **Unofficial, undocumented** site endpoints. Symbol search sends `Origin`/`Referer: tradingview.com` headers to look like the website. README says "unofficial … not affiliated … may change without notice … may return delayed data". The repo does not discuss whether automated use is allowed under TradingView's terms (ToS risk unassessed) | ✅ `src/api/search.ts:182-183`; 📄 `README.md:13,220,522-524` |
| US daily / intraday | Snapshot only (latest values of screener columns). **No OHLCV history** ("does not provide historical data"). TA ratings for intraday TFs 1m–4h are available as snapshot scores | ✅ no history tool in `src/index.ts:107-611`; 📄 `README.md:220`; ✅ TFs `src/api/ta.ts:19-21` |
| India (NSE/BSE) daily / intraday | Via `markets: ["india"]` for screening, `NSE:`/`BSE:` tickers for lookup and TA (`BSE:SENSEX` is in a preset). Same snapshot-only limits. Real-time vs delayed is unknown | ✅ `src/resources/presets.ts:294` (market_indexes `BSE:SENSEX`); 📄 market list in schema description `src/index.ts:150`; ❓ delay |
| Other top-10 markets | `markets` is a free string array passed verbatim. The schema description lists japan, hongkong, china, canada, france, germany "and 30+ more". No enum and no validation. Korea and Taiwan are not named | ✅ `src/index.ts:147-151`, `src/tools/screen.ts:105,152`, `src/api/validation.ts:259` |
| Provider returns indicators natively? | **Yes, entirely.** RSI, SMA50/200, EMA10, ATR, ADX, VWAP, volatility and `Recommend.*` ratings are TradingView-computed columns. Nothing is computed locally | ✅ `src/tools/fields.ts:389-459,566-586,690`, `src/api/ta.ts:153-163` |
| Fallback between providers | None | ❌ |
| Symbol handling | Requires TradingView `EXCHANGE:TICKER` form (`NASDAQ:AAPL`, `TVC:SPX`). No normalization; `search_symbols` exists to discover ids. Missing symbols are reported in `metadata.missing_symbols` | ✅ `src/index.ts:450-516`, `src/tools/screen.ts:486-494` |
| Adjusted vs unadjusted prices; corporate actions | N/A (TradingView-side). No control | ❓ |
| Timezones; sessions; holiday calendars | None. `retrieved_at` is an ISO UTC timestamp in metadata | ✅ `src/utils/resultMetadata.ts:21-35` |
| Currency handling | Values come in local listing currency. `fundamental_currency_code` is in extended columns; no conversion | ✅ `src/tools/screen.ts:82` |
| Caching | In-memory TTL cache, default 300 s (`CACHE_TTL_SECONDS` 0–3600), periodic sweep every 60 s. Keys are JSON of all inputs (symbol order normalized for lookup/TA). One TTL for everything, so a 1-minute-TF TA score can be 5 min stale. Cache hits are flagged `cache_hit: true` | ✅ `src/utils/cache.ts`, `src/config.ts:5,22-29`, `src/api/ta.ts:205-231`, `src/utils/resultMetadata.ts` |
| Rate-limit handling / retries | Sliding-window limiter that **sleeps** until a slot frees (default 10/min, so a call can block up to ~60 s). Transport: 10 s timeout, 2 retries with backoff 100/200 ms on 408/425/429/5xx/network; each retry also takes a rate-limit token. Parse and shape errors are not retried. The response shape is validated | ✅ `src/utils/rateLimit.ts:15-33`, `src/api/transport.ts:39-45,85-159`, `src/api/client.ts:18-70` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | TA tools: `1,3,5,15,30,45,60,120,180,240,1D,1W,1M`; default `60,240,1D,1W`. Screener columns are daily by default; timeframe-suffixed columns (`RSI\|60`, `close\|60`, `MACD.macd\|1`) pass through because field names are free strings, but this is documented only in a spec | ✅ `src/api/ta.ts:19-23`, `src/api/validation.ts:224`; 📄 `docs/SPEC-core-path.md:213-217` |
| Intraday history depth | No history at all | ❌ |
| Multi-timeframe in one call? | **Yes** for TA ratings: one scanner request with `Recommend.All\|TF`, `Recommend.Other\|TF`, `Recommend.MA\|TF` columns for every TF and up to 50 symbols | ✅ `src/api/ta.ts:153-163,237-253` |
| Higher TFs fetched natively or resampled? | Native (TradingView computes per TF) | ✅ `src/api/ta.ts:139-141` |
| Timeframe alignment method | N/A (snapshot per TF, computed upstream) | ✅ |
| Current unfinished candle treatment | Not handled or labelled. The scores are whatever TradingView reports at request time; whether they use the forming bar is upstream behaviour | ❌ handling; ❓ upstream semantics |
| Lookahead-bias risk | None locally (no resampling, no history) | ✅ |
| MTF summary / confluence output | **Yes**: per-TF label plus scores (`get_ta_summary`), and `rank_by_ta` weighted average of `Recommend.All` across TFs with user weights → label. Symbols missing any TF are **excluded with a reason**, never silently treated as neutral | ✅ `src/api/ta.ts:256-286,309-371` |

Daily-column fix (0.7.2): TradingView exposes daily ratings only as **unsuffixed** `Recommend.All` etc.; `Recommend.All|1D` is always null. `taColumn()` maps `1D` to the unsuffixed name (`src/api/ta.ts:135-141`). Before 0.7.2 every daily TF was "unavailable" and `rank_by_ta` with defaults excluded every symbol (`CHANGELOG.md:7-8`). An offline test now asserts the exact columns requested (`src/tests/ta.test.ts:112-157`). Lesson: the provider's own naming quirks need contract tests.

## 4. Indicators
- Full list: **0 computed locally.** The provider's indicator columns exposed in the curated catalogue are RSI (14), SMA50, SMA200, EMA10, ATR, ADX, VWAP, Volatility.M/.D, beta, and `Recommend.All/MA/Other` (`src/tools/fields.ts:389-459,566-586,690`). Parameters are **not configurable** (fixed TradingView columns). Any other TradingView column name (e.g. `EMA200`, `MACD.macd`, `Stoch.K`) can be passed verbatim but is not catalogued (`src/api/validation.ts:224`). The live list comes from `get_market_metainfo`.
- Ratings: `Recommend.*` ∈ [−1, 1] are TradingView's technical rating. The catalogue says "from 26 indicators" (`src/tools/fields.ts:571`). `parseScore` clamps to [−1, 1] and keeps null/blank as unavailable (`src/api/ta.ts:165-176`). The label thresholds (≤−0.5 strong_sell, ≤−0.1 sell, <0.1 neutral, <0.5 buy, else strong_buy) are in `src/api/ta.ts:76-90`.
- Moving averages: SMA50/SMA200/EMA10 values (provider). **Crossover screening**: operators `crosses`, `crosses_above`, `crosses_below` are mapped 1:1 to TradingView's native filter operations, with another field name as `value` (e.g. `SMA50 crosses_above SMA200`) (`src/api/validation.ts:37-56,179-186,243-249`). The detection is done by TradingView. The look-back window for a "cross" (last bar only?) is **not documented in the repo** ❓. Price-vs-MA distance: `above_percent`/`below_percent` with `[field, pct]` → TradingView `above%`/`below%` (`src/api/validation.ts:50-51,188-192`). Presets call the *state* `SMA50 > SMA200` a "golden cross", which is not the same as the cross event (`src/resources/presets.ts:38,77,124,198-200`). ❌ WMA/HMA/VWMA/DEMA/TEMA in the catalogue. ❌ slope.
- Correctness:
  - EMA seeding / RSI smoothing / ATR smoothing: N/A locally. Upstream TradingView formulas apply (not verifiable from this repo) ❓
  - Warm-up / enough history: N/A (TradingView's full history is used upstream) ❓
  - NaN handling: null cells are kept as `null`. TA `available:false` and label `"unavailable"` are distinct from neutral (`src/api/ta.ts:267-279`, test `src/tests/dataQuality.test.ts:161`). The ETF path maps `undefined` to `null` explicitly (`src/tools/screen.ts:376-378`).
  - Catalogue mistake: `Recommend.All` is labelled "**Analyst** Recommendation (Composite)" in category `fundamental`, while `Recommend.MA/Other` are `technical` (`src/tools/fields.ts:566-586`). An LLM could confuse the technical rating with analyst consensus.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Only 52-week / all-time high/low columns | ✅ `src/tools/screen.ts:443-446` |
| Candlestick patterns | Not exposed or catalogued (TradingView has pattern columns, but they are not used here) | ❌ |
| Chart patterns | — | ❌ |
| Divergences | — | ❌ |
| Volume analysis (VWAP, OBV, volume profile) | VWAP, relative_volume_10d, avg volume 30d/90d columns. No OBV or profile | ✅ `src/tools/fields.ts:484,676,690` |
| Relative strength vs index/sector | Perf.* columns only; no RS computation | ❌ |
| Signal scoring / composite rating | Yes: TradingView rating → label; weighted MTF rank | ✅ `src/api/ta.ts:84-90,309-371` |
| Screener | **Core feature**: 18 operators, cross-field comparisons, multi-market, sort, columns, limit 1–200; stocks/ETF/forex/crypto; 14 presets | ✅ `src/api/validation.ts:16-56`, `src/tools/screen.ts`, `src/resources/presets.ts` |
| Backtesting | — | ❌ |
| Alerts | — (README says no alerts) | ❌ / 📄 `README.md:220` |
| Chart images | — | ❌ |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | — | ❌ |
| Expense ratio | `expense_ratio` column (null when TradingView has no value) | ✅ `src/tools/screen.ts:352,376-378`, `src/tools/fields.ts:771` |
| AUM | Approximated by `market_cap_basic` ("AUM (approx)") | ✅ `src/tools/fields.ts:764-765` |
| NAV vs price (premium/discount) | — | ❌ |
| Tracking error | — | ❌ |
| Sector/country exposure | — | ❌ |
| ETF overlap | — | ❌ |
| ETF taxonomy | Server-side filters `type=fund` and `subtype=etf`, then a client-side re-filter on `subtype==etf`, tagged `etfClassification:"verified"`. This excludes preferreds and trusts | ✅ `src/tools/screen.ts:315-383` |

## 7. LLM / MCP tool design
- Tool count: **12** (`src/index.ts:107-611`, dispatch `:620-704`)

| Tool | Purpose | Inputs |
|---|---|---|
| `screen_stocks` | Filter and sort stocks | `filters[]{field, operator(enum 18), value}`, `markets[]` (default america), `sort_by`, `sort_order` asc/desc, `limit` 1–200 (20), `columns[]` |
| `screen_etf` | Same for ETFs (type/subtype forced) | same as screen_stocks |
| `screen_forex` | Forex pairs | same minus `markets` |
| `screen_crypto` | Crypto | same minus `markets` |
| `lookup_symbols` | Snapshot of given tickers incl. indexes | `symbols[]` ≤100, `columns[]` |
| `search_symbols` | Find TradingView ids | `query`, `exchange?`, `asset_type?` (7-enum), `limit` 1–50, `start` |
| `list_fields` | Curated field catalogue | `asset_type?` stock/forex/crypto/etf, `category?` fundamental/technical/performance |
| `get_market_metainfo` | Live field list for a market | `market`, `fields[]?`, `mode` summary/raw |
| `get_ta_summary` | MTF TA rating per symbol | `symbols[]` ≤50, `timeframes[]`, `include_components` |
| `rank_by_ta` | Weighted MTF rank | `symbols[]` ≤50, `timeframes[]`, `weights{tf:number}` |
| `get_preset` | Preset filter config | `preset_name` |
| `list_presets` | Preset keys and descriptions | — |

- Schema quality: good, with some gaps. `additionalProperties:false`, enums for operators and sort order, `min/max` on limits, `examples` per filter item, and a `oneOf` value schema covering number, string, bool, `[n,n]`, `string[]` and `[field, pct]` via `prefixItems` (`src/api/schemas.ts:6-31`). `prefixItems`/`oneOf` may not be supported by every client. Gaps: `timeframes` items are plain strings with the valid list only in the description (`src/index.ts:560-564`); `markets` has no enum; `weights` is an untyped object; the `get_preset` description lists 7 presets while 14 exist (`src/index.ts:211` vs `src/resources/presets.ts:25-274`). Every input is re-validated by hand with precise messages (`src/api/validation.ts`). Annotations `readOnlyHint`/`idempotentHint` are set on every tool.
- Output format: JSON objects with keys mapped from TradingView's positional `d[]` array (`src/tools/screen.ts:164-171`), plus a uniform `metadata {retrieved_at, source, cache_hit, requested_count, returned_count, missing_symbols, unavailable_symbols}` (`src/utils/resultMetadata.ts:1-42`). TA output gives labels plus scores. Text content is **pretty-printed JSON (indent 2)** and the same object is duplicated in `structuredContent` (`src/index.ts:85-101`).
- Typical response size (method: rows × fields × ~10 tokens per pretty-printed key/value line, plus ~120 for metadata): `screen_stocks` default 20 × 8 ≈ 1.7–2k tokens; max 200 rows × ~37 extended columns ≈ 75k. `get_ta_summary` ≈ 60 tokens per symbol-TF with components, so 1 symbol × 4 TF ≈ 300 and 50 × 13 ≈ 40k. `rank_by_ta` 3 symbols ≈ 400. `list_fields` stock ≈ 104 entries × ~40 ≈ 4k. `get_market_metainfo` without `fields` returns the **whole upstream field list with no cap** (summary or raw), likely tens of thousands of tokens ❓ (not measured, no truncation in `src/api/metainfo.ts:100-135`). If a client forwards both text and structuredContent, all of these double.
- MCP resources / prompts / structured output: ✅ `outputSchema` per tool (`src/api/schemas.ts`, `src/index.ts:176` etc.) plus `structuredContent`, with a contract test (`src/tests/mcp-contracts.test.ts`). ✅ resources `preset://<key>` (`src/index.ts:725-760`). ❌ MCP prompts (the `.claude/commands/*.md` are Claude Code slash commands, not MCP prompts).
- Error messages useful to an LLM?: Input errors are excellent: "Invalid filter at index 2: missing required properties (value: undefined)", the list of valid operators and timeframes, "weights contains timeframe '1D' that is not being ranked" (`src/api/validation.ts:200-235`, `src/api/ta.ts:104-133`). Upstream errors are weak: an unknown field name gives a TradingView 4xx that surfaces only as `TradingView API error: 400 Bad Request`, and the body (which would name the bad field) is discarded (`src/api/client.ts:98-101`, `src/api/transport.ts:108-116`). Errors are returned as `{error}` JSON with `isError:true` (`src/index.ts:705-721`).

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | 278 `it()` cases (node:test via tsx), offline with mocked fetch. They cover filter mapping, exact TA columns per TF, score→label thresholds, weighting, missing/unavailable semantics, transport retries, CLI. Live integration suite (22 cases) runs on a weekly cron. No indicator-value tests (nothing is computed locally) | ✅ `src/tests/*.test.ts`, `src/tests/ta.test.ts:9-40,112-157`, `.github/workflows/integration.yml:5-6` |
| CI | GitHub Actions: test on Node 18/20 (build + test), weekly live integration, security workflow (npm audit and related), npm publish with provenance (`id-token: write`) | ✅ `.github/workflows/test.yml`, `integration.yml`, `security.yml`, `npm-publish.yml:9,50` |
| Typing | `strict` TS. Hand-written type guards for upstream responses (`src/api/client.ts:18-60`). Some `any` in tool wrappers and cache | ✅ `tsconfig.json`, `src/tools/ta.ts:13,24`, `src/utils/cache.ts:6` |
| Structure | `api/` (HTTP clients, validation, schemas), `tools/` (tool logic), `resources/` (presets), `utils/` (cache, rate limit, metadata), `cli/`. The MCP server and the CLI share the same classes | ✅ |
| Docs | Extensive: README, API_REFERENCE, fields, presets, COMMANDS, INTEGRATIONS, SPEC, CHANGELOG. Some claims go stale (example config pins 0.3.0) | ✅ / 📄 |
| Logging | Startup line to stderr only | ✅ `src/index.ts:767-768` |
| Error handling | Typed `UpstreamError` kinds (timeout/http/network/parse/response) with a retryable flag. Response bodies are disposed on HTTP errors | ✅ `src/api/transport.ts:23-37,64-79` |
| Security | No keys or secrets in the repo (NPM_TOKEN comes from GitHub secrets). Minimal dependencies (`node-fetch` + SDK). Market path segment is `encodeURIComponent`'d. stdio only, so no network exposure | ✅ `package.json:41-44`, `src/tools/metainfo.ts:39`, `src/api/metainfo.ts:105` |

## 9. Verdict
- Strengths:
  - True multi-timeframe in one request (13 TFs × ≤50 symbols) using provider-computed ratings, with a weighted MTF rank that **excludes** symbols with missing data instead of faking neutral.
  - The most capable free screener found so far: 18 operators including native `crosses_above/below` and `above%/below%` cross-field comparisons, 40+ markets including india, japan, hongkong, china, canada, plus ETF taxonomy filtering.
  - Strong MCP hygiene: `outputSchema` + `structuredContent`, readOnly/idempotent annotations, uniform provenance metadata (`source`, `retrieved_at`, `cache_hit`, `missing_symbols`), strict input validation with precise errors, contract tests and a weekly live integration test.
- Weaknesses:
  - Entirely dependent on undocumented TradingView endpoints (ToS and breakage risk, possibly delayed data). No OHLCV history, so no custom indicators, no verification and no fallback.
  - Indicator parameters are fixed to TradingView columns (RSI14, SMA50/200, EMA10…). Ratings are black-box. The catalogue mislabels `Recommend.All` as an analyst rating.
  - Token and UX issues: pretty-printed JSON duplicated in structuredContent, uncapped metainfo, the rate limiter blocks up to 60 s, one 300 s TTL for all TFs, and upstream 4xx bodies are discarded.
- Gaps: history and series output, configurable periods, WMA/HMA/VWMA/DEMA/TEMA, Supertrend/Ichimoku/pivots in the catalogue (though the columns may exist upstream), candlestick patterns, ETF holdings and premium/discount, remote transport.
- Design ideas worth reusing (ideas only, not code):
  - **Structured `{field, operator, value}` filter DSL** with cross-field values (`SMA50 crosses_above SMA200`, `close above_percent [SMA200, 10]`) and an `empty`/`not_empty` operator. In our server, evaluate it locally on computed indicators so it works on any provider.
  - **MTF rating table plus weighted rank**, with explicit `available:false` / `unavailable` states and `excluded_symbols[{symbol, reason}]`.
  - A uniform **result metadata envelope** on every response (source, retrieved_at, cache_hit, requested/returned counts, missing symbols).
  - Curated field catalogue for discoverability (`list_fields` by asset type and category) plus a raw live catalogue, with timeframe-suffixed field names (`RSI|60`) as the MTF addressing scheme.
  - Presets exposed as both a tool and MCP resources. Contract tests that pin exact upstream column names per TF.
- Mistakes to avoid:
  - The `|1D` suffix bug: assuming a uniform provider naming scheme without a live contract test. It silently made every daily rating "unavailable" until 0.7.2.
  - Calling "SMA50 > SMA200" a golden cross. Distinguish the state from the cross event and state the cross look-back window.
  - Discarding upstream error bodies, so the LLM cannot learn which field name was wrong.
  - One cache TTL for 1-minute and weekly data. Make TTL depend on the timeframe.
  - Tool descriptions that enumerate a subset (7 of 14 presets). Generate them from the source of truth.
  - Unbounded responses (metainfo). Always cap or paginate.

## Live test (added 2026-12-06; Node 26 portable, built from the lockfile with install scripts skipped)
- Starts on stdio in 2.5 s; 12 tools, about 6.3k tokens of tool descriptions. ✅ `_handson/results/fiale_tools.json`
- `get_ta_summary` on NASDAQ:AAPL, AMEX:SPY, NSE:RELIANCE, NSE:NIFTYBEES with timeframes 15, 60, 240, 1D, 1W: 4 of 4 answered,
  0.3-0.8 s, about 400 tokens each; `rank_by_ta` over the four symbols and `lookup_symbols` also answered. ✅ `_handson/results/fiale.json`
- Timeframes are the strings `15, 60, 240, 1D, 1W, 1M`; `15m` and `1h` are rejected with an error. ✅
- It returns TradingView's rating score and label per timeframe, not indicator values. The rank is the plain average of the
  timeframe scores (all weights 1 by default). Run on a Sunday (markets closed).
- The TradingView scanner endpoint itself answered, although the Python package `tradingview-screener` was 404 on PyPI.

## Matrix row
```json
{"repo": "fiale-plus/tradingview-mcp-server", "license": "MIT", "lang": "TypeScript", "mcp_sdk": "@modelcontextprotocol/sdk ^1.32.1 low-level Server, raw JSON Schema (no zod)", "transports": "stdio", "install": "npm/npx, source",
 "providers": "TradingView scanner + symbol-search (unofficial)", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "TA ratings 1,3,5,15,30,45,60,120,180,240,1D,1W,1M; screener daily (+suffix passthrough); snapshot only, no history", "weekly_monthly": "yes", "mtf_one_call": "yes", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "yes",
 "indicators_count": 0, "indicator_engine": "none local; TradingView-computed columns", "provider_indicators": "yes", "params_configurable": "no", "enough_history_long_ma": "unknown",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "yes", "ma_slope": "no", "price_ma_distance": "yes",
 "rsi": "yes", "rsi_wilder": "unknown", "macd": "no", "bollinger": "no", "atr": "yes", "vwap": "yes", "adx": "yes", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "yes", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "yes", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 12, "output_style": "pretty JSON objects + metadata envelope; TA labels+scores", "structured_output": "yes", "resources": "yes", "prompts": "no", "est_response_tokens": "screen 2k (20 rows) to 75k (200x37); TA 300 (1 sym x 4 TF) to 40k; metainfo uncapped",
 "tests": "yes", "indicator_value_tests": "no", "ci": "yes", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "unknown"}
```
Notes on matrix values: sma/ema/rsi/atr/adx/vwap = "yes" means the TradingView column is catalogued and requestable (fixed params, provider-computed), not a local implementation. `macd`/`stochastic`/`bollinger` = "no" because they are not catalogued or used, though raw column names would pass through (`src/api/validation.ts:224`). `us_intraday`/`india_intraday` = "yes" only as intraday TA rating snapshots, not intraday bars.
