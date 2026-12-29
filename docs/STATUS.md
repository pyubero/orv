## Now
- Working on: orv-6, the 0.1 release. The rehearsal of 2026-12-30 passed, and only publishing is left, which is the user's to do
- Next step (user), in this order: `git push origin master`, `git tag v0.1.0`, `./release.sh`, `git push origin v0.1.0`, then make a GitHub release from that tag with the three files in `dist/`, not marked as a pre-release because the README's links skip those. A pushed tag is final: Go's public mirror keeps the first version it sees
- After that: follow the README from the real links, close the milestone with `orv milestone close v0.1 --tag v0.1.0`, and close orv-6 before it
- Blocked / unverified: the README's download links give 404 until the release exists; the arm64 build has never been run; the dashboard was only looked at in Firefox, down to 500 pixels wide; answers were tried on Claude Code sessions kept open by a script, not in its own terminal window, and only with waits of seconds; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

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
2026-12-30 — the dashboard is calmer: what needs the owner stands out, history reads as sentences, and pages fit their content — d54b42e
2026-12-30 — the dashboard has four themes to switch between, with a softer Ink as the default — e61c799
