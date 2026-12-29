## Now
- Working on: the dashboard's looks, which the user wants in 0.1. orv-10 is done: questions first, regular-weight lists, options as rows, no repeated badges. The user is asked to look at it before orv-11 starts
- Next step: orv-11, once the user says go: history in short sentences with the note in its own paragraph (`Summary` in `web.go`; `summary` and `describe` in `commands.go` must keep their exact output for the terminal, reports and `--json`, held by a test), shorter dates, panels as wide as their content, quieter closed issues, "Close" beside its milestone, and an icon for the browser tab
- After that: rehearse `release.sh` and the README's install steps again in a scratch clone with a scratch tag. Then the user publishes: create the GitHub repository, push `master`, tag `v0.1.0`, run `./release.sh`, push the tag, upload `dist/*` to a GitHub release, follow the README from the real links, and close orv-6
- Blocked / unverified: answers were tried on Claude Code sessions kept open by a script, not in its own terminal window, and only with waits of seconds; the GitHub repository doesn't exist, so the README's links don't work and `go install` is untried; the arm64 build has never been run; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

## Milestones
2026-12-29 — issues, milestones, claims, history and JSON output work from the terminal — 0e05ad3
2026-12-29 — questions, decisions and approvals can be asked, answered and waited for — ffa7544
2026-12-29 — commits show on their issue, worktrees share a project, milestones name their tag — 09fbe19
2026-12-29 — the dashboard shows the project, takes answers and edits, and updates by itself — 9e53ab6
2026-12-29 — reports, and moving a project between clones with export and import — 28b7524
2026-12-29 — first trial with real agents: withdrawing questions, `orv version`, commits refreshing open pages, and a browser test — 53c8f69
2026-12-29 — the 13 findings of the code audit are fixed, each with a check — 5245314
2026-12-29 — agents at work are told what others added to their issue, such as a changed answer — 79ac280
2026-12-30 — new questions show on the desktop and in the terminal, and an answer wakes an agent waiting in the background — 5598f81
