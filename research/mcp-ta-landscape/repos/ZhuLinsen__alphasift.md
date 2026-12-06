# ZhuLinsen/alphasift

> Deep-dive notes. Analysis date: 2026-12-05. Commit reviewed: `a9c82b7 2026-12-05` (shallow clone in `_repos/ZhuLinsen__alphasift`).
> Marks: ✅ verified in code (cite `path/file.py:LINE`) · 📄 README/docs only · ❌ absent (searched, not found) · ❓ unknown / could not determine.
> Never guess. Citations are relative to the repo root. Short snippets only (≤3 lines) when needed to explain a finding.

**What it is:** a full-market *screener* (rules + optional LLM re-rank + T+N track record), not a TA server. The MCP layer
(`alphasift/mcp.py`) is a thin, hand-rolled JSON-RPC wrapper over the CLI pipeline. Technical analysis is a small set of
hard-coded daily features used as screening filters/factors. ~44k lines of Python in `alphasift/` (+31k lines tests).
**Read:** `mcp.py`, `pipeline.py`, `daily.py`, `pack_features.py`, `markets.py`, `snapshot.py` (partly), `snapshot_us.py`,
`snapshot_yahoo.py`, `filter.py`, `scorer.py` (factors), `diagnose.py`, `strategy.py` (validation), `patterns.py` (feature
context), `pack.py` (forward adjust / pull), `jsonutil.py`, two strategy YAMLs, one pattern YAML, CI + selected tests.
**Not read in depth:** `notify.py`, `evaluate.py` (only in-progress-bar logic), `workbench_ui.py`, `daily_report*.py`, `hotspot.py`,
`industry.py`, `ranker.py`/`llm_client.py` (LLM ranking), `pattern_replay.py` (only skimmed function list), `cli.py`, `server.py` (only bind logic).

## 1. Basics
| Item | Value | Mark / source |
|---|---|---|
| URL | https://github.com/ZhuLinsen/alphasift | |
| License | Apache-2.0 | ✅ `LICENSE`, `pyproject.toml` |
| Language | Python ≥3.10 (pandas, numpy, yfinance, akshare, efinance, baostock, tushare, requests) | ✅ `pyproject.toml` |
| Stars / forks | 674 / 311 | (GitHub API, 2026-12-05, `_raw/tier_a_meta.json`) |
| Last commit | 2026-12-05 `a9c82b7` | ✅ git log |
| Open issues / open PRs | 1 / 1 | meta json |
| Contributors | 8 | meta json |
| MCP SDK + version | **None** — zero-dependency hand-written JSON-RPC 2.0, protocol `2024-11-05` | ✅ `alphasift/mcp.py:2,36` |
| Transports | stdio only (accepts both newline-delimited JSON and `Content-Length` framing) | ✅ `alphasift/mcp.py:1260-1317` |
| Install method | `uvx alphasift mcp` / `pip install alphasift`; Docker image runs the HTTP UI server, not MCP | ✅ `server.json`, `alphasift/cli.py:309,853-856`, `Dockerfile` |
| Remote hosting support | ❌ for MCP (stdio only). Separate HTTP/JSON API + UI (`alphasift serve`), screen endpoint auto-disabled on non-loopback binds | ✅ `alphasift/server.py:784` |

## 2. Data layer
| Item | Finding | Mark / source |
|---|---|---|
| Providers used | **CN:** snapshot sina / efinance / akshare(EastMoney) / EastMoney datacenter / Tushare; daily bars Tencent / Sina / akshare / Baostock / Tushare. **US/HK/JP/KR/TW/IN:** Yahoo screener via `yfinance.screen` (snapshot) + `yf.download` (daily bars, only if daily enrichment runs). US fallback: per-ticker yfinance over S&P 500 scraped from Wikipedia. **KR:** Naver Finance for PE/PB. | ✅ `alphasift/snapshot.py:88-110,214-274`, `alphasift/daily.py:207-218`, `alphasift/snapshot_yahoo.py:72-192`, `alphasift/snapshot_us.py:24,72-77`, `alphasift/markets.py:1-12` |
| Free or paid; free-tier limits | All free; Tushare needs a token (optional). No documented quotas; Yahoo screener self-limited to 4000 rows, 250/page, 0.2 s pause, 90 s budget | ✅ `alphasift/snapshot_yahoo.py:65-68` |
| Official API or unofficial scraping (ToS risk) | Unofficial: Yahoo screener/quote endpoints, Tencent `web.ifzq.gtimg.cn`, Sina `quotes.sina.cn`, EastMoney, Wikipedia HTML scrape. High ToS/breakage risk (README itself says "single unofficial endpoint") | ✅ `alphasift/daily.py:623-628,676-681`; 📄 `README.en.md:280` |
| US daily / intraday | Daily only: snapshot quotes from Yahoo screener (live `regularMarketPrice`), daily OHLCV via `yf.download(auto_adjust=True)` with ~2× lookback calendar days (min 180). No intraday bars | ✅ `alphasift/snapshot_us.py:351-397`, `alphasift/pipeline.py:352-355` |
| India (NSE/BSE) daily / intraday | Daily only via Yahoo region `in`, suffixes `.NS`/`.BO`, cap floor ₹85B (~$1B); NSE/BSE duplicates collapsed by symbol head keeping higher 10-day traded value. Only **one** strategy (`global_value`) is runnable for `in` | ✅ `alphasift/markets.py:88-91`, `alphasift/snapshot_yahoo.py:303-330`, `alphasift/strategies/global_value.yaml:28` |
| Other top-10 markets | China (deep, own source chain + offline "DailyPack"), HK, Japan, Korea, Taiwan via Yahoo. **No Euronext, no Canada** | ✅ `alphasift/markets.py:58-93` |
| Provider returns indicators natively? | No; all features computed locally | ✅ `alphasift/daily.py:934-986` |
| Fallback between providers | Yes, strong: ordered chains with retries, in-process circuit breaker (3 failures → 5-min cooldown), health-based reordering, persisted cross-process source health, last-good snapshot cache with max age, stale daily-cache fallback flagged `stale_cache`. Non-CN daily has **only** yfinance (no fallback) | ✅ `alphasift/daily.py:52-53,207-218,233-325,399-462`, `alphasift/snapshot.py:137-198`, `alphasift/pipeline.py:352-355` |
| Symbol handling | Yahoo symbols as-is (`AAPL`, `0700.HK`, `7203.T`, `RELIANCE.NS`); CN 6-digit codes mapped to `sh/sz/bj` prefixes per vendor. Preferred shares dropped (US `-P*`, KRX not ending in 0, TW letter suffix). No symbol search / name resolution tool. Indices (^NSEI, ^HSI, SPY) only as T+N benchmarks | ✅ `alphasift/daily.py:328-346,892-925`, `alphasift/snapshot_yahoo.py:61-62,240-244,289-300`, `alphasift/markets.py:58-93` |
| Adjusted vs unadjusted; corporate actions | yfinance `auto_adjust=True`; CN Tencent/akshare/Baostock/Tushare forward-adjusted (qfq), **but Sina fallback is unadjusted** → MA/returns can jump across ex-dates when Tencent fails. CN pack: own forward adjustment from `pre_close`/close ratio, sliced before adjusting (no future-split leakage) | ✅ `alphasift/daily.py:611-613,666-672`, `alphasift/snapshot_us.py:375`, `alphasift/pack.py:443-467`, `alphasift/pack_features.py:86-99` |
| Timezones; sessions; holiday calendars | Per-market IANA tz + session open/close in registry; `latest_settled_close` (close + 30 min settle) gates cache reuse. **No holiday calendars** (weekends only) | ✅ `alphasift/markets.py:21-56,129-167` |
| Currency handling | Market currency tag; fixed approximate `usd_rate` (e.g. INR 85, JPY 150) only for USD liquidity floors; PE/PB only derived when trading == financial currency | ✅ `alphasift/markets.py:52-55`, `alphasift/snapshot_yahoo.py:249-267` |
| Caching | Daily-history JSON cache keyed `code|source|lookback`, TTL 24 h, not read/written mid-session; per-market last-good snapshot cache | ✅ `alphasift/daily.py:493-591`, `alphasift/pipeline.py:783-804`, `alphasift/snapshot.py:201-211` |
| Rate-limit handling / retries | Retries with linear backoff (0.5 s·attempt, max 2 s), per-call timeout 20 s, EastMoney request interval, daily fetch workers default 1 | ✅ `alphasift/daily.py:54,233-306`, `alphasift/config.py:279`, `alphasift/snapshot.py:829` |

## 3. Timeframes & MTF
| Item | Finding | Mark / source |
|---|---|---|
| Supported intervals (1m … 1M) | **Daily only** | ✅ `alphasift/daily.py:599-605,863-870` (`period="daily"`, `frequency="d"`), `alphasift/snapshot_us.py:371-377` |
| Intraday history depth | ❌ none | searched `interval=`, `1m`, `60m` |
| Multi-timeframe in one call? | ❌ | |
| Higher TFs fetched natively or resampled? | ❌ neither (no weekly/monthly) | |
| Timeframe alignment method | ❌ n/a | |
| Current unfinished candle treatment | **Screening includes the live partial daily bar** (features use `iloc[-1]` unconditionally) but does not cache it; T+N evaluation drops bars whose session had not closed at fetch time. Comment "Callers drop in-progress bars" (`snapshot_us.py:368`) is true only for evaluation | ✅ `alphasift/daily.py:944-960`, `alphasift/pipeline.py:796-798`, `alphasift/evaluate.py:1144-1162` |
| Lookahead-bias risk | Low in backtests: pack features & pattern context slice before forward-adjust; pattern replay uses `next_open` fills, walk-forward H1→H2 | ✅ `alphasift/pack_features.py:86-99`, `alphasift/patterns.py:575-588`, `alphasift/mcp.py:251-255` |
| MTF summary / confluence output | ❌ | |

## 4. Indicators
- **Full list** (all hand-written pandas/numpy, local, periods hard-coded — only filter/score *thresholds* are YAML-configurable). Counted 10 distinct indicators:
  1. SMA 5/20/60 → `close.rolling(n).mean()` (`alphasift/daily.py:944-946`); MA10 only in CN pattern context (`alphasift/patterns.py:641`).
  2. MACD 12/26/9 → **status string only** (`bullish` if DIF>DEA and DIF>0, `bearish` mirror, else neutral); values not returned (`alphasift/daily.py:1236-1249`).
  3. RSI 14 → value `rsi14` + status (oversold ≤35, overbought ≥70) (`alphasift/daily.py:1252-1273`).
  4. ATR 20 as % of close (`alphasift/daily.py:1190-1209`).
  5. 60-day ROC `change_60d` (`alphasift/daily.py:954-956`).
  6. 20-day annualised realised volatility (std(ddof=1)·√252) (`alphasift/daily.py:1171-1177`).
  7. 20-day max drawdown (`alphasift/daily.py:1180-1187`).
  8. Volume ratio: last volume / mean of previous 20 (`alphasift/daily.py:1156-1168`).
  9. Donchian-style 20-day breakout % vs prior 20-day high + 20-day range % + consolidation days (`alphasift/daily.py:1100-1133,1212-1220`).
  10. Price-vs-MA20 distance `pullback_to_ma20_pct` (`alphasift/daily.py:1113-1117`).
  - Derived: `ma_bullish` (MA5≥MA20≥MA60), `price_above_ma20`, `body_pct`, composite `signal_score` 0-100 (`alphasift/daily.py:961-970,1276-1304`), daily data-quality score/flags (`alphasift/daily.py:1031-1091`).
  - CN-pack-only pattern features (≈45, ATR-normalised): `body_atr`, `breakout_20d_atr`, shadows/ATR, `close_pos_in_bar`, `ma20_slope_5d_pct`, `pos_in_60d`, vol ratios 1d/5d/20d, overhead supply (volume share in [close, close·1.10] over 60 bars using typical price) (`alphasift/patterns.py:640-801,1122-1147`).
- **Moving averages:** SMA only exposed. EMA only inside MACD; no WMA/HMA/VWMA/DEMA/TEMA. No crossover (golden/death) detection — only alignment state. MA slope only in CN pattern features. Price-vs-MA20 distance yes (MA60/MA5 distance no). No SMA200.
- **Correctness:**
  - EMA seeding: `ewm(span, adjust=False)` → seeded with first close; minimum 35 bars before a status is emitted (`alphasift/daily.py:1237-1242`). Pack version replicates the same recursion (`alphasift/pack_features.py:239-271`). With the 35-bar floor the EMA26 seed bias is not negligible, but only a coarse status is output.
  - RSI smoothing: **simple rolling mean of gains/losses (Cutler RSI), not Wilder RMA** (`alphasift/daily.py:1256-1257`; pack: plain mean of last 14 diffs `alphasift/pack_features.py:279-281`). Values will differ from TradingView/TA-Lib. When there were no down days (loss=0), RSI returns **None → "neutral"** instead of 100 (`alphasift/daily.py:1258-1262`; test asserts this behaviour `tests/test_pack_features.py:62,102`) — a strong uptrend is never flagged overbought.
  - ATR smoothing: simple mean of the last 20 TR values, not Wilder (`alphasift/daily.py:1202`; `alphasift/pack_features.py:405-419`; pattern ATR20 = SMA with min 14 valid bars `alphasift/patterns.py:660`).
  - Warm-up: SMA via `rolling(n)` → NaN until n bars → `None`; MACD needs ≥35 bars; RSI needs >14; quality flags `short_history_lt30/lt60` (`alphasift/daily.py:1036-1041`).
  - History for long MAs: default `DAILY_LOOKBACK_DAYS=120` bars (min 30) (`alphasift/config.py:276,474`); enough for MA60/ROC60, **no MA200 anywhere**; CN pack holds 250 sessions (`alphasift/pack.py:37`). Weekly n/a.
  - NaN handling: inf→NaN, rows without close dropped, **missing O/H/L filled with close** (silently shrinks TR/ATR) (`alphasift/daily.py:1017-1027`); JSON output converts NaN/Inf to `null` (`alphasift/jsonutil.py:43-77`).
  - Source mixing: CN `auto` chain can fall back from qfq Tencent to unadjusted Sina (`alphasift/daily.py:666-672`), so indicators may be computed on unadjusted data without any flag other than `daily_source`.

## 5. Beyond indicators
| Feature | Finding | Mark / source |
|---|---|---|
| Support/resistance | Only 20-day prior high (breakout) and "overhead supply" volume-at-price proxy; no levels/pivots | ✅ `alphasift/daily.py:1104-1109`, `alphasift/diagnose.py:121-132` |
| Candlestick patterns | CN only, YAML-declared (three white soldiers, shooting star confirm, single yang hold, bottom volume yang …) over CN pack | ✅ `alphasift/patterns/*.yaml`, `alphasift/patterns.py:1150` |
| Chart patterns | CN only: box breakout, double-bottom neckline breakout, MA20 shrink pullback, steady trend breakout | ✅ `alphasift/patterns/box_breakout.yaml`, `alphasift/patterns.py:852` |
| Divergences | ❌ | searched `diverg` (only a CN regime label) |
| Volume analysis (VWAP, OBV, volume profile) | Volume ratio + overhead-supply proxy only; ❌ VWAP/OBV/volume profile | ✅ `alphasift/daily.py:1156-1168` |
| Relative strength vs index/sector | ❌ in screening; benchmark only for T+N excess return | ✅ `alphasift/markets.py:48-51` |
| Signal scoring / composite rating | Yes: `signal_score` + 9 weighted factors (value, liquidity, momentum, reversal, activity, stability, size, theme_heat, topic_alignment) with optional cross-sectional rank blend | ✅ `alphasift/scorer.py:12-22,96-149,264-301` |
| Screener | Core feature: YAML hard filters → factor score → optional LLM re-rank → risk & sector-diversity overlay | ✅ `alphasift/pipeline.py:59-681` |
| Backtesting | Forward T+N ledger of saved picks; CN pattern replay with next-open fills, Newey-West t, BH-FDR q, walk-forward regime audit | ✅ `alphasift/evaluate.py`, `alphasift/pattern_replay.py:159,216,314` |
| Alerts | Notification channels (webhooks etc.), not price alerts; MCP exposes status only | ✅ `alphasift/mcp.py:325-333` |
| Chart images | ❌ in MCP (HTML dashboard/UI exists outside MCP) | |

## 6. ETF-specific
| Feature | Finding | Mark / source |
|---|---|---|
| Holdings | ❌ — Yahoo snapshot keeps only `quoteType == EQUITY`, so ETFs are dropped | ✅ `alphasift/snapshot_yahoo.py:234-235` |
| Expense ratio | ❌ | |
| AUM | ❌ | |
| NAV vs price (premium/discount) | ❌ | |
| Tracking error | ❌ | |
| Sector/country exposure | ❌ (sector only for picked stocks' diversification) | |
| ETF overlap | ❌ | |

## 7. LLM / MCP tool design
- **Tool count: 15** (README now says 15; brief said 14). Plus 4 resources, 4 prompts (`alphasift/mcp.py:161-475,478-567,598-614`; asserted in `tests/test_mcp.py:247`).

| Tool | Purpose | Inputs |
|---|---|---|
| `alphasift_list_strategies` | strategy catalog | `market?` |
| `alphasift_get_strategy` | full YAML config + weights | `name` (req) |
| `alphasift_compare_strategies` | diff two strategies | `base`, `target` (req) |
| `alphasift_screen` | run a screen → ScreenResult | `strategy` (req), `market`=cn, `max_output` 1-50, `use_llm`=false, `explain_filters`, `llm_context` (≤4000 chars) |
| `alphasift_list_patterns` | CN pattern specs | `include_experimental` |
| `alphasift_scan_patterns` | scan local CN pack | `patterns[]?`, `trade_date?`, `include_experimental` |
| `alphasift_replay_patterns` | CN walk-forward pattern replay | `patterns[]?`, `warmup_days` 10-200, `cost_bps` 0-200, `allowed_regimes[]`, `excluded_regimes[]`, `max_overhead_pct` |
| `alphasift_overview` | ops overview | `strategy?`, `runs_limit` 1-50, `live_data_check` |
| `alphasift_doctor_data_sources` | source health | `strategy?`, `market?`, `run_live`, `check_daily` |
| `alphasift_notify_status` | notification config (no secrets) | — |
| `alphasift_list_runs` | saved runs | `limit` 1-100, `strategy?`, `market?` |
| `alphasift_markets_digest` | multi-market digest from saved runs | `markets[]`, `trade_date?`, `include_news`, `detail_url?` |
| `alphasift_daily_report` | CN post-close report | `trade_date?`, `include_runs`, `include_experimental_patterns`, `detail_url?` |
| `alphasift_markets` | market registry | `market?` |
| `alphasift_diagnose_stock` | single-stock profile + 5-60 bars + strategy audit | `code` (req), `market`=cn, `include_announcements`, `allow_live_fetch`=false, `runs_limit` 0-100, `bars_limit` 5-60 |

- **Schema quality:** typed, `additionalProperties:false`, min/max on ints, defaults; server rejects unknown argument names (`alphasift/mcp.py:1136-1142`) and validates types/ranges/dates/URLs/path-traversal in handlers (`alphasift/mcp.py:45-146`). **No `enum`** for `market`, `strategy`, regimes (free strings, validated server-side). Several tools need local state (CN pack, saved runs) not obvious from schemas; CN pack is "private and not publicly distributed" — must be built locally (`alphasift/pack.py:547-551`), so 3 tools (`scan_patterns`, `replay_patterns`, `daily_report`) fail out of the box.
- **Output format:** raw `asdict()` dumps pretty-printed with `indent=2` (`alphasift/mcp.py:1145`); Pick objects carry 89 fields (`alphasift/models.py`, class `Pick`), mostly empty for non-CN/no-LLM. Numeric MA/RSI values are **not** in Pick (only `macd_status`, `rsi_status`, `ma_bullish`, `signal_score`, …); `diagnose_stock` exposes ma5/20/60 only for CN pack. No interpretation text except LLM fields and `degradation` notes.
- **Typical response size (estimated):** method = fields × ~10 tokens/line (indent-2 JSON, keys + nulls). `alphasift_screen`: ~1.1-1.3k tokens/pick (89 fields + factor_scores + scorecard result) → default 5 picks ≈ 6-8k tokens; `max_output=50` ≈ 55-65k tokens; `explain_filters` adds waterfall strings (~0.5-1k). `list_strategies` 12 × ~250 ≈ 3k; `get_strategy` ≈ 1.5-2.5k; `markets` ≈ 1k; `diagnose_stock` 1-4k (60 bars × 5 numbers ≈ 1.5k + 12-strategy audit ≈ 1k); `scan_patterns` **unbounded** (no cap on signals, ~200 tokens/signal over a 5000-stock universe) (`alphasift/patterns.py:181-206`).
- **MCP resources / prompts / structured output:** 4 resources (`alphasift://skill|strategies|patterns|markets`) and 4 prompt templates with validated args (`alphasift/mcp.py:1155-1229,981-1106`). No `outputSchema`/`structuredContent` (protocol 2024-11-05).
- **Error messages:** tool errors returned as `isError:true` with `Type: message` truncated to 300 chars (`alphasift/mcp.py:1150-1154`) — usually actionable (e.g. "Strategy 'x' does not support market 'in'. Supported: …", "CN DailyPack unavailable … Build a pack with `alphasift pack build`"). Protocol-level internal errors only show the exception type (`alphasift/mcp.py:968-975`). Good stdout hygiene: real stdout fd is dup'd for protocol, fd 1 redirected to stderr so library prints can't corrupt the stream (`alphasift/mcp.py:1338-1341`).
- Single-threaded blocking loop; a `screen` can take 90 s+ (Yahoo budget) with no progress notifications.

## 8. Engineering
| Item | Finding | Mark / source |
|---|---|---|
| Tests (do they check indicator values?) | 58 test files, ~773 tests. Indicator tests check properties/signs and pack-vs-per-stock parity, **not reference values** (no TA-Lib/TradingView comparison); tests lock in RSI=None on zero-loss. Diagnose tests only use `allow_live_fetch=False`, so the broken live paths are untested | ✅ `tests/test_daily.py:31-59`, `tests/test_pack_features.py:62,102`, `tests/test_diagnose_and_tuner.py:118,134,167` |
| CI | GitHub Actions: ruff + pytest on Python 3.10 and 3.13, pinned action SHAs; extra workflows for data pack, publishing, track record | ✅ `.github/workflows/ci.yml` |
| Typing | Type hints widespread; no mypy in CI | ✅ `.github/workflows/ci.yml` |
| Structure | Flat package of ~55 modules; strict YAML schema (unknown keys rejected, `yaml.safe_load`) | ✅ `alphasift/strategy.py:209,1058-1062` |
| Docs | Extensive (EN/ZH/JA READMEs, docs/, SKILL.md); marketing-heavy, some Chinese-only YAML comments | 📄 `docs/`, `README.en.md` |
| Logging | `logging` module; data issues surfaced in a `degradation` list in results | ✅ `alphasift/pipeline.py:131,259-404` |
| Error handling | Defensive coercion everywhere (`finite_float`, `safe_int`), quality flags, partial-snapshot handling. But broad `except Exception` swallows real bugs (see diagnose bugs) | ✅ `alphasift/diagnose.py:430-457` |
| Security | No secrets in repo (`.env.example` placeholders). Tushare default endpoint is plain **http** (`http://api.waditu.com`) so a configured token travels unencrypted. Docker `serve` binds 0.0.0.0 but screening auto-disabled off-loopback. MCP is read-only; `use_llm=true` sends candidates to the configured LLM; `include_news` makes outbound calls | ✅ `alphasift/daily.py:55`, `alphasift/snapshot.py:31`, `Dockerfile`, `alphasift/server.py:784` |

## 9. Verdict
- **Strengths:**
  - Mature data-reliability engineering: multi-source chains, circuit breaker + persisted source health, last-good caches, stale/partial flags, per-row data-quality score, everything reported in a `degradation` list (`alphasift/daily.py:399-462,1031-1091`, `alphasift/snapshot.py:137-198`).
  - Session-aware caching and lookahead discipline: no caching of mid-session bars, evaluation drops unfinished bars, point-in-time slicing before split adjustment (`alphasift/pipeline.py:783-804`, `alphasift/evaluate.py:1144-1162`, `alphasift/pack_features.py:86-99`).
  - Declarative, strictly validated YAML screens (hard filters + factor weights + scoring profile), with waterfall diagnostics explaining which filter removed candidates (`alphasift/filter.py:127-200`, `alphasift/strategy.py:1058-1062`).
  - Careful hand-rolled stdio MCP: strict arg validation, unknown-arg rejection, stdout fd isolation, NaN-safe JSON, useful resources/prompts.
- **Weaknesses:**
  - TA is thin and non-standard: SMA 5/20/60 only, MACD as status only, Cutler RSI (SMA) and SMA-ATR, hard-coded periods, no MA200/EMA/crossovers, daily only.
  - For US/India the technical layer is mostly unused: default strategies have no daily-feature filters and `DAILY_ENRICH_ENABLED` defaults false, so US/IN "momentum" = one-day `change_pct` (`alphasift/config.py:274`, `alphasift/scorer.py:264-277`, `alphasift/strategies/us_momentum_quality.yaml:35-41`); India gets one strategy.
  - Heavy outputs (89-field picks, indent-2 JSON, unbounded pattern scans); several tools depend on a private/locally built CN pack.
  - Broken `diagnose_stock` live paths (see below); unofficial endpoints (Yahoo screener, Tencent, Sina, EastMoney) with ToS/breakage risk; no holiday calendars; no ETFs/indices as instruments; no Euronext/Canada.
- **Gaps (vs user's goal):** MTF, intraday, weekly/monthly, WMA/HMA/VWMA/DEMA/TEMA, crossovers, Bollinger, VWAP, ADX, Stochastic, Supertrend, Ichimoku, OBV, pivots, ETF data, symbol search, index analysis.
- **Design ideas worth reusing (ideas only):**
  - Market registry object (tz, session open/close, suffixes, benchmark, currency, cap floor) driving cache-validity via "latest settled close" — directly reusable for MTF bar-finalisation logic.
  - Per-result `degradation` / `data_quality_score` + flags (short history, invalid OHLC, stale cache, fallback used) so the LLM knows how much to trust numbers.
  - Source health circuit breaker with reordering; last-good cache marked stale with age.
  - ATR-normalised thresholds (`body_atr`, `breakout_20d_atr`) so rules transfer across price levels/markets.
  - Statistical "graduation" of signals (experimental → active only after walk-forward, Newey-West, FDR) — good model for honest signal reporting.
  - Strict schema for user-defined screens (unknown keys rejected) + filter waterfall explaining eliminations.
- **Mistakes to avoid:**
  - Calling helper functions with wrong signatures behind `except Exception` (silent permanent failure).
  - Mixing adjusted and unadjusted sources in one fallback chain.
  - Returning RSI=None when avg loss is 0; using SMA instead of Wilder for RSI/ATR while naming them RSI/ATR.
  - Dumping whole dataclasses (89 fields, mostly null) with indentation; no caps on list outputs.
  - Computing features on the live unfinished daily bar without labelling it.
- **Worst correctness problem:** `diagnose_stock` live fallbacks are dead code: `fetch_snapshot_with_fallback(market=market_id, config=cfg)` passes an unknown `config` kwarg and omits required positional `sources` (`alphasift/diagnose.py:433` vs signature `alphasift/snapshot.py:112-120`), and `fetch_daily_history(norm_code, days=…)` uses a non-existent `days` kwarg (`alphasift/diagnose.py:443` vs `alphasift/daily.py:178-188`). Both raise `TypeError`, swallowed into `live_snapshot_unavailable:TypeError` / `live_kline_unavailable:TypeError`. Result: for US/India (no CN pack) the MCP diagnose tool can never fetch a quote or bars, returning only saved-run data. Runner-up: Cutler RSI with None on zero loss (`alphasift/daily.py:1256-1262`).
- **Hands-on candidate:** Yes, moderately: runs on Python with no API key (`uvx alphasift mcp` or `pip install alphasift && alphasift mcp`); `alphasift_screen` with `strategy=global_value, market=in` or `us_momentum_quality, market=us` needs only Yahoo access. Pattern/daily-report tools need a locally built CN pack (`alphasift pack build`).

## Matrix row
```json
{"repo": "ZhuLinsen/alphasift", "license": "Apache-2.0", "lang": "Python", "mcp_sdk": "none (hand-rolled JSON-RPC, MCP 2024-11-05)", "transports": "stdio", "install": "uvx/pip (alphasift mcp)",
 "providers": "Yahoo screener+yfinance (US/HK/JP/KR/TW/IN), Naver (KR PE/PB), Tencent/Sina/akshare/efinance/EastMoney/Baostock/Tushare (CN), Wikipedia S&P500 list", "free_data": "yes", "official_api": "no",
 "us_daily": "yes", "us_intraday": "no", "india_daily": "yes", "india_intraday": "no", "other_top10": "yes",
 "etf_support": "no", "index_support": "no",
 "intervals": "1d", "weekly_monthly": "no", "mtf_one_call": "no", "resample_htf": "no", "unfinished_candle_handling": "yes", "mtf_confluence": "no",
 "indicators_count": 10, "indicator_engine": "hand-written pandas/numpy", "provider_indicators": "no", "params_configurable": "no", "enough_history_long_ma": "no",
 "sma": "yes", "ema": "no", "wma": "no", "hma": "no", "vwma": "no", "dema_tema": "no", "ma_crossover": "no", "ma_slope": "yes", "price_ma_distance": "yes",
 "rsi": "yes", "rsi_wilder": "no", "macd": "yes", "bollinger": "no", "atr": "yes", "vwap": "no", "adx": "no", "stochastic": "no", "supertrend": "no", "ichimoku": "no", "obv": "no", "pivots": "no",
 "support_resistance": "no", "candlestick_patterns": "yes", "chart_patterns": "yes", "divergence": "no", "volume_profile": "no", "relative_strength": "no", "signal_scoring": "yes", "screener": "yes", "backtesting": "yes", "alerts": "no", "chart_images": "no",
 "etf_holdings": "no", "etf_expense_aum": "no", "etf_premium_discount": "no", "etf_overlap": "no",
 "tool_count": 15, "output_style": "raw dataclass JSON (indent=2) + degradation notes", "structured_output": "no", "resources": "yes", "prompts": "yes", "est_response_tokens": "screen ~6-8k (5 picks) up to ~60k (50); diagnose 1-4k; scan_patterns unbounded",
 "tests": "yes", "indicator_value_tests": "no", "ci": "yes", "typing": "yes", "caching": "yes", "rate_limit_handling": "yes", "fallback_providers": "yes", "symbol_normalization": "yes", "adjusted_prices": "yes"}
```
Notes on matrix values: `ma_slope` = CN-pack pattern feature only; `candlestick_patterns`/`chart_patterns`/`backtesting` = CN only; `unfinished_candle_handling` = "yes" for caching/evaluation, but screening still computes on the live bar; `ema` = internal to MACD only; `other_top10` = China, Japan, HK, Taiwan, Korea (no Euronext/Canada); `indicators_count` counts SMA, MACD, RSI, ATR, ROC60, realised vol, max drawdown, volume ratio, 20d breakout/range, price-vs-MA distance.
