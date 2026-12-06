# mcp-ta-atlas

An open research project on **MCP servers for stock and ETF technical analysis**: what exists, what
is broken, what is missing, and what a better server should look like. The goal is a
multi-timeframe technical-analysis MCP server that uses free data sources, with provider
fallbacks and tested indicator math, covering US and India first, then other major markets.

**Status:** research complete (2026-12-06); no server has been built yet.

## Start here

| If you want to... | Read |
|---|---|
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
research/mcp-ta-landscape/   the landscape analysis: report, matrices, per-repo notes, findings
.agents/                     shared memory for AI agents: where we are, what is pending, rules
.github/                     issue forms, PR template, CODEOWNERS
docs/                        maintainer setup (branch protection, labels, project board)
```

## License and liability

[MIT](LICENSE): use, copy, modify, fork, sell, do what you like. No warranty, and the maintainers and
community accept no liability. See [DISCLAIMER.md](DISCLAIMER.md). Not financial advice.

## Governance

Only the maintainer merges into `main`. Everyone else contributes through issues and pull requests
from forks. See [GOVERNANCE.md](GOVERNANCE.md).
