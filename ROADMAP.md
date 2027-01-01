# Roadmap

orv has to prove one thing first:

> Can AI agents carry a project forward on their own while one person supervises it properly through orv?

Version 0.1 is the smallest tool that can answer that. Steps are in order, and each is finished when its "Done when" is true. There are no dates.

**Versions 0.1 to 0.3 are released.** The first trial, on orv itself, went well: two agents closed four issues in ten minutes, asked the owner three questions, and a new session picked up an answer by itself. The instructions and skills for agents are done. Agents now hear what others add to their issue, and new questions reach the owner's desktop.

## Version 0.1

### 1. Issues

The core, usable from the terminal.

- `orv init`, and one append-only log file in `.orv/` that everything else reads from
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

- Find commits that mention an issue on a `Refs:` line, across all local branches
- One shared project across worktrees
- Milestones can name the Git tag they shipped as
- Everything still works in a folder without Git

**Done when:** commits made in two worktrees both show on their issue, and still do after a rebase.

### 4. Dashboard

- Pages for the overview, a board, issues, a single issue, questions, milestones and activity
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
- `orv guide`, which prints the instructions, and notes in `CLAUDE.md` and `AGENTS.md` that point to it
- Adding them is always your choice, and never overwrites what is already in those files
- Agents already at work are told what others added to their issue
- New questions show on the desktop and in the terminal running `orv view`, and an answer wakes an agent that waits in the background
- Linux binaries, checksums and install instructions

**Done when:** on a clean machine, a new user goes from installing orv to an agent closing its first issue using only the README.

## Version 0.3

Version 0.2 let you choose how far agents go on by themselves. Version 0.3 makes that safer: what matters waits for you, the rest goes ahead, and you can come back to any decision.

### 1. Go ahead, review later

For choices that are easy to undo, an agent doesn't have to stop.

- The agent records what it chose, what else was possible and why, on its issue, and carries on
- The overview lists the choices you haven't looked at yet, each with **Keep** and **Change**; both work from the terminal too
- An agent still at work on the issue hears about a change the way it hears about a changed answer
- Agents at medium and high do this; at low they still ask. Until now only agents at high did, and they left such choices in ordinary notes, where they are easy to miss
- Working on another issue while a question waits stays for high only
- At every level, approvals, new dependencies, costs and scope still wait for you

**Done when:** a real agent at medium makes such a choice, finishes its issue without waiting, and the choice waits on the overview; and after you change it, the new choice shows on the issue.

### 2. Change your mind safely

- When you change an answer, or a choice from step 1, orv lists the finished issues and commits that may have relied on it: later work on the same issue, and on the issues that waited for it
- It says "may have", because orv knows the order and the links, not what the code really uses
- It offers a follow-up issue with that list already filled in, and creates it only if you say so
- Nothing is reopened by itself, and orv still never changes your code or Git

**Done when:** changing an answer lists the finished issues that depended on it with their commits, leaves out unrelated ones, and one step creates the follow-up issue.

### 3. Turn an answer into a rule

- You can mark an answer as a rule for the whole project, when you give it or later
- `orv guide` shows the rules, so every agent that starts afterwards knows them, whatever its brand
- Changing the answer changes the rule, and you can end a rule; the history shows both
- Only you make rules. As with approvals, orv records them and doesn't enforce them
- Agents that are already at work are told about a new, changed or ended rule the next time they start an issue, write a note, ask something or close an issue

**Done when:** you mark an answer as a rule, and a new agent session follows it on another issue without asking again.

## Version 0.3.1

Version 0.3 let agents go further without you. Version 0.3.1 keeps you in control of that: agents leave alone what you put off, you can see what you haven't looked at yet, and your answers reach someone. Each step comes from using orv on real projects.

### 1. Put an issue on hold

"Not now" is written in an issue's text today, and `orv next` can't read it.

- You put an issue on hold with a reason, such as "not before the launch" or "I do this myself"
- `orv next` skips it and its sub-issues, `orv start` refuses them, and the terminal, the board and the graph show that it is on hold and why
- Issues that wait for it stay blocked
- You lift the hold when you're ready
- Agents may do both when you say so, for example in the chat, and the history shows who did it

**Done when:** an agent told to take the next issue skips one that is on hold, and gets it after you lift the hold.

### 2. Look at finished work

Agents can finish work faster than you can check it.

- The overview lists the issues that agents closed and you haven't looked at yet, with what they said they did, checked and didn't check
- Each has **Looks good** and **Send back**, which reopens it with your note; both work from the terminal too
- Answers and approvals that an agent recorded for you, such as a yes you gave in the chat, are listed as well, to confirm or change
- The list never holds up other work, and leaves out what was finished before this version

**Done when:** an issue closed by an agent stays on the list until you look at it, and one you send back is ready again with your note on it.

### 3. Make sure an answer restarts the work

An agent's session can end before you answer. Its issue then stays claimed, and `orv next` skips it.

- When you answer and no agent is waiting with `orv wait`, orv says so
- It offers to release the issue, so that the next agent takes it and finds your answer there
- Nothing is released by itself, and orv still doesn't start agents

**Done when:** an agent asks and its session ends, you answer and release the issue in one step, and a new agent with another name gets it from `orv next` and carries on.

### 4. Open what you're asked to approve

- An agent can name the files a question is about, such as a mockup or a document
- The question lists them, and the dashboard opens one with a click; the terminal shows the path
- Only files inside the project, and they open in your computer's own programs: the dashboard never serves them, so a page written by an agent can't act as you
- Only web pages, images, PDFs, plain text and Markdown open, because agents write these files and opening some kinds runs a program. For anything else, the question shows the path

**Done when:** you approve a mockup without looking for its file, and a file outside the project is refused.

## Maybe later

Ideas, not commitments. Each needs a reason from real use.

- macOS and Windows support
- An MCP server, for agents that can't run shell commands
- A documented HTTP API
- Finding stalled or contradictory work, with or without an AI model
- Importing issues from GitHub

## Not planned

- **Running or scheduling agents.** orv is where they coordinate, not what starts them.
- **Enforcing approvals.** orv records them. Blocking belongs in the agent's permissions or a sandbox.
- **Two-way sync with GitHub Issues.** It would bring accounts, network access and conflicts.
- **Accounts, hosting or telemetry.**
- **Percentage-complete estimates.** orv shows counts of real issues instead.
