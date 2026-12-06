# Project state

_Last updated: 2026-12-06. Update this before you stop working._

## One-line summary
The landscape research on MCP servers for stock/ETF technical analysis is complete and committed.
The repository has just been set up locally. It has **not been published to GitHub yet**. No MCP
server has been built.

## Done
- Landscape research: 2,117 candidate repos found, 25 deep-dived (Tier A), 58 light-reviewed (Tier B,
  24 actually read), 11 more read from a GitHub code search. Report, matrix and per-repo notes are in
  `research/mcp-ta-landscape/`.
- Hands-on tests: 5 Python and 2 TypeScript servers run; indicator accuracy checked against TA-Lib;
  a `pandas_ta` check.
- Provider survey: free data sources and limits (tested for Yahoo, web-sourced for others).
- Contribute-or-build analysis (see DECISIONS.md): build a small new core, send small bug fixes upstream.
- Local git repository, MIT licence, contribution process, issue forms, PR template, governance,
  security policy, `.agents/` memory, `.secrets/` handling, secrets pre-commit hook.

## Pending: needs the maintainer
1. **Repository name: decided, `mcp-ta-atlas`** (see DECISIONS.md D5). No repo with that name was found on
   GitHub search on 2026-12-06.
2. **GitHub owner and visibility** (account or org, public or private).
3. **Commit identity.** The first commit uses a placeholder author. Fix with
   `git commit --amend --reset-author` after setting `user.name` and `user.email` (use a GitHub
   no-reply address if you want to keep your email private) before publishing.
4. **Replace placeholders:** `.github/CODEOWNERS` (`MAINTAINER_GITHUB_HANDLE`) and
   `.github/ISSUE_TEMPLATE/config.yml` (`OWNER/REPO`).
5. **Publish and protect `main`.** Needs the maintainer's own GitHub login. Steps in
   `docs/MAINTAINER_SETUP.md`. Apply the ruleset immediately after publishing.
6. **Decide whether to lift the "research only, do not build" rule** so the server can be started.

## Pending: any contributor or agent
- The 34 unreviewed Tier B repos (named in REPORT.md section 9) were deliberately left unreviewed.
  Reviewing them is optional, low priority.
- Optional deeper reads: `bshada/nse-bse-mcp`, `calvernaz/alphavantage`, the A-share servers' indicator code.
- The code search's `java` query failed once (HTTP 503) and was not retried.
- The report's claim that "24 reviewed Tier B did not combine the features either" was carried over
  from earlier text and not re-verified against the Tier B notes.
- The repo holds reports and findings only. The scripts, raw dumps, logs and price data that the report
  cites live in the maintainer's local archive. Publish any of them only on request, as a separate pull
  request, and check redistribution terms first (the price data is Yahoo-derived; Yahoo is personal-use).
- Cited script paths (`_raw/*.py`, `_handson/*.py`) do not exist in the repo; do not treat them as broken links.

## Blocked
Nothing is blocked on tooling. Items 2 to 6 above wait on the maintainer.

## If you are an agent starting now
1. Read [RULES.md](RULES.md) and [CONTEXT.md](CONTEXT.md).
2. Do not publish or push anything. Ask the maintainer.
3. Pick a "Pending: any contributor or agent" item, work on a branch, then update this file and LOG.md.
