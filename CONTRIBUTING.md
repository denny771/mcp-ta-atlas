# Contributing

Thanks for helping. This project is research first, code later. Corrections, new evidence and
reproducible bug reports are as valuable as code.

## The rules in short

1. **Nobody pushes to `main`, except through a merge by the maintainer.** `main` is protected.
2. **Start with an issue.** Describe what you want to change before you spend time on it.
3. **Work on a fork** (or a branch if you have been given write access), then open a pull request.
4. **The maintainer reviews and merges.** Merging is the maintainer's decision alone.
5. **Every claim needs a source.** Say how you know. Mark what you could not verify.

## How to contribute

### 1. Open an issue
Use one of the forms under **Issues > New issue**:

| Form | Use it for |
|---|---|
| Research correction | A claim in the report or a repo note is wrong or outdated |
| New repo or data source | A server or provider that should be reviewed |
| Proposal | A new section, tool design idea, or the server itself |

Search existing issues first. One topic per issue.

### 2. Get agreement
The maintainer will label the issue (`accepted`, `needs-info`, `wontfix`). For small fixes such as
typos and broken links you can skip this and open the pull request directly.

### 3. Make the change
```powershell
git clone https://github.com/<your-account>/<repo>.git
cp .githooks/pre-commit .git/hooks/pre-commit   # enables the secrets check
git switch -c fix/short-description
```
If you ran `git config core.hooksPath .githooks` earlier, undo it with `git config --unset core.hooksPath` and copy the
hook as above: that setting runs the hooks of any branch you check out.

Branch names: `fix/...`, `docs/...`, `research/...`, `feat/...`.

### 4. Open a pull request
Fill in the template. Link the issue (`Closes #123`). Keep it focused: one topic per pull request.
Large files, downloaded binaries, virtual environments and third-party source code are not accepted.

### 5. Review
Expect questions. Push follow-up commits to the same branch. The maintainer merges when it is ready.

## Standards for research changes

- **Cite everything.** Link a URL, or give `repo@commit file:line`. Use the evidence marks from the
  report: verified in code, README only, absent, unknown. "Unknown" is never counted as "has it".
- **Date it.** Repositories and providers change. Say when you checked.
- **Reproducible.** If you ran something, add the script or the exact command and the output.
- **Counts must add up.** If you change a number, update every place it appears (report, matrix,
  notes) or say which you did not update.
- **No secrets, no personal data.** Never put API keys, tokens, emails or home-directory paths in a
  commit. See [.agents/SECRETS.md](.agents/SECRETS.md).
- **Respect third-party terms.** Do not paste large parts of other people's code or data. Short
  excerpts with a citation are fine.

## Working with AI agents

Agents are welcome contributors. They must read [AGENTS.md](AGENTS.md) first, keep
[.agents/STATE.md](.agents/STATE.md) up to date, and never ask for secrets in chat.
A human is responsible for every pull request an agent opens.

## Commit messages

Short imperative subject (about 70 characters), then a blank line and a reason if it is not obvious.
Example: `Fix MACD column order in momentum-mcp note`.

## Code of conduct and security

Participation is governed by the [Code of Conduct](CODE_OF_CONDUCT.md). Report security problems
privately as described in [SECURITY.md](SECURITY.md).

## Licensing of contributions

By contributing you agree that your contribution is released under the project's [MIT License](LICENSE),
and that you have the right to submit it. There is no separate contributor agreement.
