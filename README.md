# mcp-ta-atlas

An MCP server for **multi-timeframe technical analysis of US and Indian stocks and ETFs**, written in
Go, with the research behind it. Indicators are computed locally from free data and checked against TA-Lib,
unfinished bars are left out, and a missing value is reported with a reason, never as zero.

**Status:** first version (0.1.0-dev). US and India, Yahoo data, no API key. No provider fallback yet.

## Run it

You need [Go](https://go.dev/dl/) 1.27.5 or later.

```sh
git clone https://github.com/denny771/mcp-ta-atlas
cd mcp-ta-atlas
go build ./cmd/mcp-ta-atlas
```

Point your MCP client at the built program (it speaks MCP on stdin and stdout). For example:

```json
{"mcpServers": {"ta-atlas": {"command": "/full/path/to/mcp-ta-atlas"}}}
```

| Tool | What it gives |
|---|---|
| `resolve_symbol` | symbols for a company name or ticker |
| `get_ohlcv` | price bars, from 1 minute to 1 month |
| `get_indicators` | SMA, EMA, WMA, HMA, VWMA, DEMA, TEMA, RSI, MACD, Bollinger, ATR, ADX, Stochastic, OBV, VWAP, Supertrend |
| `get_ma_analysis` | moving averages: distance, slope, last crosses |
| `analyze_mtf` | trend and momentum across timeframes, with reasons; no score, no advice |
| `get_levels` | support and resistance from confirmed swings, or classic pivots; the method is named |
| `get_market_status` | open or closed, last and next session |

Symbols: `AAPL`, `SPY`, `RELIANCE.NS`, `RELIANCE.BO`, `^NSEI`.

**Know before relying on it**
- Data comes from Yahoo's unofficial endpoints: for personal use, under Yahoo's terms, and it can stop working
  at any time.
- Yahoo gives no volume for NSE's opening bar at 1m, 5m, 1h and 4h, so volume readings are refused there.
  15m, 30m and daily are unaffected.
- The India holiday calendar ends on 2026-12-31. After that, today's bar counts as complete only if Yahoo's
  session times show it, and weekly and monthly bars wait until the next one starts.
- The multi-timeframe thresholds are untested defaults.

The environment variable `MCP_TA_USER_AGENT` changes the name the server sends to Yahoo.

## Start here

| If you want to... | Read |
|---|---|
| Read how the server is meant to behave | [docs/spec/server-spec.md](docs/spec/server-spec.md) |
| Understand the landscape in 10 minutes | [research/mcp-ta-landscape/REPORT.md](research/mcp-ta-landscape/REPORT.md) |
| See the 25 deep-dived repos side by side | [matrix.csv](research/mcp-ta-landscape/matrix.csv) and [repos/](research/mcp-ta-landscape/repos/) |
| See all 2,100+ repos that were considered | [candidates.csv](research/mcp-ta-landscape/candidates.csv) |
| See how a number was produced | [findings_accuracy.md](research/mcp-ta-landscape/_raw/findings_accuracy.md), [findings_handson.md](research/mcp-ta-landscape/_raw/findings_handson.md) and the report's "Reproduce" section |
| Contribute | [CONTRIBUTING.md](CONTRIBUTING.md) |
| Work on this with an AI agent | [AGENTS.md](AGENTS.md) and [.agents/](.agents/README.md) |

## Headline findings

- No reviewed server combines free data, locally computed indicators, several timeframes in one
  call, and an explainable confluence output. One tiny repo with no license comes close.
- Correctness is the weak point: simple-average RSI, an ADX that is always zero, a wrong
  Supertrend, swapped MACD columns, hourly bars with the time stripped.
- Free data is fragile. Yahoo is unofficial; TradingView-based tools have already lost features.

## Repository layout

```
cmd/, internal/              the server
scripts/                     generators for test data and the India calendar
research/mcp-ta-landscape/   the landscape analysis: report, matrices, per-repo notes, findings
.agents/                     shared memory for AI agents: where we are, what is pending, rules
.github/                     issue forms, PR template, CODEOWNERS
docs/                        server spec and maintainer setup
```

## License and liability

[MIT](LICENSE): use, copy, modify, fork, sell, do what you like. No warranty, and the maintainers and
community accept no liability. See [DISCLAIMER.md](DISCLAIMER.md). Not financial advice.

## Governance

Only the maintainer merges into `main`. Everyone else contributes through issues and pull requests
from forks. See [GOVERNANCE.md](GOVERNANCE.md).
