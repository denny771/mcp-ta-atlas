# Maintainer setup (one-time, done on GitHub)

Git itself cannot stop people writing to `main`. GitHub settings do. This file records the settings applied
to `denny771/mcp-ta-atlas` on publication and how to check or repeat them. Applying them needs the
maintainer's own `gh auth login`.

The repository is `denny771/mcp-ta-atlas`. This file records what was applied and how to repeat or check it.

## 1. Make `main` maintainer-only

Contributors work from forks, and a fork cannot push to the upstream `main` anyway. The ruleset
below also stops anyone with write access (including you, by accident) from pushing to `main`
directly or force-pushing.

Save as `ruleset-main.json`:

```json
{
  "name": "main: pull requests only, maintainer merges",
  "target": "branch",
  "enforcement": "active",
  "conditions": { "ref_name": { "include": ["~DEFAULT_BRANCH"], "exclude": [] } },
  "rules": [
    { "type": "deletion" },
    { "type": "non_fast_forward" },
    { "type": "required_linear_history" },
    {
      "type": "pull_request",
      "parameters": {
        "required_approving_review_count": 0,
        "dismiss_stale_reviews_on_push": true,
        "require_code_owner_review": false,
        "require_last_push_approval": false,
        "required_review_thread_resolution": true
      }
    }
  ],
  "bypass_actors": []
}
```

Apply it:

```powershell
gh auth login
gh api -X POST repos/denny771/mcp-ta-atlas/rulesets --input ruleset-main.json
```

How it works: every change to `main` must arrive in a pull request, and nobody can push to it directly or
force-push it. Only people with **Write** access can merge a pull request. Contributors work from forks and
have no Write access, so only the maintainer can merge. `CODEOWNERS` makes GitHub request your review on
every pull request. Code-owner approval is not *required*, because GitHub does not let you approve your own
pull request and that would lock you out of merging your own work. Do not give anyone Write access you do
not want to be able to merge.

Also set, under **Settings > General > Pull Requests**: allow squash merging only; automatically delete
head branches. Under **Settings > Actions > General**: require approval for workflows from outside
collaborators.

Check it works: in a throwaway clone, try `git push origin main`. It must be rejected.

## 2. Placeholders

Filled in on publication: `.github/CODEOWNERS` (`@denny771`) and the security link in
`.github/ISSUE_TEMPLATE/config.yml`. The `LICENSE` copyright line says "The mcp-ta-atlas contributors".

## 3. Turn on community features

```powershell
gh repo edit denny771/mcp-ta-atlas --enable-issues --enable-discussions --delete-branch-on-merge
```
Settings > Code security: enable **Private vulnerability reporting**, **Secret scanning** and
**Push protection**, and **Dependabot alerts**.

## 4. Labels

Create the starter labels from `.github/labels.yml`:

```powershell
# one label, repeat for each line of labels.yml
gh label create "needs-triage" --color ededed --description "Maintainer has not looked yet" --repo denny771/mcp-ta-atlas
```

## 5. Project board

Projects are created under your account or organisation, not in the repository files.

```powershell
gh auth refresh -s project
gh project create --owner denny771 --title "mcp-ta-atlas roadmap"
```
The board is public (read-only for visitors; only the maintainer has access to change it). It uses the
default Status columns (Todo / In Progress / Done).

**Who gets onto the board:** only issues labelled `task`, and only the maintainer can add labels (labelling
needs triage access). Contributors' issues stay off the board until you label them. To make that automatic,
once, in the GitHub UI: open the project > **Workflows** > **Auto-add to project** > repository
`denny771/mcp-ta-atlas`, filter `is:issue label:task`, enable it. This cannot be set through the API.
Until then, add items by hand: `gh project item-add 2 --owner denny771 --url <issue-url>`.

## 6. Publish (done on first release; kept for reference)

```powershell
gh repo create denny771/mcp-ta-atlas --public --source . --remote origin --push
```
Apply the ruleset (step 1) immediately after publishing.
