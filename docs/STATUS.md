## Now
- Working on: v0.3.1, planned in `ROADMAP.md` under "Version 0.3.1". All four steps are done: holds, the review of finished work, releasing an issue with an answer that nobody waits for, and opening a question's files. v0.3.0 is published; nothing since then is pushed
- Next step: once the user agrees, prepare the release: run `docs/pictures.sh`, which has a new line that hasn't been run, and look at the pictures; set the date of v0.3.1 in `CHANGELOG.md`; then follow the steps in `release.sh`
- Tags: push them by name and never with `--tags`. `v0.1.1` is an unpublished tag on this computer. GitHub's `v0.2.0` is on 927a4ba, and the one here on 34afb77, with the same code; don't move or push either. `v0.3.0` is on ce88fe7 in both places
- The user's computer runs the published v0.3.0, in `~/.local/bin` and `~/tools/orv`, where `orv.0350e45` is the version before it. In `~/Projects/zzwift/web`, the only other project with orv, the `orv-ask` skill is still the older one, which works
- For the user, in the repository's settings on GitHub: upload `docs/images/social.png` as the social preview, and add topics
- Undecided: a GitHub workflow that runs the tests; a short animation for the README
- Blocked / unverified: right after publishing, `go install …@latest` still gave v0.2.0, as Go's list of versions lags behind, while `@v0.3.0` worked: awaiting retest; `orv assume` was tried with one Claude Code session per level, and a rule with one, all with Sonnet at medium; no real agent has heard of a new rule while at work; holds were tried with two Claude Code sessions, one that put an issue on hold when told "not now" and one that ended it, both with Sonnet at medium; reviewing was tried with one such session, which followed the note on an issue that was sent back and recorded an answer from the chat; releasing with an answer was tried with two, one that asked and was closed, and one that took the issue over; a session that crashes may leave its `orv wait` running, and orv then thinks that an agent is there (suspected); opening a question's file was tried with one session that asked for approval of a mockup, and with a stand-in for `xdg-open`, not with the real programs; the dashboard setting was tried with one Claude Code session each for on and off, both with Sonnet at medium; the dashboard was only looked at in Firefox, down to 500 pixels wide; answers were tried on Claude Code sessions kept open by a script, not in its own terminal window, and only with waits of seconds; the background dashboard was tried with a stand-in for the browser, not a real one; agents other than Claude Code, and the `orv-ask` and `orv-plan` skills, are untried; Chrome, screen readers, power loss and exporting to a real USB stick untested

## Milestones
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
2026-12-31 — v0.3.0 is published, and the README's download steps work from the real links — v0.3.0
2027-01-01 — you can put an issue on hold, and agents leave it alone until the hold ends; two real Claude Code sessions used it as told — aa5018d
2027-01-01 — finished work and answers that agents recorded are listed until the owner has reviewed them; a real session followed the note on an issue sent back — b4b11c1
2027-01-01 — when nobody waits for an answer, orv says so and releases the issue in the same step; a second real session took over from one that had ended — c21fdab
2027-01-01 — a question can name files, and its page opens them with a click; a real session got its mockup approved that way — bebaeb9
