# Secrets: how agents must handle tokens and keys

**Never ask a person to paste a token, key or password into the chat.** Chat transcripts are stored
and can be shared. Instead, use a git-ignored file that the person fills in themselves.

## The folder

`.secrets/` at the repository root holds secret files. It is listed in `.gitignore`, so git never
tracks it, and a pre-commit hook (`.githooks/pre-commit`) blocks any attempt to commit from it or to
commit token-shaped strings. The folder is created locally, on demand; it does not exist in a fresh clone.

## What an agent does when it needs a secret

1. Check whether the variable already exists: look in `.secrets/*.env` for the name (never print values).
2. If not, create `.secrets/<purpose>.env` from [templates/secrets.env.example](templates/secrets.env.example)
   with the variable names and **empty values**:
   ```
   # .secrets/github-search.env
   GH_TOKEN=
   ```
3. Tell the person, in the chat, only this:
   - the path of the file,
   - which variable to fill in,
   - what the token needs (for example "fine-grained, read-only, no permissions"),
   - where to create it, and what it is used for.
4. Wait for the person to say it is saved. Do not ask them to show you the value.
5. Load it **inside the process that needs it**, without echoing it:
   - PowerShell: `Get-Content .secrets\github-search.env | ForEach-Object { $k,$v = $_ -split '=',2; if ($k -and $v) { Set-Item "Env:$k" $v } }`
   - bash: `set -a; . .secrets/github-search.env; set +a`
6. Never print, log, commit, or copy the value into notes, issue text, or `.agents/` files.
7. When the work is done, tell the person they can delete the file and revoke the token. Revoking is
   their action: agents cannot and should not do it.

## Rules

- Prefer the narrowest token: fine-grained, read-only, shortest expiry, no scopes if possible.
- Never use a person's real production keys for testing. Use test keys or skip the step.
- Never pass secrets as command-line arguments or tool arguments (they end up in logs and history).
- If a secret does leak into a commit, treat it as compromised: the owner revokes it. Deleting the
  commit is not enough. Report it privately (see [../SECURITY.md](../SECURITY.md)).

## Where the template lives

[templates/secrets.env.example](templates/secrets.env.example) is committed. Real files in `.secrets/` are not.
