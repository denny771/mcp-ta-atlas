# Decisions

Recorded by the maintainer or by an agent acting on an explicit maintainer decision. Newest at the bottom.
Do not re-argue these without new evidence.

## D1: Build or contribute? (2026-12-06)
Build a small new core server, and send small, well-evidenced bug fixes upstream. Reasons: the gaps
(closed-bar status, calendar, provider fallbacks, local resampling, confluence) are architectural and
would touch every tool of an existing repo; outside pull requests rarely merge in the main candidate
repos; but small bug fixes are cheap and useful. Risks: free data may stop being free; only US and
NSE have a credible free fallback chain. Details in `research/mcp-ta-landscape/REPORT.md` and the chat
summary in LOG.md. Status: the maintainer chose to start by publishing the research as an open repo.

## D2: Licence is MIT (2026-12-06)
The maintainer asked for "anyone may use, modify, fork, sell; maintainers and community accept no
liability". MIT's text does this and is widely recognised. `DISCLAIMER.md` restates it in plain words.

## D3: `main` is maintainer-only (2026-12-06)
Contributors use issues and pull requests from forks. Only the maintainer merges. Enforced by a GitHub
ruleset (`docs/MAINTAINER_SETUP.md`), not by convention. Applied 2026-12-06 (ruleset id 28863168): PR
required, no direct push, no force push, no deletion, linear history, squash merge only. Tested: a direct
push, a force push and a branch delete were all rejected. Code-owner approval is not required, because
GitHub does not let you approve your own pull request and that would block the maintainer.

## D4: Publish context, not working files (2026-12-06)
The maintainer clarified that "research" means the context needed for implementation, such as the
reports, not every file. Published: report, matrices, per-repo notes, findings and provider/library notes,
accuracy table, candidate list, clone manifest. Not published: scripts, raw dumps, logs, scraped pages,
price data, clones of other projects, downloaded tools, virtual environments. Reasons: relevance, size,
third-party licences and data terms. `repos-manifest.csv` records each clone's URL and commit.
This replaces an earlier, wider first commit (never pushed).

## D5: Repository name is `mcp-ta-atlas` (2026-12-06)
Chosen by the maintainer from the agent's recommendation. Alternatives considered: `open-ta-mcp`,
`mtf-mcp`, `chartwise-mcp`. Reason: describes a map of the MCP TA landscape and does not box in the
future server. Published as `denny771/mcp-ta-atlas`, public.

## D6: No AI attribution; merges need explicit permission (2026-12-06)
The maintainer does not want `Co-Authored-By: Claude` trailers or "Generated with Claude Code" lines in
commits, pull requests or issues. Agents must not add them, whatever their default settings say. The first
commit on `main` was published with such a trailer before this decision. On 2026-12-07 the maintainer approved
rewriting it: the `main` ruleset was disabled for one force-push and re-enabled straight away (verified active,
direct pushes rejected). `main` now has no trailer; commit hashes changed (095b245 became 2ff1e62), and the
two merge commits lost their GitHub "Verified" badge. The old commit is still reachable by hash through the
read-only pull request refs (`refs/pull/1/head`, `refs/pull/11/head`); only GitHub Support can purge it.
Agents may merge a pull request only when the maintainer explicitly says to, for that pull request.

## D7: Project board visibility (2026-12-06)
The roadmap board is public so contributors can follow it. Visitors can view it but not change it: only
the maintainer has access to edit. Only issues labelled `task` go on it; only the maintainer can add labels. Contributors take part through issues and comments. Deleting issues is
restricted to repository admins by GitHub, which is the maintainer only.

## D8: The server is to be written in Go (2026-12-12)
The maintainer required Go or Rust because the server should be very fast, then chose **Go**. This replaces the
report's Python recommendation (section 8), which did not evaluate either. Reasons given by the agent: simple concurrent
fetching, a single binary, an expected lighter compile than Rust on a low-spec machine (not measured), an official MCP
SDK for Go, and TA-Lib listing a native Go package (new, not tested). Not yet surveyed: Go clients for Yahoo data and
Go exchange calendars. This is not a go-ahead to build (D1 and issue #8 still apply).
Note for whoever designs it: the report found that observed latency was dominated by data fetching, so caching and
concurrent fetches will matter more for speed than the language. It did not benchmark languages.

## D9: Yahoo access starts with a plain client (2026-12-12)
The server first tries to read Yahoo with a plain Go client that does not pretend to be a browser. Browser TLS
imitation (as in `go-yfinance`, and by default in Python `yfinance`) is considered only if Yahoo refuses the plain
client, and needs the maintainer's approval then. Whether the plain client works has **not been tested**; testing it
needs Go installed, which also needs the maintainer's approval. Yahoo's terms still apply either way.

## D10: First version of the server (2026-12-12)
The maintainer accepted the suggestions for the spec's open questions (`docs/spec/server-spec.md` section 11): six tools,
`as_of` with current adjustment factors, NSE on the BSE calendar until checked, no keyed fallback, and the confluence
rules as an untested starting point. This does not by itself approve building (D1, issue #8).

## D11: Versions (2026-12-12)
The maintainer asked for a security check and then a stable, suitable version. Chosen: Go 1.27.5, MCP Go SDK v1.9.1,
`ta-lib.github.io/go` v0.8.4, `golang.org/x/sys` v0.44.0 or later (v0.41.0 has GO-2026-5024). Run `govulncheck` again before
each release. Go is unpacked in the maintainer's ignored local folder, not installed system-wide. Details:
`research/mcp-ta-landscape/go-checks.md`.

## D12: Building the server is approved (2026-12-12)
The maintainer approved building the first version (issue #8), lifting the research-only rule in D1 for the server.
Scope: `docs/spec/server-spec.md` and D10. Merging still needs the maintainer's permission each time.
