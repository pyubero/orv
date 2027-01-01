# Decisions

2026-12-29 — orv tracks questions and approvals but does not enforce or check them (user's choice) — keeps it simple; an agent running as the user could bypass a local check anyway
2026-12-29 — one item type, the issue; tasks, bugs and features differ by label (user's choice) — one list and one set of commands
2026-12-29 — project state is local and stays out of Git, with export on demand (user's choice) — no noise in commits or pull requests; accepted limit: a fresh clone starts empty
2026-12-29 — Go, server-rendered HTML, hand-written CSS and very little JavaScript (user's choice) — one small binary and no frontend build step
2026-12-29 — the dashboard is pretty and lightweight, without animations (user's choice) — clarity over effects
2026-12-29 — skills and CLAUDE.md notes come just before release (user's choice) — they should describe commands that have settled
2026-12-29 — commits are linked by a `Refs: orv-N` line anywhere in the message and looked up in Git, not stored — links survive rebases; `#N` would clash with GitHub's own issue links; changed 2026-12-29 from Git trailers only, which miss squash merges and lines followed by a sign-off paragraph
2026-12-29 — "labels", not "tags" — "tag" already means a Git tag
2026-12-29 — no agent heartbeats — coding agents are sessions, not services; the last logged action is enough
2026-12-29 — no separate dependency-approval feature — it is an ordinary approval request
2026-12-29 — no MCP server or public HTTP API in 0.1 — any agent with a shell can use the CLI
2026-12-29 — state lives in `.orv/` in the project folder, not `.git/orv/` (user's choice) — visible and the same with or without Git; accepted limit: `git clean -fdx` deletes it, so the README warns to export first
2026-12-29 — one append-only JSON Lines log file, no database (user's choice) — no dependency, easy to inspect and export; SQLite is the fallback if locking or speed becomes a problem
2026-12-29 — 0.1 supports Linux only (user's choice) — other systems need their own testing, and Windows its own file locking
2026-12-29 — licence is GPL version 3 (user's choice)
2026-12-29 — Go standard library only for step 1 — nothing in it needs a dependency
2026-12-29 — without `ORV_AGENT` or a terminal, changes are recorded as `unknown-agent` — an agent that forgets to name itself must not be logged as the owner
2026-12-29 — closing an issue unblocks the ones waiting for it at once, and reopening it blocks them again (user's choice)
2026-12-29 — a parent issue can't be closed while it has open sub-issues; orv lists them (user's choice)
2026-12-29 — naming an unknown milestone on an issue creates it, with a note — planning stays quick, and a typing mistake is still visible
2026-12-29 — a milestone can't be closed while it has open issues — same rule as parent issues
2026-12-29 — a parent counts as waiting for its sub-issues when looking for loops — it can't close before them
2026-12-29 — starting a blocked issue by name is allowed; only `orv next` skips it — orv informs, it doesn't enforce
2026-12-29 — a parent is blocked until its sub-issues are closed, so `orv next` skips it (user's choice) — an agent couldn't close it anyway
2026-12-29 — `orv reopen` also releases a claimed issue (user's choice) — an agent that stops partway must not hold it forever
2026-12-29 — a question can be answered again; the latest answer counts and earlier ones stay in the history (user's choice)
2026-12-29 — agents can answer questions, and orv always shows who answered (user's choice) — orv records, it doesn't enforce
2026-12-29 — an issue can be closed with a question unanswered, with a note — same reason
2026-12-29 — `orv next` reminds agents of unfinished issues they hold, and `next` and `start` show an issue's answers — a new session must find answers without being told where to look
2026-12-29 — remote branches, tags and stashes aren't searched for commits — they can hold old copies of rebased commits; accepted limit: a commit that exists only on a remote branch doesn't show
2026-12-29 — `orv init` is refused in an extra worktree — the other worktrees couldn't see that project, and it would be lost with the worktree; changed 2026-12-29: allowed with a note if the repository is bare and so has no main checkout (user's choice)
2026-12-29 — the dashboard has a sidebar, coloured status badges, a board and side-by-side panels, still without animations (user's choice); changed 2026-12-29 from a plain text-first page, which was too simplistic
2026-12-29 — the dashboard has no password; it listens on 127.0.0.1 and refuses other host names — accepted limit: other users of the same computer can open it while it runs
2026-12-29 — agents' text is shown as plain text, not rendered Markdown — no dependency and nothing to exploit
2026-12-29 — dashboard changes are saved under the owner's Git name, even if an agent started the server — a person is using the browser
2026-12-29 — the edit form saves only the fields that were changed, and asks before replacing one that changed meanwhile — agents edit at the same time
2026-12-29 — an open page never refreshes over something being typed; it shows a notice instead
2026-12-29 — no "start" button in the dashboard — starting claims an issue for whoever does the work, and that's the agents
2026-12-29 — `orv import` refuses if there is already a project (user's choice) — merging histories would renumber issues that commits already mention
2026-12-29 — an export is the log itself, unchanged — one format, and nothing can get lost in translation
2026-12-29 — reports show people's and agents' text as written, with Markdown escaped — same rule as the dashboard
2026-12-29 — the board has no drag and drop — a status changes by claiming, releasing or closing, which should say who and why
2026-12-29 — a status is always written out, never shown by colour alone — readable for everyone
2026-12-29 — the trial runs on orv itself, with both agents in one folder and no extra worktrees or branches (user's choice) — simpler to run; accepted limit: the agents can get in each other's way
2026-12-29 — anyone can withdraw a question, and orv always shows who did (user's choice) — same rule as answering
2026-12-29 — a withdrawn question can still be answered, and then the answer counts; no separate restore command (user's choice) — the latest action counts, as with answering again
2026-12-29 — a question with an answer can't be withdrawn — it isn't waiting for anyone
2026-12-29 — live updates are tested in the installed Firefox, run headless with an empty profile and driven over its built-in Marionette protocol; the test is skipped where Firefox is missing (user's choice) — a real browser without a new dependency; accepted limit: only Firefox is covered
2026-12-29 — open issue pages notice new commits from the times of Git's own files, not by running Git; other pages ignore commits, as they show none — cheap enough to check twice a second; accepted limits: any moved branch refreshes issue pages, even if the commit is for another issue, and a repository created while the dashboard runs isn't watched until it restarts
2026-12-29 — `orv guide` holds the instructions for agents, and CLAUDE.md, AGENTS.md and the skills point to it — one source that always matches the installed version
2026-12-29 — `orv integrate` only adds: an existing note or skill is left as it is — those files belong to the user
2026-12-29 — release builds for Linux on x86-64 and arm64 (user's choice) — arm64 can't be tested on this machine
2026-12-29 — no PyPI package under the name `orv` — it is taken by a placeholder; npm, crates.io, Homebrew, Arch, AUR and Debian have none
2026-12-29 — the name stays orv, published at github.com/pyubero/orv (user's choice)
2026-12-29 — releases are built locally by `release.sh` and uploaded by hand — no build service to maintain; the same commit gives identical files, so anyone can check them
2026-12-29 — the code lives in `cmd/orv/`, not `src/` — the user wanted it out of the top folder; `go install` names the program after its folder, and Go can only embed the pages from below the code
2026-12-29 — in the dashboard only the option buttons pick by position, and typed text is never read as one; the terminal refuses a number that is one option's position and another's name — a wrong guess would record a decision nobody made
2026-12-29 — the dashboard releases or reopens an issue only if it is still held as the page showed; `orv reopen` doesn't check — a page can be older than the claim
2026-12-29 — exported and imported files follow the user's umask, and are written directly where hard links don't exist — private stays private, and USB sticks work; accepted limit: on such a drive a power cut can leave half a file
2026-12-29 — new labels can't contain a comma (user's choice) — the dashboard separates labels with commas and would split them; labels saved earlier still work and can be removed
2026-12-29 — agents are named after roles in a development team, from a list in `orv guide`; a second one at the same time is `developer-1`, and names are free again once they have no issue in progress (user's choice); changed 2026-12-29 from counting every name in the log, which would have grown forever — names like "agent-a" say nothing; it is advice, not enforced; no "owner", "manager" or "lead", which sound like someone who can approve; accepted limit: two unnamed agents that start at the same moment can pick the same name
2026-12-29 — agents and the owner hearing from each other goes into 0.1, before publishing (user's choice) — the log format doesn't change, so it could also have waited
2026-12-29 — after `orv note`, `orv close` and `orv ask --issue`, an agent that has started the issue is told what others added since its own last entry — worked out from the log, so nothing records what was read; accepted limits: an agent hears it only when it next runs one of these, and may see again an answer it got from `orv wait`
2026-12-29 — `orv close` closes the issue even if there is news, and then tells the agent (user's choice) — orv informs, it doesn't enforce
2026-12-30 — a new question shows on the desktop, in the terminal running `orv view` and in the dashboard (user's choice) — a browser tab out of sight isn't updated; it uses `notify-send`, run as a program, so there is no new Go dependency; accepted limits: nothing is announced while `orv view` isn't running; changed 2026-12-30: a project has only one dashboard at a time, so nothing is announced twice
2026-12-30 — agents that can are told to leave `orv wait` running in the background without a time limit, so that an answer wakes them (user's choice: work resumes by itself) — orv still doesn't start or restart agents, so an answer can't wake a closed session
2026-12-30 — the dashboard's looks are refined before 0.1, not redesigned (user's choice) — nearly everything was bold, boxed or badged, so nothing stood out
2026-12-30 — on the overview the four numbers are one slim band at the top, with the questions right below it (user's choice); changed 2026-12-30 from below the questions, after seeing it — a slim band doesn't push the questions down as the large tiles did
2026-12-30 — the sidebar starts with "orv - <project name>" (user's choice) — the name alone didn't say that it is the project being supervised
2026-12-30 — in the dashboard, bold is for headings and what needs the owner, and buttons filled with the accent colour only send a form; changed 2026-12-30 from teal, as each theme has its own accent — many system fonts have no weight between regular and bold, so "slightly bold" titles looked fully bold
2026-12-30 — a badge that only repeats the heading above it isn't shown — the heading already writes the status out; "Blocked" always shows
2026-12-30 — the dashboard words the history as sentences, while the terminal, reports and `--json` keep their exact text (held by `TestHistoryText`) — people read the dashboard, and agents and scripts read the rest; both start from `headline` in `commands.go`, so a new kind of entry shows in both
2026-12-30 — dates in the dashboard are short, like "30 Dec 00:12", and never "today" — an open page only refreshes when something changes, so "today" could be wrong the next morning
2026-12-30 — the pages' security policy also allows images from orv itself — for the browser tab's icon; nothing else uses it
2026-12-30 — the dashboard has four themes: Ink, softened from true black, is the default, and Ember, Tide (the earlier dark theme) and Light are one menu away (user's choice, from five mockups) — accepted limit: the page no longer follows the desktop's light or dark setting
2026-12-30 — the chosen theme is a cookie, not an entry in the log — it is one person's taste and not project history; cookies ignore the port, so it covers every project, and the server can send the right theme from the start; accepted limits: another browser starts with Ink, and switching needs JavaScript
2026-12-30 — `themes` in `web.go` and the colours in `style.css` must match, held by `TestThemeColours`, which also wants a contrast of at least 4.5 to 1 for text — four sets of colours are easy to break by hand
2026-12-30 — the README shows pictures of an invented project, taken by `docs/pictures.sh` — people see what orv does before they read about it, and anyone can take the pictures again when the dashboard changes; accepted limit: the README inside a download shows only their descriptions
2026-12-30 — `docs/FEATURES.md` lists every feature in one line, and the README only the highlights (user's choice) — `TestCommandListsAgree` fails if a command is missing; a feature that isn't a command has to be added by hand
2026-12-30 — no badges, quotes or user numbers in the README — there is nothing true to show yet
2026-12-30 — `release.sh` builds from any commit, tagged or not (user's choice) — so `dist/` can be built at any time; without a tag the version is the one Go makes from the commit, like v0.1.1-0.20261230001520-f5fdd8855db8, and the script still checks that the build matches it
2026-12-30 — `release.sh` asks before overwriting an existing `dist/`, and anything but yes stops it (user's choice) — rebuilding is routine now; it replaces only its own files, after the tests pass, so a failed build leaves none of the old ones
2026-12-30 — on the overview, recent activity comes last in the wide column, below the issues in progress and ready to start, and milestones stay on the right; without open milestones the panels take the full width (user's choice) — in the narrow column its lines wrapped and it ran far down beside empty space; accepted limit: in a window under 60rem, milestones come after recent activity
2026-12-30 — the dashboard has a "Graph" page that shows all issues, questions and milestones, with closed ones faded and tick boxes to hide parts (user's choice)
2026-12-30 — the graph is laid out by orv and sent as an SVG, without a library — no dependency and almost no JavaScript; accepted limits: no zoom, dragging or highlighting, and a page that grows with the project, about 26,000 pixels tall for 1,000 issues
2026-12-30 — in the graph, columns line up across milestones, so every arrow points right — accepted limit: a later milestone can have empty space on its left; hiding the milestones makes the graph compact
2026-12-30 — the graph leaves out a finished "waits for" that a longer chain already implies, but always draws one that still blocks — orv-6 alone waited for seven issues; the issue page lists them all
2026-12-30 — the graph's tick boxes are kept in the page's address, not in a cookie — like the board's filter, and opening the page from the menu always starts with everything
2026-12-30 — the README has three pictures: the social one at the top, the graph and a question (user's choice: five were too many, and the social one was missing) — the graph is on trial; if it isn't worth it, the board comes back
2026-12-30 — the dashboard's answer form has one text box: the note of a picked option, and otherwise the answer (user's choice) — with two boxes, an option with text in the wrong one was refused; accepted limits: an answer in one's own words has no separate note, and one written with an option still picked is saved as that option's note
2026-12-30 — "None of these" is the last choice in the answer form, to take back a picked option (user's choice) — browsers don't let anyone unselect a radio button; no clicking an option again to clear it, because that needs JavaScript and isn't how web forms work
2026-12-30 — a project has a level of proactiveness, low, medium or high, asked for in `orv init` and changed later with `orv config`, `orv proactive` or in the dashboard; medium is the default (user's choice) — how far agents go on by themselves is the owner's call; medium is what `orv guide` said before there were levels; changed 2026-12-31: `orv config` added
2026-12-30 — no level loosens approvals, new dependencies, costs, scope or taking over issues, and the owner's own instructions win over it — being proactive is about finishing work, not about deciding more
2026-12-30 — the level is an entry in the log, `project.edited` — exports carry it and the history shows who changed it; accepted limit: v0.1.1 and older can't open a project once its level was changed, though one chosen in `orv init` is fine. Not made compatible: the user's only other project with orv was updated instead (user's choice); changed 2026-12-31: the project's name and the dashboard setting are saved the same way, with the same limit
2026-12-30 — no Claude Code hook that keeps a session going until its issues are closed — orv would have to edit the user's `settings.json`; come back to it if the instructions aren't enough
2026-12-30 — in the dashboard, the level is a small menu beside the "Overview" heading, with the same option cards as the answer form — it is rarely changed, so it takes no room from the questions, and each level is explained before one is picked
2026-12-30 — agents open the dashboard for the user, with `orv view --background`, and tell them the address, unless the owner turns that off in `orv init` or `orv config` (user's choice) — opening a second terminal for it was annoying; changed 2026-12-31: it can be turned off
2026-12-30 — the browser opens only when the server starts, not in every session — otherwise each session adds a tab; the agent still gives the address
2026-12-30 — a project has one dashboard, held by a lock on `.orv/view`, which also says its process and address — a lock is released even after a crash, so nothing stale can block a new one; accepted limit: a second `orv view` for the same project shows the running one, whatever `--port` it asks for
2026-12-30 — a background dashboard runs until `orv view --stop`, a restart, or the project's folder is deleted — it has to outlive the agent's session to announce questions; accepted limit: after an update of orv, the old version goes on until it is stopped
2026-12-30 — agents run a command for it, and `orv start` doesn't open it by itself — scripts and tests that claim issues shouldn't open browsers
2026-12-30 — at medium an agent waits for an answer, and only at high does it work on another issue meanwhile and settle unclear points that are easy to undo, even if the issue says they aren't decided — tried with real Claude Code sessions: until the text said so, one at high still asked about them; changed 2026-12-31: from v0.3.0, agents at medium also settle choices that are easy to undo
2026-12-30 — `orv close` tells an agent, but not the owner, what its level says to do next — the guide is read once, and the level can change after that
2026-12-31 — `orv config` shows a project's name, level and dashboard setting, then asks about each, and Enter keeps a value (user's choice) — one place to review and change them; without a terminal it only shows them, so that an agent never hangs on a question
2026-12-31 — `orv config` saves once, after the last answer, and only what was changed in it — stopping halfway leaves everything as it was, and a change made meanwhile in the dashboard isn't overwritten
2026-12-31 — `orv proactive` stays beside `orv config` (user's choice) — it sets the level in one line, also from scripts
2026-12-31 — `orv init` asks the same three questions as `orv config`, and refuses before asking anything in a folder that already has orv (user's choice) — before, the answers were thrown away
2026-12-31 — changing a setting doesn't run `orv integrate` again — the note only sends agents to `orv guide`, which reads the settings each time, and `orv integrate` never changes what is there; `orv config` does say so if the note is missing
2026-12-31 — with the dashboard turned off, agents tell the user in the chat when a question is waiting — nothing else would show it; accepted limit: no desktop notices unless the owner runs `orv view`
2026-12-31 — no theme in `orv config` — it belongs to each browser, not to the project
2026-12-31 — v0.2.0 holds the levels, the background dashboard and `orv config` (user's choice) — its notes also list the changes of v0.1.1, which was tagged but not published, so people come to it from v0.1.0
2026-12-31 — v0.1.1 is never published (user's choice) — v0.2.0 includes all of it; its tag stays on this computer only
2026-12-31 — the ARM build is released without having been run, and testing it isn't pending work any more (user's choice) — the README and `docs/FEATURES.md` keep saying that it hasn't been run
2026-12-31 — `CHANGELOG.md` says what changed in each version (user's choice) — `release.sh` refuses to build a tagged version that has no section in it, so it can't fall behind
2026-12-31 — the published v0.2.0 stays as it is (user's choice) — accepted limits: the program in its files calls itself v0.2.1-0.20261231134255-927a4ba7624f, as they were built from an untagged commit, and the release page has no notes; `go install` gives v0.2.0, and `CHANGELOG.md` has the changes
2026-12-31 — v0.3.0 holds three things: agents go ahead on choices that are easy to undo and the owner reviews them later, changing an answer lists the finished work that may have relied on it, and an answer can become a rule for all agents (user's choice) — what matters waits, the rest goes ahead, and any decision can be revisited
2026-12-31 — going ahead without asking follows the project's level instead of getting a setting of its own: agents at medium and high do it, and at low they still ask (user's choice) — both are about how far agents go by themselves, and the owner now sees each choice and can change it; accepted limit: projects already at medium will be asked less once they use v0.3.0
2026-12-31 — after a changed answer, orv lists the work that may be affected and offers a follow-up issue, but reopens and reverts nothing (user's choice) — it knows the order and the links, not what the code relies on, and it never changes Git
2026-12-31 — a choice an agent makes itself is stored as a question that it answered, with a mark until someone else reviews it — `orv answer`, news for agents, reports and the graph work for it as they are; it never blocks, never sends a notice and doesn't count as an open question
2026-12-31 — `orv assume` needs the issue, two or more options, the choice and the reason, and refuses the owner; at low it works but tells the agent to ask next time — the owner reviews it later without other context, and a choice that was already made is better on record than lost
2026-12-31 — keeping or changing a choice needs someone other than the agent that made it — otherwise an agent could clear its own choices from the owner's list
2026-12-31 — "may have relied on it" means closed between the first answer and its latest change, on the question's issue or on one that waited for it, also through others or as its parent — the log can show that much; accepted limits: a question without an issue lists nothing, and a changed rule doesn't list the other issues that followed it
2026-12-31 — `orv recheck` finds the issue it made earlier by its title — no new field in the log; accepted limit: if that issue was renamed, a second one can be created
2026-12-31 — only the owner makes, changes and ends rules, and orv refuses it to a command with an agent's name — a rule steers every later agent; an agent that leaves its name out could get around this, as with approvals
2026-12-31 — making a rule is its own kind of log entry, which holds the answer — v0.2.0 opened a project with a mark added to an ordinary answer and showed no rule; this way it refuses the project instead
2026-12-31 — agents at work hear about rules when they start, note, ask, assume or close, on any issue — those are the moments they already read news about their issue, and nothing has to run in the background
2027-01-01 — v0.3.1 holds four things: issues can be put on hold, finished work waits on a list until the owner has looked at it, an answer that no agent waits for offers to release its issue, and a question's files open from the dashboard (user's choice) — the owner stays in control as agents go further by themselves
2027-01-01 — agents may put an issue on hold or lift the hold when the owner says so, and orv always shows who did (user's choice) — same rule as answering
2027-01-01 — the list of finished work to look at leaves out what was finished before v0.3.1 (user's choice) — otherwise every project starts with a pile of old issues
2027-01-01 — from a question, only web pages, images, PDFs, plain text and Markdown inside the project open; for anything else orv shows the path (user's choice) — agents write these files, and opening some kinds runs a program
2027-01-01 — "the owner does this" is a reason for a hold, not a state of its own — agents leave the issue alone in the same way, and the reason says why
2027-01-01 — putting an issue on hold gives up the claim on it — otherwise `orv next` would still skip it after the hold ends, as an agent that is long gone would have it
2027-01-01 — `orv start` refuses an issue on hold, although it allows a blocked one — the owner said not now, so going on starts with ending the hold, which the history shows
2027-01-01 — a hold also covers the sub-issues that nobody has started — their parent is blocked by them anyway, so a hold on it alone would change nothing; accepted limit: a sub-issue in progress goes on, and its agent isn't told
2027-01-01 — a hold is its own kind of log entry — v0.3.0 and older refuse a project that has had one, instead of offering the issue to agents
2027-01-01 — finished work and recorded answers are reviewed with the commands that were there, `orv keep`, `orv answer` and `orv reopen` — they mean the same for an agent's own choices, so there is nothing new to learn
2027-01-01 — an entry for an issue closed or a question answered by anyone but the owner carries a mark, and only marked ones are listed — so what older versions wrote isn't, without a date to compare with
2027-01-01 — every answer that an agent gives counts as recorded for the owner, also one that replaces the owner's own — orv can't tell a yes from the chat from one that an agent made up
2027-01-01 — accepting needs someone other than the agent that closed the issue or gave the answer — same rule as for an agent's own choices; accepted limit: another agent could do it, and the history shows who did
2027-01-01 — the overview shows the three newest finished issues in full and links to the rest, and `orv` lists up to eight titles without the reports — the last lines of a report often say what wasn't checked, so they aren't cut; agents read `orv` at the start of every session, so it stays short
2027-01-01 — `orv wait` locks a byte of `.orv/waiting`, and that is how orv knows whether an agent is there for an answer — the system ends the lock with the process, so nothing stale is left, and no heartbeats are needed; accepted limits: an agent between two waits with a time limit, or one that doesn't wait at all, looks gone, so orv also says when it last wrote something
2027-01-01 — releasing is a second button next to "Send answer", and `--release` in the terminal, instead of a tick box — it takes one step and can't be overlooked, and nothing is released unless it was meant
2027-01-01 — orv says that nobody waits only for a blocking question without an answer, on an issue in progress — after any other question, the agent is probably at work
2027-01-01 — "Send and release" is refused, without saving the answer, if an agent waits by then or somebody else has the issue — the page can be older than that
2027-01-01 — a question keeps its files as paths from the project's folder, and orv checks them twice: when the agent asks and again when you open one, each time after following links — a file can be swapped in between; accepted limit: not in the instant between the second check and the program opening it
2027-01-01 — files in the project's extra worktrees count as inside the project — agents often work in one, and their mockups are there
2027-01-01 — opening a file answers with an empty reply (204), so the browser stays on the page — a half-written answer isn't lost; Firefox ends the page's live connection then, so the page connects again after every form
