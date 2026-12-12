# Project state

_Last updated: 2026-12-12. Update this before you stop working._

## One-line summary
The landscape research on MCP servers for stock/ETF technical analysis is complete and committed.
The repository is **published and public** at https://github.com/denny771/mcp-ta-atlas, and `main` is
protected (pull requests only; only the maintainer merges). No MCP server has been built.

## Done
- Landscape research: 2,117 candidate repos found, 25 deep-dived (Tier A), 58 light-reviewed (Tier B,
  24 actually read), 11 more read from a GitHub code search. Report, matrix and per-repo notes are in
  `research/mcp-ta-landscape/`.
- Hands-on tests: 5 Python and 2 TypeScript servers run; indicator accuracy checked against TA-Lib;
  a `pandas_ta` check.
- Provider survey: free data sources and limits (tested for Yahoo, web-sourced for others).
- Contribute-or-build analysis (see DECISIONS.md): build a small new core, send small bug fixes upstream.
- Published to GitHub (public), `main` ruleset applied and tested, labels created, secret scanning and
  push protection on, private vulnerability reporting on.
- Local git repository, MIT licence, contribution process, issue forms, PR template, governance,
  security policy, `.agents/` memory, `.secrets/` handling, secrets pre-commit hook.

## Pending: needs the maintainer
1. **Repository name: decided, `mcp-ta-atlas`** (see DECISIONS.md D5). No repo with that name was found on
   GitHub search on 2026-12-06.
2. **Projects board** is public (read-only for visitors) at https://github.com/users/denny771/projects/2 with the
   default columns. Only issues labelled `task` belong on it. **Enable the auto-add rule once in the UI** (project >
   Workflows > Auto-add to project, filter `is:issue label:task`), see `docs/MAINTAINER_SETUP.md` section 5.
   The roadmap is also in milestones M0 to M4 and the pinned tracking issue (#10).
3. **Check in the GitHub UI:** Discussions categories. (The Actions setting "approval for outside
   collaborators" was applied through the API.)
4. **Optional:** `gh auth logout` when you no longer need the CLI logged in (it holds a token with
   `repo`, `read:org`, `gist`, `project` scopes).
5. **Decide whether to lift the "research only, do not build" rule** so the server can be started.
6. **Language: decided, Go** (DECISIONS.md D8). The server spec (issue #7) should be written for Go. Go libraries were
   surveyed on 2026-12-12 (`research/mcp-ta-landscape/go-libraries.md`): TA-Lib's Go module and `go-yfinance` look usable
   (untested); no Go calendar is good enough for India. Yahoo: try a plain Go client first (DECISIONS.md
   D9). Tested from Go on 2026-12-12: works with our own User-Agent.
7. **Server spec accepted as the starting draft** (`docs/spec/server-spec.md`, D10). Its section 10 lists the checks to run
   before building. Done on 2026-12-12 without Go: resampling (#6), India calendar, Yahoo with a plain Python client
   (`research/mcp-ta-landscape/yahoo-and-calendar-checks.md`). The Go checks were done too
   (`research/mcp-ta-landscape/go-checks.md`, versions in D11). Left: intraday split adjustment, 2027 India holidays, and
   the maintainer's decision to build (issue #8).

## Pending: any contributor or agent
- The 34 unreviewed Tier B repos (named in REPORT.md section 9) were deliberately left unreviewed.
  Reviewing them is optional, low priority.
- Optional deeper reads: `bshada/nse-bse-mcp`, `calvernaz/alphavantage`, the A-share servers' indicator code.
- The code search's `java` query failed once (HTTP 503) and was not retried.
- The Tier B claim was re-checked on 2026-12-12 (issue #2): it was wrong, one repo (rs-radar) qualifies narrowly. See
  `research/mcp-ta-landscape/repos/tier-b-recheck.md`.
- The repo holds reports and findings only. The scripts, raw dumps, logs and price data that the report
  cites live in the maintainer's local archive. Publish any of them only on request, as a separate pull
  request, and check redistribution terms first (the price data is Yahoo-derived; Yahoo is personal-use).
- Cited script paths (`_raw/*.py`, `_handson/*.py`) do not exist in the repo; do not treat them as broken links.

## Blocked
Nothing is blocked on tooling. Items 2 to 5 above wait on the maintainer. Roadmap issues #2 to #8 are open for contributors.

## If you are an agent starting now
1. Read [RULES.md](RULES.md) and [CONTEXT.md](CONTEXT.md).
2. Do not publish or push anything. Ask the maintainer.
3. Pick a "Pending: any contributor or agent" item, work on a branch, then update this file and LOG.md.
