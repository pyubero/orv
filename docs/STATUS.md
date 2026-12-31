## Now
- Working on: publishing v0.3.0. It is tagged on this computer and built in `dist/`, but not pushed; v0.2.0 is the latest on GitHub, and its files are kept in `dist/v0.2.0/`
- Next step, for the user, as this computer has no GitHub login: `git push origin master v0.3.0`, then create the v0.3.0 release on that tag, with its section of `CHANGELOG.md` as the notes and the three files in `dist/`. Then try the README's install steps from the real links, and add the milestone line here
- Tags: push them by name and never with `--tags`. GitHub's `v0.2.0` is on 927a4ba, and the one on this computer on 34afb77, with the same code; don't move or push either. `v0.1.1` is an unpublished tag on this computer
- The user's computer runs v0.3.0 from `dist/`, in `~/.local/bin` and `~/tools/orv`, where `orv.0350e45` is the version before it. In `~/Projects/zzwift/web`, the only other project with orv, the `orv-ask` skill is still the older one, which works
- For the user, in the repository's settings on GitHub: upload `docs/images/social.png` as the social preview, and add topics
- Undecided: a GitHub workflow that runs the tests; a short animation for the README
- Blocked / unverified: `orv assume` was tried with one Claude Code session per level, and a rule with one, all with Sonnet at medium; no real agent has heard of a new rule while at work; the dashboard setting was tried with one Claude Code session each for on and off, both with Sonnet at medium; the dashboard was only looked at in Firefox, down to 500 pixels wide; answers were tried on Claude Code sessions kept open by a script, not in its own terminal window, and only with waits of seconds; the background dashboard was tried with a stand-in for the browser, not a real one; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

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
2026-12-31 — v0.2.0 is published, and the README's install steps and `go install` work from the real links — v0.2.0
2026-12-31 — agents at medium and high go ahead on choices that are easy to undo, and the owner keeps or changes them later; tried with three real Claude Code sessions — 531acaa
2026-12-31 — changing an answer lists the finished issues and commits that may have relied on it, and one step creates an issue for checking them — eac95e2
2026-12-31 — an answer can become a rule that `orv guide` shows to every agent; a real session followed one without asking — 43e9dcd
