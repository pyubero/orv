## Now
- Working on: orv-6, the 0.1 release. Everything before publishing is done: the audit fixes (orv-7), the rehearsal of `release.sh` and the install steps, and a new Claude Code session that closed an issue in another folder from the README's one sentence
- Layout: the program and its tests are in `cmd/orv/`, with the dashboard in `cmd/orv/web/` and the texts for agents in `cmd/orv/agent/`
- Next step: the user publishes: create the GitHub repository, push `master`, tag `v0.1.0`, run `./release.sh`, push the tag, upload `dist/*` to a GitHub release. Then follow the README's install steps from the real links, and close orv-6
- Blocked / unverified: the GitHub repository doesn't exist yet, so the README's links don't work; the arm64 build has never been run; `go install` can only be tried after publishing; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

## Milestones
2026-12-29 — issues, milestones, claims, history and JSON output work from the terminal — 0e05ad3
2026-12-29 — questions, decisions and approvals can be asked, answered and waited for — ffa7544
2026-12-29 — commits show on their issue, worktrees share a project, milestones name their tag — 09fbe19
2026-12-29 — the dashboard shows the project, takes answers and edits, and updates by itself — 9e53ab6
2026-12-29 — reports, and moving a project between clones with export and import — 28b7524
2026-12-29 — first trial with real agents: withdrawing questions, `orv version`, commits refreshing open pages, and a browser test — 53c8f69
2026-12-29 — the 13 findings of the code audit are fixed, each with a check — 5245314
