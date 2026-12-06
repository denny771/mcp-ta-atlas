# <owner>/<repo>

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `<short sha> <date>` (shallow clone in `_repos/<owner>__<repo>`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | | |
| License | | |
| Language | | |
| Stars / forks | | (GitHub API, 2026-12-05) |
| Last commit | | |
| Open issues / open PRs | | |
| Contributors | | |
| MCP SDK + version | e.g. `mcp>=1.9` / `fastmcp 2.x` / `@modelcontextprotocol/sdk ^1.12` | |
| Transports | stdio / SSE / streamable HTTP | |
| Install method | pip / uvx / npx / Docker / source | |
| Remote hosting support | | |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | | |
| Free or paid; free-tier limits | | |
| Official API or unofficial scraping (ToS risk) | | |
| US daily / intraday | | |
| India (NSE/BSE) daily / intraday | | |
| Other top-10 markets (China, Japan, Euronext, HK, Taiwan, Korea, Canada) | | |
| Provider returns indicators natively? | | |
| Fallback between providers | | |
| Symbol handling (AAPL, RELIANCE.NS, ^NSEI, 7203.T) | | |
| Adjusted vs unadjusted prices; corporate actions | | |
| Timezones; sessions; holiday calendars | | |
| Currency handling | | |
| Caching | | |
| Rate-limit handling / retries | | |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | | |
| Intraday history depth | | |
| Multi-timeframe in one call? | | |
| Higher TFs fetched natively or resampled? | | |
| Timeframe alignment method | | |
| Current unfinished candle treatment | | |
| Lookahead-bias risk | | |
| MTF summary / confluence output | | |

## 4. Indicators
- Full list (name → default params → configurable? → source: provider/local → implementation):
- Moving averages: types (SMA/EMA/WMA/HMA/VWMA/DEMA/TEMA), crossover detection (golden/death), MA slope, price-vs-MA distance:
- Correctness:
  - EMA seeding (SMA seed vs first value vs pandas `ewm(adjust=…)`):
  - RSI smoothing (Wilder RMA vs SMA vs EMA):
  - ATR smoothing:
  - Warm-up period handling:
  - Enough history fetched for long MAs (e.g. SMA200 daily ≈ 10 months; SMA200 weekly ≈ 4 years)?
  - NaN handling / serialization of NaN:

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | | |
| Candlestick patterns | | |
| Chart patterns | | |
| Divergences | | |
| Volume analysis (VWAP, OBV, volume profile) | | |
| Relative strength vs index/sector | | |
| Signal scoring / composite rating | | |
| Screener | | |
| Backtesting | | |
| Alerts | | |
| Chart images | | |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | | |
| Expense ratio | | |
| AUM | | |
| NAV vs price (premium/discount) | | |
| Tracking error | | |
| Sector/country exposure | | |
| ETF overlap | | |

## 7. LLM / MCP tool design
- Tool count:
- Tools (name → purpose → inputs): table
- Schema quality (types, enums, descriptions):
- Output format (raw arrays / summary / interpretation):
- Typical response size (estimate in tokens, say how estimated):
- MCP resources / prompts / structured output (outputSchema):
- Error messages useful to an LLM?:

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | | |
| CI | | |
| Typing | | |
| Structure | | |
| Docs | | |
| Logging | | |
| Error handling | | |
| Security (API keys, secrets in repo, risky deps, network exposure) | | |

## 9. Verdict
- Strengths:
- Weaknesses:
- Gaps:
- Design ideas worth reusing (ideas only, not code):
- Mistakes to avoid:

## Matrix row
```json
{"repo": "", "license": "", "lang": "", "mcp_sdk": "", "transports": "", "install": "",
 "providers": "", "free_data": "", "official_api": "",
 "us_daily": "", "us_intraday": "", "india_daily": "", "india_intraday": "", "other_top10": "",
 "etf_support": "", "index_support": "",
 "intervals": "", "weekly_monthly": "", "mtf_one_call": "", "resample_htf": "", "unfinished_candle_handling": "", "mtf_confluence": "",
 "indicators_count": 0, "indicator_engine": "", "provider_indicators": "", "params_configurable": "", "enough_history_long_ma": "",
 "sma": "", "ema": "", "wma": "", "hma": "", "vwma": "", "dema_tema": "", "ma_crossover": "", "ma_slope": "", "price_ma_distance": "",
 "rsi": "", "rsi_wilder": "", "macd": "", "bollinger": "", "atr": "", "vwap": "", "adx": "", "stochastic": "", "supertrend": "", "ichimoku": "", "obv": "", "pivots": "",
 "support_resistance": "", "candlestick_patterns": "", "chart_patterns": "", "divergence": "", "volume_profile": "", "relative_strength": "", "signal_scoring": "", "screener": "", "backtesting": "", "alerts": "", "chart_images": "",
 "etf_holdings": "", "etf_expense_aum": "", "etf_premium_discount": "", "etf_overlap": "",
 "tool_count": 0, "output_style": "", "structured_output": "", "resources": "", "prompts": "", "est_response_tokens": "",
 "tests": "", "indicator_value_tests": "", "ci": "", "typing": "", "caching": "", "rate_limit_handling": "", "fallback_providers": "", "symbol_normalization": "", "adjusted_prices": ""}
```
Values for feature keys: `"yes"` (✅ verified in code), `"readme"` (📄 only), `"no"` (❌), `"unknown"` (❓). Free-text keys (providers, intervals, indicator_engine, mcp_sdk, transports, install, output_style, est_response_tokens) are short strings. `indicators_count` and `tool_count` are integers counted from code.
