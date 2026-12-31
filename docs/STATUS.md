## Now
- Working on: orv-20, `orv config`. Steps 1 and 2 of 5 are done: a `project.edited` entry can carry the name, the level and `auto_view`, and `orv guide` has two versions of its dashboard section in `cmd/orv/agent/dashboard/`. Nothing can change the name or `auto_view` yet
- Next step: step 3, `cmdConfig` in `cmd/orv/agents.go`, sharing its questions with `cmdInit`, which should refuse a folder that already has orv before it asks anything. Then tests in a real terminal, two Claude Code sessions, and the docs (README, FEATURES, DECISIONS)
- Also finished, but not pushed or released: orv-18 (levels) and orv-19 (background dashboard). The user's computer runs 344b83d, in `~/.local/bin` and `~/tools/orv` (v0.1.1 is kept there as `orv.v0.1.1`); it can't open a project once its name or `auto_view` was changed alone, so ask to install the new build after orv-20, and to update the note and skills in `~/Projects/zzwift/web`
- Later: once v0.1.1 is published, decide with the user on a release with all three, for example v0.2.0. Its notes must say that v0.1.1 and older can't open a project once its level was changed
- For the user, to finish orv-17 (v0.1.1): `git push origin v0.1.1` and nothing more, because GitHub already has `master` up to 959b503 and later commits describe commands that v0.1.1 lacks. Then make a GitHub release from that tag with the three files in `dist/`, not marked as a pre-release. Don't move the tag or rebuild `dist/`
- After that: follow the README from the real links, compare the checksums with `dist/`, try `go install`, and close orv-17
- For the user, in the repository's settings on GitHub: upload `docs/images/social.png` as the social preview, and add topics
- Undecided: a GitHub workflow that runs the tests on a PC and on ARM; a short animation for the README
- Blocked / unverified: the ARM build has never been run; the dashboard was only looked at in Firefox, down to 500 pixels wide; answers were tried on Claude Code sessions kept open by a script, not in its own terminal window, and only with waits of seconds; the background dashboard was tried with a stand-in for the browser, not a real one; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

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
