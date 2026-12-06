# Context for agents

## Goal
Eventually: an open-source MCP server for **multi-timeframe technical analysis of stocks, ETFs and
indices**, using **free data sources only**, with provider fallbacks, locally computed and tested
indicators, US and India (NSE, BSE) first, then the other largest markets. Right now: a research
repository that shows what exists and what is missing.

## Where things are
| What | Where |
|---|---|
| Main report (9 sections) | `research/mcp-ta-landscape/REPORT.md` |
| 25 deep-dived repos, 78 columns | `research/mcp-ta-landscape/matrix.csv` |
| Every repo considered, with tier and reason | `research/mcp-ta-landscape/candidates.csv` |
| One note per reviewed repo, with file:line evidence | `research/mcp-ta-landscape/repos/` |
| How candidates were found | `research/mcp-ta-landscape/DISCOVERY.md` |
| Findings, provider and library notes | `research/mcp-ta-landscape/_raw/*.md` |
| Accuracy results table | `research/mcp-ta-landscape/_handson/accuracy.csv` |
| Scripts, raw dumps, logs cited in the report | not in the repo (maintainer's local archive) |
| URL and commit of every cloned repo | `research/mcp-ta-landscape/repos-manifest.csv` |

## Evidence marks used in notes
verified in code with `file:line` · README only · absent · unknown. "Unknown" and "README only" are
never counted as "has the feature". "x of 25" counts refer to the 25 Tier A repos.

## Terms
- **MTF**: multi-timeframe analysis in one call. **Confluence**: a combined verdict across timeframes.
- **Tier A / B**: deep-dived vs light-reviewed repos. **Warm-up**: bars needed before an indicator is valid.
- **Forming bar**: the current unfinished candle; it changes indicator values until it closes.
- **Wilder smoothing**: the standard RSI/ATR/ADX smoothing. A simple average is a common bug.

## Environment notes (from the research machine)
Low-spec laptop (about 4 GB RAM): run one heavy job at a time. Windows with Git Bash and PowerShell.
Python scripts that print non-ASCII need `python -I -X utf8`. Hands-on runs happened on a weekend,
so unfinished-candle behaviour was not observed live.

## What not to assume
Provider limits and repository states are dated. Re-check before relying on them.
