# Accuracy test vs TA-Lib 0.8.4 (run 2026-12-05)

Data: `_handson/data/SPY_daily.csv` (501 bars) and `RELIANCE.NS_daily.csv` (495 bars), 2024-12-02..2026-12-01, unadjusted OHLC.
Scripts: `_handson/accuracy.py` (full output `_handson/accuracy.csv`), `_handson/warmup.py`.
Method: "executed" = the repo's own function, extracted with `ast` and run on these bars (no repo module imported);
"replicated" = formula copied from the cited inline code. This tests the math only, not each server's data fetch or history window.
Run in one reference venv (pandas 3.1.2, numpy 2.5.5), not each repo's pinned versions.

Worst of the two symbols. "latest" = difference on the last bar after ~500 bars of history (best case).
SMA50/SMA200/BB mid matched exactly everywhere they were computed.

| Repo | EMA20 max (all / latest) | RSI14 max (all / last 250 / latest) | MACD max (all / latest) | ATR14 max (all / latest) | Bollinger bands (latest) |
|---|---|---|---|---|---|
| maverick-mcp | ~0 / ~0 | 23.8 / 1e-6 / ~0 | 2.9 / ~0 | 0.90 / ~0 | 1.48 |
| TradeMCP | ~0 / ~0 | ~0 / ~0 / ~0 | 2.9 / ~0 | 0.90 / ~0 | ~0 |
| tradingmcp (backtest engine only) | ~0 / ~0 | ~0 / ~0 / ~0 | 2.9 / ~0 | ~0 / ~0 | ~0 |
| mcp-trading-research | ~0 / ~0 | ~0 / ~0 / ~0 | not offered | 0.90 / ~0 | not offered |
| mcp-talib (hand-written SMA/EMA/RSI; rest is TA-Lib) | ~0 / ~0 | ~0 / ~0 / ~0 | TA-Lib | TA-Lib | TA-Lib |
| financekit-mcp (`ta` 0.11.0, replicated) | 11 / ~0 | 4.35 / 6e-7 / ~0 | 5.8 / ~0 | 0.90 / ~0 | ~0 |
| stock-screener xang1234 | not tested | 4.35 / 6e-7 / ~0 | not tested | 0.90 / ~0 | not tested |
| india-market-mcp (icharshal) | 11 / ~0 | 30 / 25.9 / 3.45 | 5.8 / ~0 | not offered | 1.48 |
| indian-market-mcp (afthabvp, replicated) | n/a (no EMA20) | 30 / 25.9 / 3.45 | 9.9 / ~0 | not tested | 1.48 |
| borsa-mcp (yfinance path, replicated) | n/a | 30 / 25.9 / 3.45 | 5.8 / ~0 | not tested | 1.48 |
| alphasift | not offered | 30 / 25.9 / 3.45 | status label only | not offered (ATR% 20) | not offered |

## Explanations
- RSI 25.9 points apart (last 250 bars): icharshal, afthabvp, borsa, alphasift average gains/losses with a simple rolling mean
  (Cutler's RSI), not Wilder smoothing. Not a warm-up effect; it never converges.
- maverick RSI: `ewm(alpha=1/14, adjust=False)` with no SMA seed and no `min_periods`: converges (1e-6 after 250 bars) but is
  off by up to 23.8 points in the first rows and emits 13 values where TA-Lib emits none. Short histories are unsafe.
  financekit (`ta`) and xang1234 are also first-value seeded (max 4.35, converges).
- Bollinger: pandas `.std()` is sample stdev (ddof=1); TA-Lib uses population stdev (ddof=0). Bands are wider by sqrt(20/19)
  on the half-width, up to 4.5 price units. maverick documents this as matching pandas-ta. A convention difference; say which you use.
- ATR early rows (0.90): seeded including the first bar's High-Low; TA-Lib skips bar 0. Converges.
  `ta` also emits zeros (not NaN) during warm-up (14 premature values).
- MACD early rows: TA-Lib seeds the fast EMA so that it starts with the slow EMA; others seed EMA12 at bar 12. Converges. Convention, not a bug.
- First-value EMA seeding (icharshal, `ta`): up to 11 price units early, converges.

## Too little history (TA-Lib on a truncated window vs all bars; max error of the latest value over 100 end dates)
| Bars fetched | EMA20 SPY / REL | EMA50 SPY / REL | EMA200 SPY / REL | RSI14 SPY / REL |
|---|---|---|---|---|
| 30 | 1.99 / 8.54 | cannot compute | cannot compute | 8.60 / 5.83 |
| 60 | 0.10 / 0.35 | 4.25 / 12.40 | cannot compute | 0.97 / 1.04 |
| 125 | 0.00 / 0.00 | 0.69 / 0.63 | cannot compute | 0.01 / 0.01 |
| 250 | 0.00 / 0.00 | 0.00 / 0.01 | 4.39 / 27.65 | 0.00 / 0.00 |

Rule of thumb from this: fetch at least ~4-5x the period for EMAs (EMA200 needs ~800-1000 bars), ~125+ bars for RSI/ATR(14).

## Related finding seen while reading code
- borsa-mcp `providers/borsapy_provider.py:606` fetches 6 months of data, then computes SMA200 only if `len(close) >= 200` (line 620), so on this path (BIST tickers, `borsa_client.py:516`) SMA200 is always null. The US path is a different function (`providers/yfinance_provider.py:631`).

## Added 2026-12-06 (`_handson/accuracy_extra.py`)
mcp_massive (local SMA/EMA, extracted via ast): SMA50 and SMA200 match. EMA20 is seeded with the first value and has no
warm-up blanking: max difference SPY 1.84, RELIANCE.NS 11 early; about 1e-9 over the last 250 bars; 19 premature values.

TradingViewMCPServer (Spoofkapoof), run the way its tools call it: latest value from the newest 100 bars, newest first,
over the last 100 end dates (so not the same method as the table above). Max difference SPY / RELIANCE.NS:
SMA50 and Bollinger upper about 5e-6 (rounding); EMA20 0.731 / 1.63; RSI14 20.6 / 23.9 (median 4.39 / 4.42);
ATR14 3.09 / 4.47; MACD line 0.04 / 0.08; MACD signal 2.34 / 11.2. SMA200 was never returned.

## Not accuracy-tested
investor-agent and stock-nse-india (TypeScript; Node.js not installed here); momentum-mcp (`pandas_ta` not installed here); provider-computed indicators (tradingmcp's analysis
tools, TradingView-based servers, Alpha Vantage, Twelve Data, chartink): cannot be run on fixed input.

## TradeMCP Supertrend (checked with `_handson/supertrend_check.py`, function extracted via ast)
supertrend(10, 3) vs TA-Lib SUPERTREND(10, 3.0): SPY 259 of 491 rows differ by more than 0.01 (max 90.1, latest 55.75);
RELIANCE.NS 267 of 485 rows (max 224.08, latest 114.89). Cause: in an uptrend it flips down when close <= the upper band
(`src/trademcp/analytics/indicators.py:600`), which is almost always true; the standard rule tests the lower band
(mirrored at line 602). Measured (`_handson/flip_count.py`): direction flips on 474 of 490 SPY bars (TA-Lib: 17) and 472 of 484 RELIANCE.NS bars
(TA-Lib: 14). Separately, the live AAPL output's note said "Supertrend is above price" with the line (333.07) below price (345.87).

## Added 2026-12-06 (TypeScript servers and pandas_ta; scripts in `_handson/`)
- investor-agent (live tool output vs TA-Lib on the same served bars; `ts_compare.py`): unadjusted close. SMA50, RSI14 (Wilder)
  and Bollinger match to 1e-12. EMA20 early rows differ (SPY 1.84, RELIANCE.NS 11, then below 1e-6 over the last 250 bars);
  MACD early rows differ (1.1 / 5.8) and start 8 bars earlier than TA-Lib's.
- stock-nse-india (RELIANCE, `period` 365, vs TA-Lib on the NSE closes it serves; `ts_compare_nse.py`): SMA 5-200, EMA 5-50,
  RSI, MACD, Bollinger, Williams %R and ROC match within 0.01; EMA100/200 differ by 0.63 / 6.6 (248-bar window). ADX returns 0
  (TA-Lib 31.8). Stochastic %D 23.79 vs 38.68, ATR 29.04 vs 28.47 (conventions unknown). `period` is in calendar days:
  `period: 200` gives an SMA200 over about 139 bars (1288.61).
- momentum-mcp (`pandas-ta 0.4.71b0`, pandas 3.1.2; `pta_run.py`, `pta_compare.py`): SMA, EMA, MACD, Stochastic, Williams %R
  exact. RSI, ADX, ATR first-value seeded (RSI up to 23.8 early, ADX 38, converging below 1e-5 within 250 bars). Bollinger uses
  sample std (wider by up to 1.4 / 4.5). CCI is wrong in this version (-2,691 vs 1.05). Column order: MACD is (macd, hist,
  signal) but momentum-mcp reads column 1 as signal and 2 as histogram; `adx` has an extra ADXR column at position 1.
