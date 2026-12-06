# mphinance/momentum-mcp

> Deep-dive notes. Analysis date: 2026-12-06. Commit reviewed: `898682b 2026-10-21`.
> Marks: ✅ verified in code (`path:line`) · 📄 README/docs only · ❌ absent · ❓ unknown.
> Paths are relative to `mcp_server/`. Read: `data.py`, `technicals.py`, the multi-timeframe part of `scanline/tools.py`,
> `tv_analysis.py` (partly), tool registration and entry point in `server.py`, parts of `cache.py`, `screener.py`,
> `watchlist.py`, `backtest.py`. Not read: options, EDGAR, news, macro, market-regime, knowledge and TickerTrace internals.
> Not installed or run, apart from one extracted function (section 3).

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/mphinance/momentum-mcp | |
| License | Apache-2.0 | `LICENSE` |
| Language | Python | ✅ |
| Stars / forks | 37 / 11 | GitHub API, 2026-12-05 |
| Created / last commit | 2026-03-16 / 2026-10-21 | |
| Open issues / PRs; contributors | 0 / 1; 6 | |
| MCP SDK | `fastmcp>=3.0` | ✅ `requirements.txt`, `server.py:20` |
| Transports | SSE (default), HTTP, streamable HTTP, stdio | ✅ `server.py` entry point |
| Install | `requirements.txt` | ✅. ❗ It requires `tradingview-screener`, which PyPI answered 404 for on 2026-12-05 and 2026-12-06; `server.py:26` imports it at startup through `screener.py:15`, so a fresh install should fail while that lasts (not run) |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers | Yahoo via yfinance; TradingView scanner and `tradingview-ta`; TickerTrace (ETF holdings, no key); TraderDaddy (needs `TRADERDADDY_*` login); SEC EDGAR; news | ✅ `data.py`, `scanline/screener.py`, `tv_analysis.py`, `traderdaddy.py:162-164` |
| Official | yfinance and the TradingView access are unofficial | |
| Adjusted prices | `auto_adjust=True` | ✅ `data.py` |
| Intervals (history) | 1m … 1mo, validated against a list, with periods | ✅ `data.py` |
| India | yfinance tickers are passed through (so `.NS` should work, not tested). The scanline screener has no India market; `tradingview-ta` tries US, CFD and crypto exchanges only | ✅ `scanline/screener.py:50-57`, `tv_analysis.py:40-45` |
| Fallback providers | None for the same data | ❌ |
| Caching | TTL depends on whether the **US** market is open; concurrent identical requests share one upstream call. Holiday list is hard-coded for 2025-2026 | ✅ `cache.py:43,127` |
| Rate limits | yfinance calls serialised with a lock; TradingView 429 turned into a clear error | ✅ `data.py`, `scanline/screener.py:101` |
| Currency, exchange timezones | No handling seen | ❓ |

## 3. Timeframes & MTF
- `scan_analyze`: **one call** returns RSI and MACD bias on 1h, 4h, 1d, 1w and 1 month with an alignment verdict, from
  TradingView's own precomputed fields. ✅ `scanline/tools.py:787-960`
- ❗ **The verdict ignores "mixed" timeframes.** Only bull/bear rows are graded, so one bullish and four mixed timeframes
  returns `fully aligned bullish`. Reproduced by running the extracted function on a made-up row. ✅ `scanline/tools.py:943`
- Missing timeframes are skipped without saying so. The month is labelled `1m` here, while `scan_technical_rating` takes
  `1m` as one minute and `1mo` as month. ✅ `scanline/tools.py:736-790`
- `scan_technical_rating` returns TradingView's rating for several requested timeframes in one call. ✅
- Three screener presets align RSI/MACD across daily, weekly, monthly. ✅ `scanline/presets.py:619-668`
- No resampling and no unfinished-candle handling. ❌

## 4. Indicators
- Local (`pandas_ta`, daily bars only): RSI14, MACD 12/26/9, EMA 8/21/34/55/89, SMA 50/100/200, ADX14 with ±DI, ATR14,
  Williams %R, Stochastic, Bollinger 20/2, CCI20, volume SMA20. Periods fixed. ✅ `technicals.py:79-132`
- Default history is 1 year; when SMA100/200 cannot be computed the response **says why** (`data_notes`). ✅ `technicals.py:148+`
- RSI smoothing and warm-up are whatever `pandas_ta` does. ❓ Not accuracy-tested here.
- Today's unfinished bar goes into the indicators, and `close` is replaced by a separate live price. ✅ `technicals.py:74`
- ❗ Summary text calls a MACD-above-signal **state** a "bullish crossover", and calls the histogram "expanding" when it is
  positive and "contracting" when negative, regardless of whether it grew or shrank. ✅ `technicals.py:261,266`
- VWAP and many other TradingView fields can be filtered on in screens, but I saw no local VWAP, Supertrend, Ichimoku,
  OBV or pivot calculation. ❌

## 5. Beyond indicators
- Screeners: TradingView presets and custom filters, plus a 28-tool `scan_` engine (factor presets, breadth, sector
  rotation, sector-relative strength, EMA-stack scan, gaps). ✅ `server.py`, `scanline/tools.py`
- Screen filters include `crosses`, `crosses_above`, `crosses_below` between fields (e.g. SMA50 over SMA200). ✅
  `scanline/screener.py:135-140`
- Pattern: Volatility Contraction Pattern screen. ✅ `vcp_screener.py`
- Backtesting with next-bar entry (`shift(1)`), slippage, stops, walk-forward and sweeps. ✅ `backtest.py:316-417`
- Candlestick chart images with EMA overlays. ✅ `charts.py`
- Position sizing, options analysis, fundamentals, news, SEC filings, market-regime tools. ✅ tool list
- Price/indicator divergence: ❌ (`etf_divergences` means institutions trading the same stock in opposite directions).
- Alerts: `watchlist.py` has scan-and-store alert functions, but I found no MCP tool or other module calling them. ❌

## 6. ETF-specific
17 TickerTrace tools on institutional ETF activity (71 tracked funds, per a tool docstring): fund detail, holdings changes, sector flow, which funds trade a stock. 📄 The tools only forward calls to `api.tickertrace.pro` (`tickertrace.py:41,122`); "top holdings" and "AUM" appear in a docstring and I did not see a response, so both are README-level. Expense ratio, premium/discount and two-fund overlap: ❌ (none seen).

## 7. Tool design
- 101 tools: 56 in `server.py`, 28 `scan_`, 17 `etf_`. ✅ (counts of decorators and registrations)
- 4 prompts and 3 resources from the scan engine. ✅ `scanline/tools.py:3026-3043`
- Mostly dict results through a `SignalResult` wrapper, with summaries. ✅ `schema.py`
- A tool list this large is a heavy fixed cost in the model's context (size not measured).

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests | About 200 test functions, **only for the scan engine** | ✅ `tests/` |
| CI | None seen (no `.github/`) | ❌ |
| Structure / logging / typing | One large `server.py` over many modules; `logging`; type hints | ✅ |
| Security | Default bind 127.0.0.1 with SSE; `allowed_hosts` hard-codes the author's own domain | ✅ `server.py` entry point |

## 9. Verdict
- **Strengths:** one-call multi-timeframe read; explains missing long MAs; market-hours-aware cache with request sharing;
  very broad coverage; backtest avoids same-bar entry.
- **Weaknesses:** multi-timeframe math is delegated to TradingView and limited to RSI/MACD; alignment verdict is wrong when
  timeframes are mixed; US-centred screening; 101 tools; install depends on an unavailable package.
- **Mistakes to avoid:** dropping neutral timeframes from a confluence score; reusing `1m` for both minute and month;
  describing a state as an event ("crossover"); hard-coded holiday lists with an end date.
- **Ideas worth reusing (ideas only):** `data_notes` explaining nulls; request coalescing; alignment summary with the
  per-timeframe values beside it.

## Math check (added 2026-12-06; `pandas-ta 0.4.71b0` with pandas 3.1.2 in its own venv)
Ran the same `pandas_ta` calls as `technicals.py:79-132` on SPY and RELIANCE.NS daily bars and compared with TA-Lib
(`_handson/pta_run.py`, `_handson/pta_compare.py`). The requirements do not pin versions, so other versions may differ.
- SMA, EMA, MACD, Stochastic and Williams %R match TA-Lib to 1e-12. ✅
- RSI and ADX are Wilder-smoothed but seeded from the first value: up to 23.8 points (RSI) and 38 (ADX) off in early rows,
  converging to below 1e-5 within 250 bars; 13 and 14 premature values. ATR the same, small. ✅
- Bollinger bands use sample standard deviation: bands wider by up to 1.4 (SPY) and 4.5 (RELIANCE.NS) than TA-Lib's. ✅
- ❗ **MACD signal and histogram are swapped.** `pandas_ta` returns macd, histogram, signal, but the code reads column 1 as
  the signal and column 2 as the histogram (`technicals.py:88-100`). For SPY it would report signal 1.12 and histogram -10.22
  where the true values are -10.22 and 1.12. The "MACD above signal" text then compares MACD with the histogram. The backtester reads the same columns the same way
  (`backtest.py:186-188`), so a backtest condition on `macd_signal` uses the histogram. ✅
- ❗ In this version `adx` returns four columns (ADX, ADXR, DMP, DMN), so the code's `plus_di` is ADXR and `minus_di` is +DI. ✅
- ❗ `pandas_ta.cci` returned about -2,690 where the textbook value is 1.05 (SPY, latest). This looks like a library bug in
  this beta, so `cci_20` is unreliable. ✅

## Matrix row
```json
{"repo": "mphinance/momentum-mcp", "license": "Apache-2.0", "lang": "Python", "mcp_sdk": "fastmcp>=3.0", "transports": "sse, http, streamable-http, stdio", "install": "requirements.txt (needs a package PyPI returned 404 for)",
 "providers": "yfinance, TradingView, TickerTrace, TraderDaddy, SEC EDGAR", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "unknown",
 "etf_support": "yes", "index_support": "unknown",
 "intervals": "yfinance 1m..1mo; TradingView 1h/4h/1d/1w/1M read", "weekly_monthly": "yes", "mtf_one_call": "yes", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "yes",
 "indicators_count": 10, "indicator_engine": "pandas_ta; TradingView precomputed fields", "provider_indicators": "yes", "params_configurable": "no", "enough_history_long_ma": "yes",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "yes", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "no", "adx": "yes", "stochastic": "yes", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "yes", "divergence": "no", "volume_profile": "no", "relative_strength": "yes", "signal_scoring": "yes", "screener": "yes", "backtesting": "yes", "alerts": "no", "chart_images": "yes",
 "etf_holdings": "readme", "etf_expense_aum": "readme", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 101, "output_style": "dicts with summaries", "structured_output": "unknown", "resources": "yes", "prompts": "yes", "est_response_tokens": "not measured",
 "tests": "yes", "indicator_value_tests": "no", "ci": "no", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "yes"}
```
