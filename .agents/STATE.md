# Project state

_Last updated: 2026-12-13. Update this before you stop working._

## One-line summary
The research is complete and **the first version of the Go server is built** (seven tools, US and India, Yahoo; `get_levels` added for issue #29). The repository
is public at https://github.com/denny771/mcp-ta-atlas, and `main` is protected (pull requests only; only the maintainer merges).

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
5. **Next for the server** (nothing started): watch it with a market open (a forming bar was never seen live); add India's
   2027 holidays when NSE publishes them (the calendar ends 2026-12-31); a provider fallback; `scan`,
   `get_etf_info`; releases with built binaries. Open checks: whether Yahoo's intraday prices are split adjusted, and its real US delay (15 minutes is assumed; measure
   with the market open).
6. **Spec and decisions:** `docs/spec/server-spec.md`, DECISIONS.md D8 to D12.
7. **Build and test:** `go test ./...`. On the maintainer's machine Go is unpacked in the ignored folder
   `research/mcp-ta-landscape/_handson/go`, not on the PATH.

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
