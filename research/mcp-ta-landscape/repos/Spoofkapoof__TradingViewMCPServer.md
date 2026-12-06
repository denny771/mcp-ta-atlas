# Spoofkapoof/TradingViewMCPServer

> Deep-dive notes. Analysis date: 2026-12-06. Commit reviewed: `5ada097 2026-06-26`.
> Marks: ✅ verified in code (`path:line`) · 📄 README/docs only · ❌ absent · ❓ unknown.
> Paths are relative to `tradingview_mcp/`. Read: `server.py` (tool section), `indicators/`, `api/alpha_vantage.py`, `config.py`,
> parts of tests and CI. Not read in depth: `pine_script/`.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/Spoofkapoof/TradingViewMCPServer (`homepage` field points to `lev-corrupted/TradingViewMCPServer`) | GitHub API |
| License | MIT | `LICENSE` |
| Language | Python | ✅ |
| Stars / forks | 64 / 20 | GitHub API, 2026-12-05 |
| Created / last commit | 2025-10-04 / 2026-06-26 | |
| Open issues / PRs; contributors | 0 / 0; 2 | |
| MCP SDK | `mcp[cli]>=1.12.0` (FastMCP) | ✅ `requirements.txt`, `server.py:43` |
| Transports | stdio, streamable HTTP | ✅ `server.py:1431,1433` |
| Install | pip / uv, Docker, docker-compose | ✅ repo root |

Despite the name, I saw no TradingView data in the data path: prices come from Alpha Vantage.

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers | Alpha Vantage only (stocks, forex, crypto); needs `ALPHA_VANTAGE_API_KEY` | ✅ `api/alpha_vantage.py` |
| Free tier | Limiter allows 5 calls/min; a 25/day constant is defined but the limiter does not use it | ✅ `config.py:11-12` |
| History | `outputsize="compact"` (about 100 bars) and no tool passes `"full"` | ✅ `server.py:167` |
| Symbols | Any 6-letter alphabetic string is treated as forex; strips `/ _ - .`-style separators | ✅ `utils/asset_detector.py` |
| India / other markets | No suffix handling or exchange awareness | ❓ (provider-dependent) |
| Quotes | Stock `bid` = `ask` = last price; crypto bid/ask are synthesised at ±0.1% | ✅ `api/alpha_vantage.py:343-345, 293-302` |
| Native indicators | Not used; all computed locally | ✅ |
| Fallback | None | ❌ |
| Caching | In-memory: quotes 300 s, history 900 s | ✅ `api/cache.py`, `config.py` |
| Retry | A retry decorator exists but cannot trigger: the request function catches the exceptions itself | ✅ `api/alpha_vantage.py` `_make_request` |
| Adjusted prices, timezones, calendars, currency | No handling seen | ❌ |

## 3. Timeframes & MTF
- Map: 5m, 15m, 30m, 1h, 4h, 1d. **`4h` silently becomes daily**; any unknown string becomes 60min. No weekly or monthly.
  ✅ `config.py:172-179`, `api/alpha_vantage.py:374`
- The response echoes the requested timeframe, so a "4h" result is daily data labelled 4h. ✅
- No MTF tool, resampling, unfinished-candle handling or confluence. ❌

## 4. Indicators
SMA, EMA, RSI, MACD, ADX, Ichimoku, Stochastic, CCI, Williams %R, Bollinger, ATR, VWAP (12). Also pivots, Fibonacci,
volume profile, support/resistance, gaps. An OBV function exists but no tool exposes it (`indicators/volume.py:200`).

| Topic | Finding | Source |
|---|---|---|
| MA periods | Fixed at 20/50/100/200; not a tool argument | ✅ `config.py:155` |
| SMA200 / EMA200 | **Never returned**: only ~100 bars are fetched, and the key is silently omitted | ✅ `indicators/trend.py:53-80` |
| EMA | SMA seeded, but computed on only `2 × period` bars; returns a plain mean if history is too short | ✅ `indicators/trend.py:24-46,75` |
| RSI | Simple average of the last 14 changes (Cutler), not Wilder | ✅ `indicators/momentum.py:129-166` |
| MACD | Signal line rebuilt from 36-bar windows; falls back to `macd × 0.9` | ✅ `indicators/trend.py:81-125` |
| ADX | `adx = dx  # Simplified`: reports DX as ADX, with EMA smoothing instead of Wilder | ✅ `indicators/trend.py:191` |
| Ichimoku | Cloud spans not displaced | ✅ `indicators/trend.py` |
| ATR | Simple average of true ranges | ✅ `indicators/volatility.py:80-112` |
| Bollinger | Population standard deviation | ✅ `indicators/volatility.py:13-43` |
| VWAP | Over the last N candles; not anchored to the session | ✅ `indicators/volume.py:18-34` |
| Pivots | Built from the **newest bar of the requested timeframe** (default 1h), not the previous completed period | ✅ `indicators/support_resistance.py:71-96`, `server.py:516` |

**Measured vs TA-Lib 0.8.4** (`_handson/accuracy_extra.py`; latest value computed from the newest 100 bars, over the last 100 end
dates; SPY / RELIANCE.NS daily): SMA50 and Bollinger upper match (≈5e-6, rounding). Max error: EMA20 0.73 / 1.63;
RSI14 **20.6 / 23.9** (median 4.4); ATR14 3.09 / 4.47; MACD line 0.04 / 0.08; MACD signal **2.34 / 11.2**.

## 5. Beyond indicators
- Correlation: ❗ `calculate_correlation` reads a **hard-coded table**; an unlisted pair returns `0.0`, "VERY WEAK". `period` is
  ignored but echoed as `period_days`. ✅ `server.py:431-484`, `config.py:187+`
- Gaps: ❗ **direction is inverted** under the newest-first order the rest of the code assumes: the loop calls the newer bar
  `prev`, so a jump up is reported as `gap_down` (reproduced with a two-bar input). Fill status is judged only from the current
  price. ✅ `indicators/support_resistance.py:159-200`, `server.py:945-980`
- Support/resistance: swing points, but returns the three highest highs and three lowest lows, not the levels nearest price. ✅
  `indicators/support_resistance.py:58-59`
- `analyze_pair`: only moving averages and Bollinger; BUY/SELL decided from %B alone. ✅ `server.py:356-428`
- 8 Pine Script tools (validate, document, autocomplete, "test"); `test_pine_script` only validates and says full backtesting
  needs TradingView. ✅ `server.py:1027-1375`, `pine_script/sandbox.py`
- Screener, backtest, divergence, alerts, charts, relative strength: ❌

## 6. ETF-specific
None. ❌

## 7. Tool design
- 33 tools; inputs are mostly `symbol`, `timeframe` (free string, default `1h`), sometimes `period`. ✅ `server.py`
- One tool per indicator, plus utilities. Returns plain dicts with a fixed "interpretation" sentence. No enums. ✅
- One resource (`forex://pairs`). ✅ `server.py:1004`. Prompts: none seen.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests | pytest for indicators, cache, utils, Pine; indicator tests assert types, positivity and ordering, **not values** | ✅ `tests/test_indicators.py` |
| CI | tests + coverage, lint; mypy step ends in `|| true` | ✅ `.github/workflows/test.yml:33-77` |
| Structure | api / indicators / pine_script / utils; `logging` to stderr and a file | ✅ |

## 9. Verdict
- **Strengths:** clean module layout; forex, crypto and stocks behind one symbol argument; Pine Script helpers.
- **Weaknesses:** 100-bar history, silent timeframe substitution, simplified formulas, values presented as real that are not
  (correlation, bid/ask), inverted gap direction.
- **Gaps:** MTF, long MAs, adjusted data, India.
- **Mistakes to avoid:** silently substituting a timeframe; omitting a requested value without saying why; returning a default
  where the answer is "unknown"; fallback constants such as `macd × 0.9`; tests that cannot catch a wrong number.

## Matrix row
```json
{"repo": "Spoofkapoof/TradingViewMCPServer", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp[cli]>=1.12 (FastMCP)", "transports": "stdio, streamable-http", "install": "pip/uv, Docker",
 "providers": "Alpha Vantage", "free_data": "yes", "official_api": "yes",
 "us_daily": "yes", "us_intraday": "unknown", "india_daily": "unknown", "india_intraday": "unknown", "other_top10": "unknown",
 "etf_support": "unknown", "index_support": "unknown",
 "intervals": "5m,15m,30m,1h,1d (4h = daily)", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 12, "indicator_engine": "hand-written Python", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "no", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "yes", "adx": "yes", "stochastic": "yes", "supertrend": "no", "ichimoku": "yes", "obv": "no", "pivots": "yes",
 "support_resistance": "yes", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "yes", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 33, "output_style": "dicts with interpretation text", "structured_output": "unknown", "resources": "yes", "prompts": "no", "est_response_tokens": "small (not measured)",
 "tests": "yes", "indicator_value_tests": "no", "ci": "yes", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "yes", "adjusted_prices": "no"}
```
