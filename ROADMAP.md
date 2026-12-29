# Roadmap

orv has to prove one thing first:

> Can AI agents carry a project forward on their own while one person supervises it properly through orv?

Version 0.1 is the smallest tool that can answer that. Steps are in order, and each is finished when its "Done when" is true. There are no dates.

**Current step:** design. No code yet.

## Version 0.1

### 1. Issues

The core, usable from the terminal.

- `orv init`, and the append-only log that everything else reads from
- Create, list, show, edit, start, note, close and reopen issues
- Labels, milestones, parent issues and "waits for" links, with loops refused
- `orv next`, and claiming an issue safely when several agents try at once
- `--json` output, and a recorded name for whoever made each change

**Done when:** 20 processes run `orv next --start` at the same moment on 20 ready issues and each gets a different one; and stopping orv in the middle of a write never loses an earlier entry.

### 2. Questions

The feature that makes orv more than a tracker.

- Ask a question, or request a decision or approval, with options, a recommendation and reasons
- Answer from the terminal
- `orv wait` for agents still running; answers shown on the issue for those that aren't
- Blocking questions mark their issue as blocked
- `orv` on its own starts with what needs you

**Done when:** an agent asks and stops, you answer, and a new agent session picks up the issue and finds the answer without being told where to look.

### 3. Git

- Find commits that mention an issue in a `Refs:` trailer, across all local branches
- One shared project across worktrees
- Milestones can name the Git tag they shipped as
- Everything still works in a folder without Git

**Done when:** commits made in two worktrees both show on their issue, and still do after a rebase.

### 4. Dashboard

- Pages for the overview, issues, a single issue, questions, milestones and activity
- Answer questions, and create and edit issues
- Summary first, with the detail one click away
- Updates by itself when something changes
- Light and dark themes, full keyboard use, readable on a phone-sized window
- Server-rendered HTML, one hand-written stylesheet, very little JavaScript, no animations and nothing loaded from the internet
- Listens on this machine only, refuses requests from other websites, and treats all text written by agents as untrusted

**Done when:** you can supervise a whole project without going back to the terminal, and a script pasted into an issue shows up as plain text.

### 5. Reports and moving a project

- `orv report`: a short Markdown summary or a detailed one, from the same log
- `orv export` and `orv import`

**Done when:** a project exported from one clone and imported into another shows the same issues, questions and history.

### 6. Trial

Use orv to supervise real work, with at least two agents running at once, and pasted instructions in place of a finished integration.

**Done when:** the question at the top has an honest answer, and whatever got in the way is fixed or listed here.

### 7. Agent integration and release

Left until just before release, so it describes commands that have stopped changing.

- A few skills, such as working on an issue, asking the owner well, and planning a milestone
- Notes for `CLAUDE.md`, and the same for `AGENTS.md`
- Adding them is always your choice, and never overwrites what is already in those files
- Binaries, checksums and install instructions

**Done when:** on a clean machine, a new user goes from installing orv to an agent closing its first issue using only the README.

## Maybe later

Ideas, not commitments. Each needs a reason from real use.

- An MCP server, for agents that can't run shell commands
- A documented HTTP API
- Desktop notifications when a question arrives
- Finding stalled or contradictory work, with or without an AI model
- Importing issues from GitHub

## Not planned

- **Running or scheduling agents.** orv is where they coordinate, not what starts them.
- **Enforcing approvals.** orv records them. Blocking belongs in the agent's permissions or a sandbox.
- **Two-way sync with GitHub Issues.** It would bring accounts, network access and conflicts.
- **Accounts, hosting or telemetry.**
- **Percentage-complete estimates.** orv shows counts of real issues instead.

## Open questions

To settle before step 1:

- **Where the state lives.** The plan is `.orv/` in the project folder, but `git clean -fdx` deletes it. Keeping it at `.git/orv/` in Git projects would avoid that and suit worktrees, at the cost of being less visible.
- **How the state is stored.** The proposal is one append-only JSON Lines file, read in full by each command, with no database. It needs no dependency and is easy to inspect and export. SQLite is the fallback if locking or speed turns out to be a problem.
- **Which systems 0.1 supports.** Linux and macOS are straightforward. Windows needs its own file locking and testing.
- **Licence.**
