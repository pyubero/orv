## Now
- Working on: orv-17, the v0.1.1 release, with the Graph page and the fix for the answer form. It is built from the tag `v0.1.1`, and only publishing is left, which is the user's to do. The README's new opening, which compares orv to Git, came after the tag and stays out of v0.1.1 (user's choice), so don't move the tag or rebuild `dist/`
- Next step (user), in this order: `git push origin master v0.1.1` (on 2026-12-30 GitHub had `master` up to c507b1a, but not the tag), then make a GitHub release from that tag with the three files in `dist/`, not marked as a pre-release because the README's links point to the latest full one
- After that: follow the README from the real links, compare the checksums with `dist/`, try `go install`, and close orv-17
- For the user, in the repository's settings on GitHub: upload `docs/images/social.png` as the social preview (taken again on 2026-12-30, now with Graph in the left panel), and add topics
- Undecided: a GitHub workflow that runs the tests on a PC and on ARM; a short animation for the README
- Blocked / unverified: the ARM build has never been run; the dashboard was only looked at in Firefox, down to 500 pixels wide; answers were tried on Claude Code sessions kept open by a script, not in its own terminal window, and only with waits of seconds; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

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
2026-12-30 — 0.1 is published, and the README's install steps work from the real links — v0.1.0
2026-12-30 — the dashboard draws issues, questions and milestones as a graph, with what still blocks an issue in red — 39357a4
2026-12-30 — the README shows orv in three pictures, and `docs/FEATURES.md` lists every feature — 64ec325
