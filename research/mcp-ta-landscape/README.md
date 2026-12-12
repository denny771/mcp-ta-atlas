# MCP technical-analysis landscape (research)

Start with [REPORT.md](REPORT.md). It is written to support design and implementation decisions.

| Path | Contents |
|---|---|
| `REPORT.md` | The 9-section analysis |
| `matrix.csv` | 25 deep-dived repos x 78 features (plus one historical row) |
| `candidates.csv` | All 2,100+ repos considered, with tier and reason |
| `DISCOVERY.md` | How candidates were found |
| `repos/` | One note per reviewed repo, with `file:line` evidence |
| `go-libraries.md` | Go libraries for data, calendars and indicators |
| `yahoo-and-calendar-checks.md` | Checks run before building: Yahoo access, resampling, India calendar |
| `repos-manifest.csv` | URL and commit of each repository that was cloned for review |
| `_raw/*.md` | Findings from the hands-on tests and accuracy checks, provider and library notes, benchmark notes |
| `_handson/accuracy.csv` | Indicator accuracy results against TA-Lib |

## What is deliberately not in this repository

This repository keeps the context needed to build the server, not every working file.

- **Scripts, raw dumps and logs** (search and scan scripts, hands-on test scripts, plans, captured tool
  output, scraped pages, price data). The report and notes cite some of them by path
  (`_raw/*.py`, `_handson/*.py`, `_handson/results/`). They are in the maintainer's local archive. If you
  need one to check a claim, open an issue and ask; it can be added in a separate pull request.
- **Clones of the reviewed repositories.** They have their own licences, some none. To get one:
  `git clone <url>` then `git checkout <commit>` using `repos-manifest.csv`.
- **Downloaded tools and virtual environments**, and the `ta` 0.11.0 source archive (download it from PyPI and
  check the sha256 given in the report).

Where a note cites a file that is not here, treat the claim as the original author's record and verify it
before building on it.
