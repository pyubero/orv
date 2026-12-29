## Now
- Working on: orv-6, the 0.1 release. The 13 findings of the code audit (orv-7) are fixed. `release.sh` and the README's install steps are ready and rehearsed in scratch clones
- Layout: the program and its tests are in `cmd/orv/`, with the dashboard in `cmd/orv/web/` and the texts for agents in `cmd/orv/agent/`
- Next step: a new agent session uses only the README's short instruction to close an issue in another folder, with a fresh build, because `~/tools/orv/orv` predates the audit fixes. Then the user publishes: push `master`, tag `v0.1.0`, run `./release.sh`, push the tag, upload `dist/*` to a GitHub release
- Blocked / unverified: the GitHub repository doesn't exist yet, so the README's links don't work; the arm64 build has never been run; `go install` can only be tried after publishing; no agent has used `orv guide` or the skills yet; Chrome, screen readers, power loss and exporting to a real USB stick untested

## Milestones
2026-12-29 — issues, milestones, claims, history and JSON output work from the terminal — 0e05ad3
2026-12-29 — questions, decisions and approvals can be asked, answered and waited for — ffa7544
2026-12-29 — commits show on their issue, worktrees share a project, milestones name their tag — 09fbe19
2026-12-29 — the dashboard shows the project, takes answers and edits, and updates by itself — 9e53ab6
2026-12-29 — reports, and moving a project between clones with export and import — 28b7524
2026-12-29 — first trial with real agents: withdrawing questions, `orv version`, commits refreshing open pages, and a browser test — 53c8f69
2026-12-29 — the 13 findings of the code audit are fixed, each with a check — 5245314
