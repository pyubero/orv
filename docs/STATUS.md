## Now
- Working on: orv-21, the v0.2.0 release, with the levels, the background dashboard and `orv config`. It is built from the tag `v0.2.0`, whose message holds the release notes, and only publishing is left
- Next step, in this order: `git push origin master v0.2.0`, then make a GitHub release from that tag with the three files in `dist/`, not marked as a pre-release because the README's links point to the latest full one. Don't move the tag or rebuild `dist/`
- After that: follow the README from the real links, compare the checksums with `dist/`, try `go install`, and close orv-21
- For the user to decide: whether v0.1.1 (orv-17) is still published. It is only a tag on this computer, its files are in `dist/v0.1.1/`, and the notes of v0.2.0 list its changes. If it is, publish it before v0.2.0, so that v0.2.0 stays the latest
- The user's computer runs 0350e45, the same code as v0.2.0, in `~/.local/bin` and `~/tools/orv`; the note and skills in `~/Projects/zzwift/web`, the only other project with orv, match it
- For the user, in the repository's settings on GitHub: upload `docs/images/social.png` as the social preview, and add topics
- Undecided: a GitHub workflow that runs the tests; a short animation for the README
- Blocked / unverified: the dashboard setting was tried with one Claude Code session each for on and off, both with Sonnet at medium; the dashboard was only looked at in Firefox, down to 500 pixels wide; answers were tried on Claude Code sessions kept open by a script, not in its own terminal window, and only with waits of seconds; the background dashboard was tried with a stand-in for the browser, not a real one; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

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
2026-12-30 — agents close their issues and go on as far as a level the owner chooses, and open the dashboard by themselves; tried with six real Claude Code sessions — 384dedf
2026-12-31 — `orv config` shows and changes a project's name, level and whether agents open the dashboard, and `orv init` asks the same — 583de6f
