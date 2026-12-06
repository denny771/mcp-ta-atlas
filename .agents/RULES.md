# Rules for agents and contributors

1. **No secrets in chat, files or commits.** Follow [SECRETS.md](SECRETS.md). If you see one, stop and say so.
2. **Never push to `main`.** Work on a branch and open a pull request. Only the maintainer merges.
3. **Do not publish, star, fork, post or open issues or PRs on someone else's repository** unless the
   maintainer explicitly asks, in this session, for that specific action.
4. **Every claim needs a source.** Cite a URL or `repo@commit file:line`. Mark what you could not verify.
   Use the report's marks: verified in code, README only, absent, unknown. Unknown is never "has it".
5. **Date everything you check.** Repositories and providers change.
6. **Read before you run.** Before installing or running third-party code, read its setup scripts
   (`package.json` scripts, `setup.py`, post-install hooks). Use an isolated venv or temp folder.
7. **Never use the user's real API keys.** If a tool needs a key you do not have, skip it and note it.
8. **No personal data.** No emails, usernames, home-directory paths or device details in committed files.
9. **Do not commit large or third-party files.** No downloaded binaries, virtual environments, clones
   of other projects, or copied data you do not have the right to redistribute.
10. **Ask before irreversible or outward-facing actions** (publishing, deleting, sending, spending).
11. **Low-spec machines exist.** Run one heavy job at a time, and prefer shallow clones.
12. **No AI attribution.** Do not add `Co-Authored-By` trailers, "Generated with ..." lines or similar tool
    credits to commits, pull requests, issues or files. The maintainer decided this (DECISIONS D6).
13. **Merging needs the maintainer's explicit permission, each time.** Agents open pull requests; they merge one
    only after the maintainer says so in that session for that pull request.
14. **Leave the next agent a trail.** Update [STATE.md](STATE.md) and [LOG.md](LOG.md) before you stop.

Rule 3 describes how the research phase was run. The maintainer can lift it for a specific piece of
work; if they do, record that in [DECISIONS.md](DECISIONS.md).
