## Now
- Working on: two last features for 0.1, chosen by the user. orv-8 is done: `orv note`, `orv close` and `orv ask` tell an agent what others added to its issue (`noteNews` in `commands.go`). orv-9 is next, then orv-6, the release
- Next step: orv-9, once the user says go. While `orv view` runs, show each new question once through `notify-send` and in its terminal (`cmdView` in `web.go`), and change the waiting advice in `cmd/orv/agent/guide.md` so that an answer wakes agents that wait in the background. Then add Milestones lines for orv-8 and orv-9
- After that: rehearse `release.sh` and the README's install steps again. Then the user publishes: create the GitHub repository, push `master`, tag `v0.1.0`, run `./release.sh`, push the tag, upload `dist/*` to a GitHub release, follow the README from the real links, and close orv-6
- Blocked / unverified: no real agent session has acted on the news from orv-8 yet; the GitHub repository doesn't exist, so the README's links don't work and `go install` is untried; the arm64 build has never been run; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

## Milestones
2026-12-29 — issues, milestones, claims, history and JSON output work from the terminal — 0e05ad3
2026-12-29 — questions, decisions and approvals can be asked, answered and waited for — ffa7544
2026-12-29 — commits show on their issue, worktrees share a project, milestones name their tag — 09fbe19
2026-12-29 — the dashboard shows the project, takes answers and edits, and updates by itself — 9e53ab6
2026-12-29 — reports, and moving a project between clones with export and import — 28b7524
2026-12-29 — first trial with real agents: withdrawing questions, `orv version`, commits refreshing open pages, and a browser test — 53c8f69
2026-12-29 — the 13 findings of the code audit are fixed, each with a check — 5245314
