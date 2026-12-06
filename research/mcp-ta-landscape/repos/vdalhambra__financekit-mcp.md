# vdalhambra/financekit-mcp

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `08da618 2026-04-17` (shallow clone in `_repos/vdalhambra__financekit-mcp`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

Scope: all of `src/financekit/` read (≈1.6k lines). Indicator math lives in the external `ta` library (not vendored); its behaviour was checked against upstream `bukosabino/ta` source (`ta/volatility.py`, `ta/momentum.py`, `ta/utils.py`, master branch) and is marked "upstream" below.

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/vdalhambra/financekit-mcp | |
| License | MIT | ✅ `LICENSE`, `pyproject.toml:7` |
| Language | Python ≥3.11 | ✅ `pyproject.toml:5` |
| Stars / forks | 10 / 1 | (GitHub API, 2026-12-05) |
| Last commit | 2026-04-17 `08da618` | tier_a_meta.json |
| Open issues / open PRs | 0 / 0 | tier_a_meta.json |
| Contributors | 1 | tier_a_meta.json |
| MCP SDK + version | standalone `fastmcp>=3.2.0` | ✅ `pyproject.toml:21`, `src/financekit/server.py:12` |
| Transports | stdio by default; streamable HTTP when `PORT` env is set; optional x402 SSE server | ✅ `server.py:44-53`, `src/financekit/server_x402.py:206-210` |
| Install method | PyPI `financekit-mcp` / `uvx --from financekit-mcp financekit`, source `uv sync`, Smithery | ✅ `pyproject.toml:29`, `smithery.yaml`; 📄 README "Installation" |
| Remote hosting support | Yes: HTTP mode for MCPize/Cloud Run, `fastmcp.json` deployment, paid hosted tier | ✅ `server.py:47-50`, `fastmcp.json`; 📄 README "Pricing" |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | yfinance (stocks/ETFs/indices), CoinGecko public API (crypto) | ✅ `src/financekit/providers/yahoo.py:3`, `providers/coingecko.py:8` |
| Free or paid; free-tier limits | Free, no keys | ✅ (no key handling in providers) |
| Official API or unofficial scraping (ToS risk) | Yahoo via unofficial yfinance (ToS risk); CoinGecko official public API | ✅ `yahoo.py:3`, `coingecko.py:8` |
| US daily / intraday | Daily ✅ (`technical_analysis` hard-codes `1d`, `tools/technical.py:44`); intraday ❌ (`price_history` passes any interval to yfinance but formats only `date.date()`, so intraday rows lose their time, `technical.py:259`) | ✅ |
| India (NSE/BSE) daily / intraday | Daily via Yahoo suffix (`RELIANCE.NS`): symbol is only `upper().strip()`ed and passed through | ✅ `yahoo.py:62`; ❌ intraday |
| Other top-10 markets | Same passthrough (`7203.T`, `0700.HK` …) | ✅ `yahoo.py:62` |
| Provider returns indicators natively? | ❌ computed locally with `ta` | ✅ `technical.py:7,55-107` |
| Fallback between providers | ❌ | — |
| Symbol handling | Upper-case + strip only; no suffix mapping, no validation | ✅ `yahoo.py:12,62` |
| Adjusted vs unadjusted prices; corporate actions | `Ticker.history()` called without `auto_adjust`, so it relies on the yfinance default ❓ | ✅ `yahoo.py:70` |
| Timezones; sessions; holiday calendars | ❌ none | — |
| Currency handling | Quote carries Yahoo `currency` (`yahoo.py:34`), but `portfolio_analysis` sums all positions as "USD" (`tools/compare.py:124-125,173`): wrong for `.NS`/`.T` holdings | ✅ |
| Caching | In-memory TTL: quotes 60 s, history 1 h, crypto 2 min, info 24 h; key = symbol+period+interval | ✅ `utils/cache.py:38-41`, `yahoo.py:63` |
| Rate-limit handling / retries | CoinGecko 429 → readable ToolError, no retry; Yahoo none | ✅ `coingecko.py:17-18` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | `technical_analysis`: daily only. `price_history`: `1d/1wk/1mo` documented (string, unvalidated) | ✅ `technical.py:44,248` |
| Intraday history depth | ❌ | — |
| Multi-timeframe in one call? | ❌ | — |
| Higher TFs fetched natively or resampled? | Native yfinance intervals in `price_history` only; no TA on weekly/monthly | ✅ `technical.py:255` |
| Timeframe alignment method | ❌ | — |
| Current unfinished candle treatment | ❌ no handling; whatever bar yfinance returns last is treated as complete (golden-cross "today" can flip intraday) | ✅ (absence) `technical.py:44-56` |
| Lookahead-bias risk | None beyond partial last bar (single timeframe, last values only) | — |
| MTF summary / confluence output | ❌ | — |

## 4. Indicators
- Full list (all in `technical_analysis`, **no params exposed**, engine = `ta` library):
  - RSI(14) ✅ `technical.py:55`; MACD(12,26,9) line/signal/hist ✅ `:59-62`; Bollinger(20,2) upper/mid/lower/width ✅ `:65-69`; SMA 20/50 ✅ `:72-73`, SMA200 if ≥200 bars ✅ `:80-82`; EMA 12/26 ✅ `:74-75`; ATR(14) ✅ `:94`; Stochastic(14,3) ✅ `:97-99`; ADX(14) ✅ `:102`; OBV ✅ `:105-107`. 9 indicator families; only the **last value** of each is returned.
- Moving averages: SMA, EMA only; golden/death cross ✅ (`:83-91`) but only if the cross happened **on the last bar** ("just crossed"), so a cross 2 days ago reports `false`. Price vs SMA50/200 as text only (`:165-173`), no numeric distance; ❌ WMA/HMA/VWMA/DEMA/TEMA, ❌ slope.
- Correctness:
  - EMA seeding (upstream `ta/utils.py::_ema`): `ewm(span=n, adjust=False)`, seeded with the first close, not an SMA. Converged after 1y of data.
  - RSI smoothing (upstream `ta/momentum.py`): Wilder alpha `1/n`, `ewm(adjust=False)`, seeded at bar 0 (not SMA seed); RSI=100 when avg loss is 0. Negligible difference after ~250 bars.
  - ATR smoothing (upstream `ta/volatility.py`): SMA seed then Wilder; zeros (not NaN) before warm-up, harmless here because only the last value is read.
  - Bollinger: population std (`ddof=0`, upstream). **Bug:** upstream `bollinger_wband()` returns width × **100** (percent), but the squeeze test is `bb_width < 0.05` (`technical.py:155-156`), so "SQUEEZING… Breakout imminent" fires only below 0.05 % width: effectively never.
  - Warm-up / history: fetches at least `1y` for any shorter `period` (`technical.py:43`) — ≈250 daily bars, enough for SMA200 (≥200 check at `:80`). The `period` argument is therefore silently ignored for 1mo/3mo/6mo. Rejects <30 bars (`:45-46`).
  - NaN handling: `_fmt` turns NaN into `null` and rounds to 4 dp (`technical.py:12-21`). Edge: `"overbought_rsi": rsi > 70 if rsi else None` returns `None` when RSI is exactly 0 (`:235`).

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | ❌ | — |
| Candlestick patterns | ❌ | — |
| Chart patterns | ❌ | — |
| Divergences | ❌ (OBV "diverging" text is just OBV lower than 4 bars ago, `technical.py:189-195`) | ✅ |
| Volume analysis (VWAP, OBV, volume profile) | OBV last value + 4-bar direction | ✅ `technical.py:105-107` |
| Relative strength vs index/sector | Beta vs benchmark (`risk_metrics`), sector ETF ranking (`sector_rotation`) — not RS lines | ✅ `tools/premium.py:65-75,324-384` |
| Signal scoring / composite rating | Bullish/bearish point tally → "STRONGLY BULLISH … NEUTRAL" | ✅ `technical.py:114-207` |
| Screener | ❌ (fixed 15-stock watchlist movers only) | ✅ `tools/market.py:24-28` |
| Backtesting | ❌ | — |
| Alerts | ❌ (README pricing mentions alerts for a paid tier) | 📄 README "Pricing" |
| Chart images | ❌ | — |

## 6. ETF-specific
ETFs work only as plain Yahoo tickers (e.g. SPDR sector ETFs in `sector_rotation`, `premium.py:333-345`). No ETF data.

| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ | — |
| Expense ratio | ❌ | — |
| AUM | ❌ | — |
| NAV vs price (premium/discount) | ❌ | — |
| Tracking error | ❌ | — |
| Sector/country exposure | ❌ (portfolio sector uses company `sector` only) | ✅ `compare.py:128-143` |
| ETF overlap | ❌ | — |

## 7. LLM / MCP tool design
- Tool count: **17** registered in the main server (README still says 12; CI only asserts ≥12, `.github/workflows/ci.yml`).

| Tool | Purpose | Inputs |
|---|---|---|
| `stock_quote` | quote + key metrics | `symbol` — `tools/stocks.py:17-25` |
| `company_info` | fundamentals | `symbol` — `stocks.py:31-39` |
| `multi_quote` | ≤10 quotes | `symbols` (comma string) — `stocks.py:45-58` |
| `crypto_price` | CoinGecko coin data | `coin`, `currency="usd"` — `tools/crypto.py:22-32` |
| `crypto_trending` | trending coins | — `crypto.py:38-43` |
| `crypto_search` | find CoinGecko IDs | `query` — `crypto.py:49-53` |
| `crypto_top_coins` | top by mcap | `currency`, `limit` 1–50 — `crypto.py:59-64` |
| `technical_analysis` | 9 indicators + signals + bias | `symbol`, `period="6mo"` — `tools/technical.py:31-239` |
| `price_history` | last 60 OHLCV rows + summary | `symbol`, `period="1mo"`, `interval="1d"` — `technical.py:245-283` |
| `compare_assets` | ≤8 tickers: return/vol/DD/Sharpe | `symbols`, `period="3mo"` — `tools/compare.py:28-83` |
| `portfolio_analysis` | value/weights/sectors | `holdings` "SYM:QTY,…" — `compare.py:89-178` |
| `market_overview` | 4 US indices, VIX, movers, sentiment | — `tools/market.py:143-222` |
| `risk_metrics` | VaR, Sharpe, Sortino, beta, DD | `symbol`, `period="1y"`, `benchmark="SPY"` — `tools/premium.py:33-126` |
| `correlation_matrix` | pairwise return correlation | `symbols`, `period="6mo"` — `premium.py:132-200` |
| `earnings_calendar` | next/past earnings | `symbol` — `premium.py:206-257` |
| `options_chain` | ≤30 calls/puts | `symbol`, `expiration` — `premium.py:263-318` |
| `sector_rotation` | 11 SPDR ETFs ranked | `period="3mo"` — `premium.py:324-384` |

- Schema quality: every param uses `Annotated[..., Field(description=...)]` with examples; `readOnlyHint` annotations and tags on every tool (good). No enums for `period`/`interval` (plain strings), lists passed as comma-separated strings. One description points to a non-existent tool name `search_crypto` (`crypto.py:23`; tool is `crypto_search`).
- Output format: compact summary dicts, latest values only, plus a `signals_summary` of English sentences and an `overall_bias` label. Several sentences are advice-like and over-confident ("Consider taking profits", "Smart money is accumulating", "Breakout imminent", `technical.py:116,190,156`).
- Typical response size (fields × ~4 tokens + sentences × ~30 tokens): `technical_analysis` ≈ 30 numbers (~150) + 8–10 sentences (~300) + keys ≈ 600–900 tokens. `price_history` ≈ 60 rows × ~30 tokens ≈ 2k tokens. Very LLM-friendly.
- MCP resources / prompts / outputSchema: ❌ resources, ❌ prompts; tools return `dict`; outputSchema is whatever FastMCP derives from `dict` ❓.
- Error messages: `ToolError` with clear text ("Not enough data for 'X' — need at least 30 days, got N", `technical.py:46`); `mask_error_details=True` hides unexpected exceptions (`server.py:32`); premium tools return `{"error": ...}` dicts instead of `isError` (`premium.py:125-126`).

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | ❌ no `tests/` directory | ✅ repo listing |
| CI | Smoke only: install, import server, assert ≥12 tools (Py 3.11/3.12); CodeQL | ✅ `.github/workflows/ci.yml`, `.github/workflows/codeql.yml` |
| Typing | Partial hints, no type checker | ✅ `pyproject.toml` (no mypy) |
| Structure | `providers/` (data) · `tools/` (MCP) · `utils/cache.py`; clear | ✅ `src/financekit/` |
| Docs | Marketing-heavy README (pricing tiers, MCPize); tool list outdated (12 vs 17) | 📄 README:39,165-172 |
| Logging | ❌ none | searched `logging` in `src/`: no hits in main server |
| Error handling | ToolError wrapping in providers; per-ticker errors kept in batch tools | ✅ `yahoo.py:50-53,75-78`, `stocks.py:54-57` |
| Security | No secrets; `server_x402.py` (optional paid SSE server, binds 0.0.0.0) imports non-existent functions `get_crypto_trending`/`get_crypto_top_coins` and would fail at import | ✅ `server_x402.py:71`, `providers/coingecko.py:75,120` |

## 9. Verdict
- Strengths: (1) one-call, compact `technical_analysis` that auto-fetches ≥1y so SMA200/golden-cross are computable; (2) good per-parameter descriptions, `readOnlyHint`, tags; NaN→null and 4-dp rounding; (3) simple TTL cache keyed by symbol/period/interval.
- Weaknesses: (1) fixed parameters, daily only, no MTF, no history of values (last value only); (2) correctness slips (BB squeeze ×100 bug, "just crossed" cross only on last bar, partial bar not handled, mixed-currency portfolio summed as USD); (3) no tests at all; advice-like wording.
- Gaps: WMA/HMA/VWMA/DEMA/TEMA, VWAP, Supertrend, Ichimoku, pivots, S/R, candlesticks; India/other markets only by accident of Yahoo suffixes.
- Design ideas worth reusing (ideas only, not code):
  - Fetch-window floor per tool ("always ≥1y daily when SMA200 is requested") instead of trusting the caller's `period`; report `data_points` so the LLM sees how much history was used.
  - Return a compact "latest snapshot" object (grouped `indicators`, `patterns`, `signals_summary`, `overall_bias` with bullish/bearish counts) — small and easy for an LLM to cite.
  - `Annotated[..., Field(description=...)]` on every parameter + `readOnlyHint` annotations.
  - Cache TTL per data type (quote vs history vs reference info).
- Mistakes to avoid: comparing a library value without checking its units (BB width is %); detecting crosses only on the last bar (report "bars since last cross" instead); prescriptive trading language; summing values across currencies; silently overriding a user `period` without saying so; READMEs that drift from the registered tool list.

## Matrix row
```json
{"repo": "vdalhambra/financekit-mcp", "license": "MIT", "lang": "Python", "mcp_sdk": "fastmcp>=3.2.0", "transports": "stdio, streamable HTTP (PORT env); optional x402 SSE", "install": "pip/uvx (PyPI financekit-mcp), source, Smithery",
 "providers": "yfinance, CoinGecko", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "yes", "india_daily": "yes", "india_intraday": "yes", "other_top10": "yes",
 "etf_support": "yes", "index_support": "yes",
 "intervals": "TA: 1d only; price_history: 1d/1wk/1mo", "weekly_monthly": "yes", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "no", "mtf_confluence": "no",
 "indicators_count": 9, "indicator_engine": "ta (bukosabino)", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "yes",
 "sma": "yes", "ema": "yes", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "yes", "ma_slope": "no", "price_ma_distance": "no",
 "rsi": "yes", "rsi_wilder": "yes", "macd": "yes", "bollinger": "yes", "atr": "yes", "vwap": "no", "adx": "yes", "stochastic": "yes", "supertrend": "no", "ichimoku": "no", "obv": "yes", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "no", "chart_patterns": "no", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "no", "backtesting": "no", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 17, "output_style": "latest-value snapshot + English signals + bias label", "structured_output": "yes", "resources": "no", "prompts": "no", "est_response_tokens": "~600-900 (technical_analysis); ~2k (price_history 60 rows)",
 "tests": "no", "indicator_value_tests": "no", "ci": "yes", "typing": "no", "caching": "yes", "rate_limit_handling": "no", "fallback_providers": "no", "symbol_normalization": "no", "adjusted_prices": "unknown"}
```

Matrix correction (hands-on, 2026-12-05): `structured_output` set to yes; `tools/list` showed an outputSchema on every tool.

Matrix correction (hands-on, 2026-12-05): intraday set to yes: `price_history` returned 1h bars (with dates only, no times; indicators remain daily).
