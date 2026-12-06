# muxima127-arch/mcp-trading-research

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `38e8768 2026-11-30` (shallow clone in `_repos/muxima127-arch__mcp-trading-research`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope: everything read (≈900 lines of source + all tests). Small, pure-compute server: **no data provider at all**. The caller passes OHLCV inline or as a sandboxed CSV path.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/muxima127-arch/mcp-trading-research | |
| License | MIT | ✅ `LICENSE`, `pyproject.toml:9` |
| Language | Python ≥3.11 (CI on 3.14) | ✅ `pyproject.toml:13`, `.github/workflows/ci.yml` |
| Stars / forks | 1 / 0 | (GitHub API, 2026-12-05) |
| Last commit | 2026-11-30 `38e8768` | tier_a_meta.json |
| Open issues / open PRs | 0 / 0 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | official `mcp>=2.3,<3` (SDK v2, `mcp.server.mcpserver.MCPServer`) | ✅ `pyproject.toml:14`, `src/mcp_trading_research/server.py:9,25` |
| Transports | stdio only | ✅ `server.py:201` |
| Install method | source (`pip install .`), console script `mcp-trading-research`; pinned `requirements.lock` | ✅ `pyproject.toml:19-20`; 📄 README "Install" |
| Remote hosting support | ❌ none (stdio only) | ✅ `server.py:201` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | None. Input = inline `candles` list or `csv_path` inside a configured data dir | ✅ `server.py:39-47` |
| Free or paid; free-tier limits | n/a (no network). Limits: 50,000 inline candles, CSV ≤10 MB and ≤200,000 rows | ✅ `server.py:23,45`, `data.py:17-18,53,66-67` |
| Official API or unofficial scraping (ToS risk) | n/a | ❌ |
| US daily / intraday | ❌ no fetching (works on any user-supplied series) | ✅ `server.py:39-47` |
| India (NSE/BSE) daily / intraday | ❌ | — |
| Other top-10 markets | ❌ | — |
| Provider returns indicators natively? | ❌ | — |
| Fallback between providers | ❌ | — |
| Symbol handling | ❌ no symbol concept at all | — |
| Adjusted vs unadjusted prices; corporate actions | ❌ "prices are used as supplied" | 📄 README "Limitations" |
| Timezones; sessions; holiday calendars | Naive ISO timestamps treated as UTC; no session/calendar logic | ✅ `validation.py:87-88` |
| Currency handling | ❌ | — |
| Caching | ❌ | — |
| Rate-limit handling / retries | n/a | — |

**CSV sandbox (well done):** CSV loading is off unless `--data-dir`/`MCP_TRADING_DATA_DIR` is set (`data.py:39-43`); path is `resolve()`d (symlinks followed) and must stay inside the root (`data.py:46-48`), `.csv` only (`data.py:49`), size cap (`data.py:53`), header lower-cased (`data.py:64`). README admits a check-then-open race.

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | Interval-agnostic: whatever the caller supplies | ✅ `validation.py:93-233` (no interval field) |
| Intraday history depth | n/a | — |
| Multi-timeframe in one call? | ❌ | — |
| Higher TFs fetched natively or resampled? | ❌ no resampling | — |
| Timeframe alignment method | ❌ | — |
| Current unfinished candle treatment | ❌ not detected; caller's responsibility | — |
| Lookahead-bias risk | Low inside the engine: indicators are causal (`out[t]` uses bars `0..t`), backtest fills at next bar's open | ✅ `indicators.py:3-6`, `backtest.py:205-226` |
| MTF summary / confluence output | ❌ | — |

## 4. Indicators
- Full list (all hand-written, pure Python, close-based unless noted; `period` configurable, default 14):
  - SMA → `mean(close[t-n+1..t])`, first value at `n-1` ✅ `indicators.py:34-39`
  - EMA → α=2/(n+1), **SMA seed** at index `n-1`, then recursive ✅ `indicators.py:42-53`
  - RSI → **Wilder**: seed = mean of first n gains/losses (changes 1..n), then `(prev*(n-1)+x)/n`; first value at index `n`; if avgLoss=0 → 100, or 50 when avgGain is also 0 ✅ `indicators.py:56-80`
  - ATR → TR[0]=H−L, TR[t]=max(H−L,|H−Cprev|,|L−Cprev|); seed = mean(TR[0..n-1]) at index `n-1`, then Wilder ✅ `indicators.py:83-112`
- Moving averages: SMA, EMA only. ❌ WMA/HMA/VWMA/DEMA/TEMA, ❌ crossover detection output (an SMA fast/slow rule exists only inside the backtester, `backtest.py:67-84`), ❌ slope, ❌ price-vs-MA distance.
- Correctness:
  - EMA seeding: SMA seed (TA-Lib-style) ✅ `indicators.py:47-49`.
  - RSI smoothing: Wilder RMA with SMA seed ✅ `indicators.py:73-78`; hand-checked in tests (`tests/test_indicators.py:30-36`).
  - ATR smoothing: Wilder with SMA seed ✅ `indicators.py:108-111`. Convention note: includes TR of bar 0 (H−L) and emits at `n-1`; TA-Lib's ATR has no TR for bar 0 and first emits at index `n`, so early values differ from TA-Lib (converge later). Documented in README.
  - Warm-up: values before warm-up are `None`/JSON `null`, arrays keep full length (index-aligned) ✅ `indicators.py:36,44,64`, `server.py:58-59`. No warning when `period` exceeds row count; an all-null column is returned silently (`indicators.py:45-46`, `server.py:101-116`).
  - Enough history for long MAs: n/a (caller supplies data); no check.
  - NaN: NaN/inf/text/bool inputs are rejected by validation before any computation ✅ `validation.py:60-68,119-131`; outputs rounded to 8 dp ✅ `server.py:58-59`.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | ❌ | — |
| Candlestick patterns | ❌ | — |
| Chart patterns | ❌ | — |
| Divergences | ❌ | — |
| Volume analysis (VWAP, OBV, volume profile) | ❌ | — |
| Relative strength vs index/sector | ❌ | — |
| Signal scoring / composite rating | ❌ | — |
| Screener | ❌ | — |
| Backtesting | ✅ long-only SMA crossover, next-bar-open fills, fee+slippage, liquidation at end, max drawdown | ✅ `backtest.py:152-243`, `server.py:164-189` |
| Alerts | ❌ | — |
| Chart images | ❌ | — |

**The unique feature, verified exactly:**
1. **OHLCV validation** (`validation.py:93-233`) reports, per row, codes: `MISSING_FIELD`, `NOT_A_NUMBER` (NaN/inf/text/bool), `BAD_TIMESTAMP` (unparseable, or mixing numeric and ISO kinds), `DUPLICATE_TIMESTAMP` (any earlier row, via a set), `NON_MONOTONIC_TIMESTAMP` (vs previous row), `NON_POSITIVE_PRICE`, `NEGATIVE_VOLUME`, `HIGH_BELOW_BODY` (high < max(open,close)), `LOW_ABOVE_BODY`. Any issue → `valid:false` and `compute_indicators`/`run_backtest` refuse to compute (`server.py:96-97,182-183`). Output = counts per code + first `max_issues` issues (`validation.py:236-244`).
   - Not checked: gaps/missing bars, irregular spacing, interval consistency, seconds-vs-ms epoch, tz-aware vs naive mixing (both count as "datetime"), zero-volume or flat bars, price spikes/outliers, split discontinuities. Volume 0 is allowed (`tests/test_validation.py:45-47`).
   - Subtle: `prev_epoch` is updated even after a backward jump (`validation.py:185`), so in `[1,5,2,3,4]` only row 2 is flagged; rows 3–4 (still below 5) are not. Gating still works (data is invalid), but issue counts can understate.
2. **Look-ahead checks** are not a data scanner. They are:
   - a runtime guard: the strategy receives a `History` view of bars `0..t`; indexing `t+1` or later raises `LookAheadError` ✅ `backtest.py:36-55`. It is a guard, not a sandbox: `History._bars` holds the full list (`backtest.py:42`), and README says so.
   - an execution contract: decision on bar t's close, fill at bar t+1's open; a final-bar signal is dropped and reported ✅ `backtest.py:205-228`.
   - test-suite proofs: indicator prefix-invariance (`tests/test_indicators.py:68-80`), a peeking strategy is rejected (`tests/test_backtest.py:101-110`), perturbing all bars after k leaves signals/equity/fills ≤k unchanged (`tests/test_backtest.py:128-149`), changing only open[t+1] moves the fill but not the signal (`tests/test_backtest.py:152-162`).
   - Via MCP only the built-in SMA crossover can run (`server.py:164-189`), so the guard is never exercised by MCP callers; its value is as an engine invariant plus tests.

## 6. ETF-specific
❌ Not applicable: no instruments, no provider. All rows ❌.

| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | — |
| Expense ratio | ❌ | — |
| AUM | ❌ | — |
| NAV vs price (premium/discount) | ❌ | — |
| Tracking error | ❌ | — |
| Sector/country exposure | ❌ | — |
| ETF overlap | ❌ | — |

## 7. LLM / MCP tool design
- Tool count: **3** ✅ (`tests/test_server_stdio.py:38-42` asserts the list).

| Tool | Purpose | Inputs |
|---|---|---|
| `validate_ohlcv` | Structured issue list for OHLCV | `candles: list[dict]` \| `csv_path: str` (exactly one), `max_issues=100` — `server.py:62-79` |
| `compute_indicators` | SMA/EMA/RSI/ATR series | `indicators: list[{name, period}]`, `candles` \| `csv_path`, `last_n: int?` — `server.py:82-125` |
| `run_backtest` | SMA crossover backtest | `candles` \| `csv_path`, `fast_period=10`, `slow_period=30`, `fee_rate=0.001`, `slippage_rate=0.0005`, `initial_cash=10000`, `include_equity=True` — `server.py:164-189` |

- Schema quality: weak typing at the boundary. `candles` and `indicators` are `list[dict[str, Any]]` (no per-field schema, no enum for indicator name); all rules live in docstrings. Exactly-one-of `candles`/`csv_path` is enforced at runtime (`server.py:40-41`). Server `instructions` string explains input format (`server.py:17-21`).
- Output format: raw, index-aligned arrays with `null` warm-up plus `timestamps`; validation as code-tagged issues; backtest report with explicit rule text and a "not financial advice" notice (`server.py:132-155`).
- Typical response size (rows × fields × ~5 tokens/number): `compute_indicators` on 250 bars, 2 indicators, no `last_n` ≈ 250×3×5 ≈ 3.5–4k tokens; with `last_n=3` ≈ 100 tokens. `run_backtest` with default `include_equity=True` ≈ 250×~15 ≈ 3.5–4k tokens + ~100/trade. **Input side is the bigger cost**: an inline candle is ~35–40 tokens, so 250 daily bars ≈ 9–10k tokens the LLM must emit; `csv_path` avoids this.
- MCP resources / prompts / outputSchema: ❌ resources, ❌ prompts; returns `dict[str, Any]` (tests accept either `structured_content` or text JSON, `tests/test_server_stdio.py:28-31`), so whether an outputSchema is emitted depends on the SDK ❓.
- Error messages: good. Wrong usage raises `ValueError` with actionable text ("provide exactly one of 'candles' or 'csv_path'", "unknown indicator 'macd'; use sma, ema, rsi or atr", `server.py:41,116`), surfaced as `isError` (`tests/test_server_stdio.py:78-92`). Bad data returns structured issues instead of crashing.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | ✅ yes: hand-computed SMA/EMA/RSI/TR/ATR values, prefix test, validation codes, backtest fills/fees, stdio end-to-end | ✅ `tests/test_indicators.py:10-80`, `tests/test_validation.py`, `tests/test_backtest.py`, `tests/test_server_stdio.py` |
| CI | ✅ ruff lint + format check, mypy, pytest on Python 3.14 | ✅ `.github/workflows/ci.yml` |
| Typing | ✅ mypy `strict = true` | ✅ `pyproject.toml:36-38` |
| Structure | Clean 4 modules: `validation`, `indicators`, `backtest`, `data` (sandbox), thin `server` | ✅ `src/mcp_trading_research/` |
| Docs | Honest README: formulas, real outputs, explicit limitations, client configs flagged as untested | 📄 README |
| Logging | ❌ none | searched `logging` in `src/`: no hits |
| Error handling | Validation-first, issues not exceptions; param errors as `ValueError` | ✅ `validation.py:1-5`, `server.py:104-105` |
| Security | No network, no secrets; CSV sandbox off by default; traversal/symlink tests | ✅ `data.py:39-55`, `tests/test_data_sandbox.py` |

## 9. Verdict
- Strengths: (1) explicit, documented, tested indicator formulas (SMA-seeded EMA, Wilder RSI/ATR) with null warm-up and index alignment; (2) validation-before-compute gate with machine-readable issue codes; (3) causality enforced and *proven* by prefix and perturbation tests; strict typing + CI.
- Weaknesses: (1) no data layer, so not a usable TA server on its own; (2) inline OHLCV is token-expensive and schemas are untyped `dict`s; (3) only 4 indicators, no MTF, no resampling; validator misses gaps, interval consistency and timestamp units.
- Gaps: MAs beyond SMA/EMA, MACD/BB/etc., crossover/distance outputs, any symbol/market support.
- Design ideas worth reusing (ideas only, not code):
  - Run an OHLCV validation pass on every fetched series before computing, and return issue codes (duplicate/non-monotonic timestamps, OHLC body violations, NaN) to the LLM instead of silently computing.
  - Return index-aligned arrays with explicit `null` warm-up plus a `last_n` trim parameter.
  - Write a prefix-invariance test for every indicator (compute on prefix == slice of full run); add a perturbation test for any MTF/resampling code to prove no look-ahead.
  - Document each formula (seed, smoothing, first defined index) in the tool description.
  - "Exactly one of" input modes with a sandboxed file path as the token-cheap alternative.
- Mistakes to avoid: untyped `list[dict]` inputs with rules only in prose; silently returning all-null columns when history is too short (say so); comparing only to the previous row when checking monotonic order.

## Matrix row
```json
{"repo": "muxima127-arch/mcp-trading-research", "license": "MIT", "lang": "Python", "mcp_sdk": "mcp>=2.3,<3 (official SDK v2, MCPServer)", "transports": "stdio", "install": "source (pip install .)",
 "providers": "none (inline candles or sandboxed local CSV)", "free_data": "no", "official_api": "no",
 "us_daily": "no", "us_intraday": "no", "india_daily": "no", "india_intraday": "no", "other_top10": "no",
 "etf_support": "no", "index_support": "no",
 "intervals": "interval-agnostic (caller-supplied)", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 4, "indicator_engine": "hand-written pure Python", "provider_indicators": "no", "params_configurable": "yes", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "no", "bollinger": "no", "atr": "yes", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "no", "screener": "no", "backtesting": "yes", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 3, "output_style": "raw index-aligned arrays + coded validation issues", "structured_output": "unknown", "resources": "no", "prompts": "no", "est_response_tokens": "~100 (last_n=3) to ~4k (250 bars, 2 indicators); input ~40 tok/inline candle",
 "tests": "yes", "indicator_value_tests": "yes", "ci": "yes", "typing": "yes", "caching": "no", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "no"}
```
