"""Write the golden values the indicator tests compare against.

Usage: python -I scripts/gen_golden.py   (needs numpy and TA-Lib 0.8.4)

The bars are synthetic, from a fixed seed: no market data is stored in the repository.
"""
import json
import pathlib

import numpy as np
import talib

rng = np.random.default_rng(20261212)
n = 500
close = 100 * np.exp(np.cumsum(rng.normal(0.0004, 0.015, n)))
open_ = np.r_[close[0], close[:-1]] * (1 + rng.normal(0, 0.004, n))
high = np.maximum(open_, close) * (1 + np.abs(rng.normal(0, 0.006, n)))
low = np.minimum(open_, close) * (1 - np.abs(rng.normal(0, 0.006, n)))
volume = rng.integers(1000, 5_000_000, n).astype(float)
for series in (open_, high, low, close):
    series[150:180] = close[149]  # a flat run
    series[350:] /= 10  # a split-like drop
volume[150:180] = 0

h, l, c, v = high, low, close, volume
out = {
    "sma_20": [talib.SMA(c, 20)],
    "ema_20": [talib.EMA(c, 20)],
    "wma_20": [talib.WMA(c, 20)],
    "hma_20": [talib.HMA(c, 20)],
    "vwma_20": [talib.VWMA(c, v, 20)],
    "dema_20": [talib.DEMA(c, 20)],
    "tema_20": [talib.TEMA(c, 20)],
    "rsi_14": [talib.RSI(c, 14)],
    "atr_14": [talib.ATR(h, l, c, 14)],
    "adx_14": [talib.ADX(h, l, c, 14), talib.PLUS_DI(h, l, c, 14), talib.MINUS_DI(h, l, c, 14)],
    "macd_12_26_9": list(talib.MACD(c, 12, 26, 9)),
    "bbands_20_2": list(talib.BBANDS(c, 20, 2, 2, 0)),
    "stoch_14_3_3": list(talib.STOCH(h, l, c, 14, 3, 0, 3, 0)),
    "obv": [talib.OBV(c, v)],
}
supertrend, direction = talib.SUPERTREND(h, l, c, 10, 3.0)
out["supertrend_10_3"] = [supertrend, np.where(np.isnan(supertrend), np.nan, direction.astype(float))]
# +DI and -DI are reported from ADX's first bar.
adx_from = int(np.argmax(np.isfinite(out["adx_14"][0])))
for series in out["adx_14"][1:]:
    series[:adx_from] = np.nan


def clean(a):
    return [float(x) if np.isfinite(x) else None for x in a]


path = pathlib.Path(__file__).resolve().parent.parent / "internal" / "indicators" / "testdata" / "golden.json"
data = {
    "talib": talib.__version__,
    "open": clean(open_), "high": clean(high), "low": clean(low), "close": clean(close), "volume": clean(volume),
    "out": {k: [clean(a) for a in arrays] for k, arrays in out.items()},
}
path.write_text(json.dumps(data, separators=(",", ":")) + "\n", encoding="utf-8", newline="\n")
print(path.name, path.stat().st_size, "bytes,", len(out), "indicators,", n, "bars")
