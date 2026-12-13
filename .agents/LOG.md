# Session log (append-only, newest at the bottom)

Format: `## YYYY-MM-DD, who, topic` then short bullets. No secrets, emails or machine paths.

## 2026-12-05 to 2026-12-06, agent (research phase)
- Discovery, Tier A deep dive, hands-on tests, provider survey, report. Work was interrupted twice by
  usage limits and resumed from notes.
- Added three repo notes, ran two TypeScript servers (portable Node), a `pandas_ta` accuracy check,
  and a GitHub code search (30 queries, 2,451 hits, 11 read). Detail: `research/mcp-ta-landscape/REPORT.md`.
- Cleanup done by the maintainer: search token deleted; 3.5 GB of search clones deleted.

## 2026-12-06, agent (analysis and repository setup)
- Checked contribute vs build. Findings: gaps are architectural; outside PRs rarely merge in the
  main candidates (sample of last 30 closed PRs per repo); free data is workable for US and NSE,
  thin elsewhere. Recorded in DECISIONS.md.
- Maintainer asked for an open-source repository. Created it locally: MIT licence, community files,
  `.agents/`, secrets handling, `.githooks/pre-commit`, research copied in (minus third-party clones,
  downloaded tools and virtual environments; `repos-manifest.csv` lists the clones by URL and commit).
- Not done: GitHub publication, branch protection, project board, final name.

## 2026-12-06, agent (name and trimming)
- Maintainer confirmed the name `mcp-ta-atlas` and clarified that only context needed for implementation
  should be published. Removed raw dumps, scripts, data and logs from the repository (they remain in the
  maintainer's local archive), removed the script bug form, fixed links, and rewrote the local commit.
- Still open: GitHub owner and visibility, commit identity, placeholders, publishing, `main` protection.

## 2026-12-06, agent (publication)
- Maintainer logged in to `gh` (device login) and chose public. Commit author set to the maintainer's GitHub
  no-reply address. Created `denny771/mcp-ta-atlas`, pushed `main`, applied the ruleset, labels, secret
  scanning and push protection, private vulnerability reporting. Verified direct push, force push and
  branch deletion are rejected. This update itself went through a pull request.
- Open: Projects board (needs `project` scope), Actions approval setting, optional `gh auth logout`.
- Roadmap added: milestones M0 to M4, issues #2 to #10 (starter research tasks, a spec task, the "start the
  server" decision, tracking issue #10 pinned), private Projects board #2 with all issues. Actions
  approval for outside contributors enabled.

## 2026-12-07, agent (history rewrite)
- Maintainer approved removing the AI co-author trailer from the first commit. Rewrote `main` (messages only,
  file contents identical), force-pushed with the ruleset briefly disabled, re-enabled and verified it.
  Merged PR #11 earlier the same session. Anyone with a clone made before this must re-clone or reset to `origin/main`.

## 2026-12-12, agent (Tier B re-check, language requirement)
- Issue #2: the "24 reviewed Tier B did not either" claim was wrong. rs-radar meets all four features narrowly; added
  `repos/tier-b-recheck.md`, corrected the report and three note lines. Checked in code, nothing run.
- Maintainer requires Go or Rust for the server (DECISIONS.md D8). Checked on GitHub: official Go SDK v1.9.1 and Rust SDK
  3.13.0; TA-Lib 0.8.4 lists native Go and Rust packages (not tested).

## 2026-12-12, agent (language)
- Maintainer chose Go (DECISIONS.md D8). PR #13 (Tier B re-check) merged earlier with their permission. Next: the
  server spec (issue #7), after checking Go data and calendar libraries. Building is still not approved.

## 2026-12-12, agent (Go library survey)
- PR #14 (Go choice) merged with the maintainer's permission. Surveyed Go libraries from GitHub only, nothing run:
  `research/mcp-ta-landscape/go-libraries.md`. Next: the server spec (issue #7).

- Maintainer chose to try a plain Go client for Yahoo before any browser imitation (DECISIONS.md D9).

## 2026-12-12, agent (server spec)
- PR #15 (Go library survey) merged with the maintainer's permission. Wrote the draft spec for issue #7:
  `docs/spec/server-spec.md`. Nothing built or run; open questions in its section 11.

## 2026-12-12, agent (pre-build checks)
- PR #16 (server spec) merged on the maintainer's go-ahead. Ran the checks that need no Go: Yahoo plain client (works
  with our own User-Agent, refuses Go's default), resampled vs Yahoo weekly/monthly (issue #6), BSE calendar vs NSE bars.
  Updated the spec. Scripts and price data stayed outside the repository.

## 2026-12-12, agent (Go checks)
- Maintainer asked for a security check and a stable version. Downloaded Go 1.27.5 (checksum verified) into the ignored
  local folder, fetched the two libraries, ran `govulncheck`, and checked Yahoo from Go, TA-Lib Go against Python and the
  SDK's schema handling. No server code. Check programs are kept in the maintainer's local archive (`_handson/go-check/`).

## 2026-12-12, agent (server, first version)
- Maintainer approved building (D12). Built the six tools of the spec in `cmd/` and `internal/`, with tests and a test workflow.
- Ran the built server over stdio against live Yahoo data. Daily SMA200, EMA50, RSI14 and ATR14 for AAPL, M&M.NS and TCS.NS
  matched Python TA-Lib to four decimals. US calendar matched every SPY trading day from 2000.
- Found: Yahoo gives no volume for NSE's opening bar at 1m, 5m, 1h; volume readings are refused there.
- Not observed: a forming bar with a live market (built on a Saturday). Covered by tests with a fixed clock only.

## 2026-12-13, agent (review fixes)
- Reviewed the first server version and fixed six findings: unfinished bars marked complete with `include_forming`; `as_of`
  checked against later rows; one broken row blocking a symbol; `NSE:X.B` becoming a US ticker; repeat fetches after a failure;
  unadjusted prices labelled adjusted.
- Left, minor: null volume becomes 0; the 15-minute delay also applies to US intraday; NSE-only bare tickers re-query the US.

## 2026-12-13, agent (minor review fixes)
- Fixed: a missing volume is now null, not 0, and volume indicators skip what depends on it; bare NSE-only tickers are
  remembered, only when the US certainly lacks the name. Open: the 15-minute delay for US intraday data.

## 2026-12-13, agent (code and security review fixes)
- Full review of `main` (docs/reviews/2026-12-13-code-review.md): nine of ten findings fixed; open: India special sessions.
- Security: the secrets hook is now installed as a copy. `core.hooksPath=.githooks` ran hooks of any checked-out branch,
  so anyone who set it should run `git config --unset core.hooksPath`.

## 2026-12-13, agent (get_levels, issue #29)
- Added `get_levels` (`internal/levels`, `internal/tools/levels.go`): `swings` (default) gives support and resistance from
  confirmed swing lows and highs; `classic` gives floor pivots from the last complete bar. Both name the method and read complete bars only.
- No lookahead is tested: a prefix of the bars gives exactly the swings confirmed inside it, and a swing low is absent with
  `as_of` on the day just before the bar that confirms it (`strength` bars after the low) and present on that day. Tested with
  made-up data only, not against live Yahoo.
- Levels sort by the size of their distance from the close (a swing low equal to the close comes first and survives `count`);
  `lookback` below `strength` + 1 is refused, since no swing could be found.
