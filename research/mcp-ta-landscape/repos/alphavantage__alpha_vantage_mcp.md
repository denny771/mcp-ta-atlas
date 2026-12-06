# alphavantage/alpha_vantage_mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `3ed9b05 2026-10-03` (shallow clone in `_repos/alphavantage__alpha_vantage_mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope read: `api/src/av_api/**` (registry, client, all tool modules), `mcp/src/av_mcp/{main,stdio_server,common,decorators,utils,tokens}.py`, `mcp/src/av_mcp/tools/*`, `mcp/lambda_function.py`, `template.yaml` (env), README, CHANGELOG, CLAUDE.md, skills/. Not read in detail: `oauth.py` internals, `cowork_connector/`, `analytics/`, `web/`, `examples/agent/`, `cli/` (CLI is a thin wrapper over the same registry).

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/alphavantage/alpha_vantage_mcp (hosted: https://mcp.alphavantage.co/mcp) | 📄 README.md:28 |
| License | MIT | tier_a_meta.json; `LICENSE` |
| Language | Python ≥3.13 (server); `api/` core ≥3.10 | ✅ `pyproject.toml:11`, `api/pyproject.toml:5` |
| Stars / forks | 231 / 60 | (GitHub API, 2026-12-05) |
| Last commit | 2026-10-03 `3ed9b05` | tier_a_meta.json |
| Open issues / open PRs | 1 / 3 | tier_a_meta.json |
| Contributors | 7 | tier_a_meta.json |
| MCP SDK + version | `mcp>=1.12.3` low-level `Server` (stdio); `awslabs-mcp-lambda-handler>=0.1.8` for HTTP | ✅ `pyproject.toml:15,19`; `mcp/src/av_mcp/stdio_server.py:163`; `mcp/lambda_function.py:168` |
| Transports | stdio; HTTP POST-only JSON on AWS Lambda (GET /mcp → 405, no SSE stream) | ✅ `mcp/src/av_mcp/stdio_server.py:257-271`; `mcp/lambda_function.py:319-326` |
| Install method | `uvx marketdata-mcp-server <KEY>` (PyPI), or hosted remote | ✅ `pyproject.toml:24-25`; 📄 README.md:40-43 |
| Remote hosting support | Yes, official hosted server with OAuth 2.1 (stateless JWT, AV key Fernet-encrypted inside the token); legacy `?apikey=` in URL deprecated | ✅ `mcp/lambda_function.py:255-313`, `mcp/src/av_mcp/tokens.py:24-31,60-80`; 📄 README.md:28-38 |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | Alpha Vantage only (`https://www.alphavantage.co/query`) | ✅ `api/src/av_api/client.py:9` |
| Free or paid; free-tier limits | Free key works; **no calls/min or calls/day numbers stated anywhere in repo**. Only stated limits: analytics tools "Free keys: up to 5 symbols / 1 metric". Rate-limit envelopes (`Information`/`Note`) are detected and mapped to `rate_limit` | ❌ (limits) · ✅ `api/src/av_api/tools/alpha_intelligence.py:145,184`; `api/src/av_api/client.py:129-140` |
| Official API or unofficial scraping (ToS risk) | Official API of the vendor itself | ✅ `api/src/av_api/client.py:9,167-171` |
| US daily / intraday | Daily/weekly/monthly (+ `_ADJUSTED` variants) and intraday 1–60 min, `extended_hours`, `month=YYYY-MM` history; `entitlement` = `delayed`(15-min)/`realtime` param added to stock + indicator tools (premium semantics, not documented as free) | ✅ `api/src/av_api/tools/core_stock_apis.py:6-42,45-186`; `api/src/av_api/registry.py:12-21,92-158` |
| India (NSE/BSE) daily / intraday | Not mentioned anywhere (no `.BSE`/NSE symbol examples, no exchange param). Daily docstring says "global equity" only | ❌ (searched `BSE`,`NSE`,`India`) · 📄 `api/src/av_api/tools/core_stock_apis.py:51` |
| Other top-10 markets | Not documented in repo beyond "global equity"; skill text claims US, China & EU | 📄 `skills/global-stock-analysis/SKILL.md:3`; ❓ per-market symbol formats |
| Provider returns indicators natively? | Yes — 53 indicator endpoints, one MCP tool each | ✅ `api/src/av_api/tools/technical_indicators_part1..4.py` (14+15+15+9 `@tool`) |
| Fallback between providers | None | ❌ |
| Symbol handling | Pass-through string; `SYMBOL_SEARCH` tool for lookup; no normalization | ✅ `api/src/av_api/tools/core_stock_apis.py:254-275` |
| Adjusted vs unadjusted prices | `TIME_SERIES_DAILY` is raw; separate `*_ADJUSTED` tools; intraday `adjusted=True` default. Indicators have **no adjusted flag**; whether AV computes them on adjusted data is not documented | ✅ `core_stock_apis.py:9,51,71-94`; ❓ indicators |
| Timezones; sessions; holiday calendars | Not handled (raw provider timestamps); `MARKET_STATUS` open/closed only | ❌ · ✅ `core_stock_apis.py:277-287` |
| Currency handling | None | ❌ |
| Caching | None | ❌ (searched `cache`) |
| Rate-limit handling / retries | No retry/backoff. AV HTTP-200 error envelopes mapped to `{error:{type:invalid_api_key|invalid_request|rate_limit}}` returned as a **normal (non-isError) result**. Every `Information` key is classed `rate_limit` (AV may also use it for non-rate-limit notices — verify hands-on). `httpx.Client()` created with no timeout → httpx default 5 s; timeout → `UpstreamTimeoutError` | ✅ `api/src/av_api/client.py:86-142,185-198,47` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals | Indicators: 1min, 5min, 15min, 30min, 60min, daily, weekly, monthly (VWAP intraday only) | ✅ `technical_indicators_part1.py:18-19,361-376` |
| Intraday history depth | Indicators: default "most recent 30 days" of intraday; `month=YYYY-MM` back to 2000-01 | 📄 docstring `technical_indicators_part1.py:23-27` |
| Multi-timeframe in one call? | No — one interval per call | ✅ (signatures) |
| Higher TFs fetched natively or resampled? | Native provider endpoints | ✅ |
| Timeframe alignment method | N/A (provider) | ❌ |
| Current unfinished candle treatment | Not handled/documented | ❌ / ❓ provider |
| Lookahead-bias risk | N/A (no local resampling) | ❌ |
| MTF summary / confluence output | None | ❌ |

## 4. Indicators
- Full list (all provider-computed, one tool per endpoint, params configurable): SMA, EMA, WMA, DEMA, TEMA, TRIMA, KAMA, MAMA, VWAP, T3, MACD, MACDEXT, STOCH, STOCHF, RSI, STOCHRSI, WILLR, ADX, ADXR, APO, PPO, MOM, BOP, CCI, CMO, ROC, ROCR, AROON, AROONOSC, MFI, TRIX, ULTOSC, DX, MINUS_DI, PLUS_DI, MINUS_DM, PLUS_DM, BBANDS, MIDPOINT, MIDPRICE, SAR, TRANGE, ATR, NATR, AD, ADOSC, OBV, HT_TRENDLINE, HT_SINE, HT_TRENDMODE, HT_DCPERIOD, HT_DCPHASE, HT_PHASOR = **53** ✅ (README table 📄 README.md:850-906 matches code). Common params: `symbol, interval, time_period, series_type(close|open|high|low), month, datatype(csv default)`; MACD `fastperiod/slowperiod/signalperiod` only sent when non-default (`technical_indicators_part1.py:442-489`); BBANDS `nbdevup/nbdevdn` typed **int** (no 2.5σ) and `matype 0-8` (`technical_indicators_part3.py:331-333`). The `matype` 0–8 map and HT_*/MAMA/T3 names mirror TA-Lib's catalogue (observation only; implementation not visible).
- Moving averages: SMA/EMA/WMA/DEMA/TEMA/TRIMA/KAMA/MAMA/T3 ✅; HMA ❌; VWMA ❌; golden/death cross ❌; slope ❌; price-vs-MA distance ❌ (raw series only, LLM must compute).
- Correctness (provider-side; nothing computed locally):
  - EMA seeding: ❓ not documented in repo.
  - RSI smoothing: ❓ not documented.
  - ATR smoothing: ❓ not documented.
  - Warm-up: ❓ provider.
  - Enough history for long MAs: provider computes over its own full history; for intraday the default window is 30 days (`technical_indicators_part1.py:24-25`) — an SMA200 on 60min over 30 days is computable but only ~ (30×6.5−200) regular-hour values; ❓ whether AV pre-warms beyond the month.
  - NaN handling: N/A (provider output passed through as CSV/JSON text).
  - No formulas documented anywhere in repo ❌ (searched `formula`, `wilder`, `smooth`).

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | None (MIDPOINT/MIDPRICE only) | ❌ |
| Candlestick patterns | None | ❌ |
| Chart patterns | None | ❌ |
| Divergences | None | ❌ |
| Volume analysis | VWAP (intraday), OBV, AD, ADOSC, MFI via provider | ✅ `technical_indicators_part1.py:361`, `part4.py:5,43,89`, `part3.py:5` |
| Relative strength vs index | No RS tool; `ANALYTICS_FIXED/SLIDING_WINDOW` (correlation, variance, returns across ≤5 symbols on free key) could approximate | ✅ `alpha_intelligence.py:133-199` |
| Signal scoring / composite rating | None | ❌ |
| Screener | `TOP_GAINERS_LOSERS` only | ✅ `alpha_intelligence.py:71` |
| Backtesting | None | ❌ |
| Alerts | None | ❌ |
| Chart images | None (README shows clients drawing artifacts) | ❌ |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | `ETF_PROFILE`: holdings, sector/asset allocation | ✅ `api/src/av_api/tools/fundamental_data.py:47-65` (docstring 📄 for content) |
| Expense ratio | Same tool ("net assets, expense ratio, turnover") | 📄 `fundamental_data.py:50-52` |
| AUM | Net assets via `ETF_PROFILE` | 📄 `fundamental_data.py:52` |
| NAV vs price | None | ❌ |
| Tracking error | None | ❌ |
| Sector/country exposure | Sector yes (ETF_PROFILE); country ❌ | 📄 `fundamental_data.py:50` |
| ETF overlap | None | ❌ |
Index data: `INDEX_DATA` (200+ indices, daily/weekly/monthly OHLC only, US examples) + `INDEX_CATALOG` ✅ `api/src/av_api/tools/index_data.py:6-46`.

## 7. LLM / MCP tool design
- **Tool count: 133** = 130 flat data tools + 3 legacy meta-tools (`TOOL_LIST`, `TOOL_GET`, `TOOL_CALL`), same set on stdio and Lambda ✅ `mcp/src/av_mcp/stdio_server.py:164`, `mcp/lambda_function.py:176-177`. Breakdown of `@tool`: core 12, options 7, alpha_intelligence 7, commodities 13, crypto 5, economic 10, forex 4, fundamental 13, technical 53, index 2, congress 2, ping 2 (`PING`, and a demo `ADD_TWO_NUMBERS` shipped to production — `api/src/av_api/tools/ping.py:4-11`). `openai.py` SEARCH/FETCH excluded (`api/src/av_api/registry.py:256-258`).
- Tool-count history (important design lesson, 📄 CHANGELOG.md:28-49, 82-93): v0.2 category filter via URL → v0.3 **progressive discovery: only 3 meta-tools** ("~25,000 tokens → minimal") → now back to the **flat ~130-tool catalog** with meta-tools kept only for cached clients (`CLAUDE.md:38`). Reason not stated; code comments repeatedly cite "Software Directory Policy" (connector directories), e.g. `api/src/av_api/registry.py:78`.
- Tools table (indicator family, representative): `SMA|EMA|WMA|DEMA|TEMA|RSI(symbol, interval, time_period, series_type, month?, datatype?, entitlement?, return_full_data?)`; `MACD(symbol, interval, series_type, month?, fastperiod=12, slowperiod=26, signalperiod=9, …)`; `BBANDS(+nbdevup:int, nbdevdn:int, matype:int)`; `ATR/ADX(symbol, interval, time_period, month?)`; `VWAP(symbol, interval[intraday], month?)`; `OBV(symbol, interval, month?)`. Price: `TIME_SERIES_INTRADAY(symbol, interval, adjusted=true, extended_hours=true, month?, outputsize=compact|full)`, `TIME_SERIES_DAILY[_ADJUSTED](symbol, outputsize)`, `TIME_SERIES_WEEKLY/MONTHLY[_ADJUSTED](symbol)`, `GLOBAL_QUOTE`, `REALTIME_BULK_QUOTES(≤100 symbols)`, `SYMBOL_SEARCH(keywords)`, `MARKET_STATUS()`. Meta: `TOOL_LIST()`, `TOOL_GET(tool_name: str|str[])`, `TOOL_CALL(tool_name, arguments)`. Every tool gets `return_full_data: bool` (`api/src/av_api/registry.py:161-219,230`).
- Schema quality: auto-generated from signatures/docstrings; types only (string/integer/boolean), **no enums** for interval/series_type/datatype. Two separate generators: stdio uses first docstring line containing the param name (`api/src/av_api/registry.py:330-338`), Lambda parses the `Args:` block line-by-line (`mcp/src/av_mcp/decorators.py:31-44`). Both drop continuation lines, so the **allowed `interval` values are lost** for every indicator; in the stdio path the `month` description is taken from the line `...daily, weekly, monthly` (substring match on "month") → `month` is described as "1min, 5min, …, monthly" (`technical_indicators_part1.py:19` vs `registry.py:334`). Optional params typed plain `string` so a JSON `null` fails validation (`registry.py:328,352-368`). Data tools declare `openWorldHint: false` although they call the internet (`registry.py:26-30`).
- Output format: raw provider payload, **CSV by default** (`datatype="csv"`), or AV JSON; no summarisation. stdio returns text **and** `structuredContent` built from the same result — CSV is wrapped as `{"result": "<csv>"}`, i.e. the data appears twice in the response ✅ `stdio_server.py:222-229`, `registry.py:41-58`.
- Typical response size: indicators have **no limit/outputsize param** — daily returns full history; intraday 30 days. Estimate: daily SMA ≈ 5,000–6,500 rows × ~22 chars ≈ 110–140 KB ≈ 27–35K tokens; 5min intraday 30 days with extended hours ≈ 3–6K rows ≈ 15–36K tokens (rows × chars/4). Above `MAX_RESPONSE_TOKENS` (default 32,000, chars/4 heuristic, `client.py:12,72-83`) a preview is returned: CSV → first ~64 KB (~16K tokens) (`mcp/src/av_mcp/common.py:68-76`); JSON → **only 2 data points** of the series (`common.py:8,29-33`) plus a `data_url` to an S3/CDN copy when configured (`common.py:98-133`). `return_full_data=true` bypasses the cap. Tool list itself ≈ 133 × ~250 tokens ≈ 33K tokens (estimate from schema size; CHANGELOG.md:47 cites ~25K for the older 50+ tool catalog). `CLAUDE.md:54` still says 8,192 (stale; CHANGELOG.md:11 raised it to 32,000; `template.yaml:219`).
- MCP resources / prompts / structured output: no resources (Lambda strips the advertised capability, `lambda_function.py:351-359`), no prompts; permissive outputSchema `{"type":"object","additionalProperties":true}` on every data tool (`registry.py:38`).
- Error messages useful to an LLM?: Partly — typed envelopes with `detail` hints (`client.py:105-140`), unknown tool lists 10 names (`registry.py:371-375`), schema-validation errors joined (`registry.py:362-368`). But AV errors come back as successful results, not `isError`.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests | **None in repo** (CLAUDE.md says `uv run pytest`) | ❌ (no `tests/`, no `test_*.py`) · 📄 `CLAUDE.md:32` |
| CI | Deploy (SAM → Lambda) and publish (PyPI/ClawHub) workflows only; no test/lint job | ✅ `.github/workflows/deploy.yml`, `publish-*.yml` |
| Typing | Type hints on tools; return types loose (`dict | str`) | ✅ |
| Structure | uv workspace: `api/` (registry + client, reused by CLI and MCP), `mcp/` (stdio + Lambda + OAuth), `cli/` | ✅ `pyproject.toml:1-2` |
| Docs | Very long client-setup README; per-tool table; skill markdown | 📄 |
| Logging | loguru; hosted path logs method, tool name, **full tool arguments** and SHA-256 of API key per call | ✅ `mcp/src/av_mcp/utils.py:255-260` |
| Error handling | Typed `ToolError` hierarchy; unknown tool → JSON-RPC METHOD_NOT_FOUND | ✅ `api/src/av_api/errors.py`, `stdio_server.py:239-255` |
| Security | Keys via arg/env/OAuth; explicit raw key beats OAuth token; CORS `*`; large responses uploaded to a CDN bucket and URL returned (`utils.py:157-194`); sync `httpx` called inside async handler (blocks loop) `stdio_server.py:218` → `client.py:185`; no secrets committed (`.env.example` placeholders) | ✅ `mcp/src/av_mcp/utils.py:16-88` |

## 9. Verdict
- Strengths: vendor-official, covers 53 provider indicators + 20 yrs daily + intraday-by-month; very polished hosted remote (OAuth, Claude/ChatGPT directory listing); explicit large-response policy (token estimate → preview → full-data opt-in / CDN link) instead of silently flooding context.
- Weaknesses: 133-tool flat catalog (~33K tokens of schemas) with near-duplicate indicator tools; no row limit on indicator outputs (full history per call); lossy auto-generated schemas (interval enum lost, `month` mis-described); errors returned as success payloads; no tests; demo `ADD_TWO_NUMBERS` in prod.
- Gaps: no India/NSE/BSE guidance, no HMA/VWMA/Supertrend/Ichimoku/pivots, no MTF, no cross/slope/distance signals, no caching (each indicator call burns free-tier quota), no formula documentation.
- Design ideas worth reusing: (1) response budget: estimate tokens, return a structured preview with `total_count/truncated` markers and a `return_full_data` escape hatch; (2) shared annotations + derived human titles for all tools; (3) dual exposure: full catalog + `TOOL_LIST/TOOL_GET/TOOL_CALL` meta-tools for clients with small context; (4) normalising vendor HTTP-200 error envelopes into typed error kinds.
- Mistakes to avoid: one tool per indicator endpoint (tool explosion); defaulting to full history with no `limit`; generating schemas by naive docstring substring matching; echoing the same payload as text + structuredContent; classifying every vendor notice as rate-limit; shipping demo tools.

## Matrix row
```json
{"repo": "alphavantage/alpha_vantage_mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp>=1.12.3 lowlevel Server + awslabs-mcp-lambda-handler", "transports": "stdio, HTTP POST (Lambda, no SSE)", "install": "uvx marketdata-mcp-server / hosted OAuth",
 "providers": "Alpha Vantage", "free_data": "yes", "official_api": "yes",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "no", "india_intraday": "no", "other_top10": "readme",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "1min,5min,15min,30min,60min,daily,weekly,monthly", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 53, "indicator_engine": "provider (Alpha Vantage endpoints)", "provider_indicators": "yes", "params_configurable": "yes", "enough_history_long_ma": "unknown",
 "sma": "yes", "ema": "yes", "wma": "yes", "hma": "no", "vwma": "no", "dema_tema": "yes", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "unknown", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "yes", "adx": "yes", "stochastic": "yes", "supertrend": "no", "ichimoku": "no", "obv": "yes", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "yes", "etf_expense_aum": "readme", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 133, "output_style": "raw provider CSV/JSON, preview when >32K tokens", "structured_output": "yes", "resources": "no", "prompts": "no", "est_response_tokens": "15-35K per indicator call (full history); ~33K tokens of tool schemas",
 "tests": "no", "indicator_value_tests": "no", "ci": "yes", "typing": "yes", "caching": "no", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "yes"}
```
