# Governance

## Roles

- **Maintainer** (currently one person; see [.github/CODEOWNERS](.github/CODEOWNERS)). The only
  person who can merge into `main`, create releases, change settings, and decide scope.
- **Contributors.** Anyone who opens an issue, comment or pull request. They have no write access
  to `main`.
- **Agents.** AI agents act on behalf of a human contributor or the maintainer and follow the same
  rules. They have no authority of their own.

## Decisions

The maintainer decides. Discussion happens in issues. If two reasonable options exist, the
maintainer picks one and records it in [.agents/DECISIONS.md](.agents/DECISIONS.md) with the reason,
so later contributors and agents do not re-argue it.

## How `main` is protected

`main` accepts changes only through pull requests that the maintainer merges. This is enforced by a
GitHub ruleset, not by trust. The settings are in [docs/MAINTAINER_SETUP.md](docs/MAINTAINER_SETUP.md).

## Adding maintainers

Not planned yet. If the project grows, a new maintainer is added by the current maintainer and this
file and CODEOWNERS are updated in the same pull request.

## No liability

Maintainers and contributors provide this project as is, free of charge, and accept no responsibility
for how anyone uses it. See [LICENSE](LICENSE) and [DISCLAIMER.md](DISCLAIMER.md).
