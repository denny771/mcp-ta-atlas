# .agents: shared memory for AI agents

This folder lets any agent (or human) pick up the project where the last one stopped, without
re-reading everything or asking the same questions again. It is committed to the repository, so it
must contain **no secrets and no personal data**.

| File | Purpose | Who updates it |
|---|---|---|
| [STATE.md](STATE.md) | Where the project stands now, what is pending, what is blocked, who decides | Every agent, before finishing |
| [LOG.md](LOG.md) | Append-only journal of sessions: what was done, what was learned | Every agent, once per session |
| [DECISIONS.md](DECISIONS.md) | Decisions made by the maintainer, with the reason, so they are not re-argued | Maintainer, or an agent recording an explicit decision |
| [RULES.md](RULES.md) | Hard rules for working here | Maintainer |
| [SECRETS.md](SECRETS.md) | How to handle tokens and keys without putting them in chat | Maintainer |
| [CONTEXT.md](CONTEXT.md) | Background an agent needs: goal, scope, terms, where things are | Anyone, when it changes |
| [templates/secrets.env.example](templates/secrets.env.example) | Template for the git-ignored `.secrets/` env files | Anyone |

## Start-of-session routine

1. Read `STATE.md`, then `RULES.md`, then skim the last entries of `LOG.md`.
2. Check `git status` and `git log -5` so you know what changed since `STATE.md` was written.
3. Pick work from "Pending" in `STATE.md`, or ask the maintainer.

## End-of-session routine

1. Update `STATE.md` (move finished items to Done, add new pending items, note blockers).
2. Append a dated entry to `LOG.md`. Keep it short and factual.
3. If the maintainer decided something, add it to `DECISIONS.md`.
4. Do not store secrets, emails, usernames or machine paths here.

## Keep it small

Agents load these files at the start of every session, so they cost context. Keep `STATE.md` under
about 150 lines. Move old detail into `LOG.md`, and prune `LOG.md` into a summary when it grows past
about 300 lines.
