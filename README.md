# orv

**Local-first supervision for projects built by AI agents.**

Agents do the work. orv keeps track of the issues, records what happened, and brings you the questions that need a person. You decide.

If you know Git, orv will feel familiar: run `orv init` in a project, and it keeps that project's issues, decisions and history in a `.orv/` folder, much as Git uses `.git/`. It's also a great companion to Git: Git records what changed in the code; orv records what's left to do, who's on it, and what you decided.

![orv: local-first supervision for projects built by AI agents. Beside it, the dashboard of a project called recipe-box, where two questions wait for the owner above the issues in progress](docs/images/social.png)

*A sample project. Two agents can't go on until you decide, so their questions come first.*

> **Status: early.** orv works and is used to build itself, but few people have tried it. It runs on Linux. The ARM build hasn't been run yet, only built.

## How it works

**1. Agents pick up issues.** Each one claims the next issue that is ready, so two of them don't start the same one. An issue that waits for another one, or for your answer, shows as blocked: in the graph, a red arrow leads to it from whatever holds it up.

<img src="docs/images/graph.png" width="824" alt="The graph of a project's issues and questions. Red arrows lead from two unanswered questions to the issues they block, and from those to an issue that waits for both. Finished work is faded">

**2. They ask when a decision is yours.** A question comes with its background, the options and the agent's own pick. Answer in the browser or the terminal, and an agent that is waiting carries on by itself.

<img src="docs/images/question.png" width="620" alt="A question about which units a recipe should start with, with three options. The first one, metric, is recommended and selected">

For a small choice that is easy to undo, an agent doesn't stop: it goes ahead, and you keep or change what it chose when it suits you.

**3. Everything stays on record.** An issue keeps its questions, your answers, the commits that mention it, and who did what and when.

orv works with any agent that can run a shell command. It isn't an agent, doesn't run agents, and doesn't need an AI model.

## Highlights

- **Questions first:** what needs you is at the top, and new questions also reach your desktop.
- **Agents that wait and carry on:** your answer lets a waiting agent continue. If you change it later, the agent hears that the next time it reports.
- **Small choices don't hold work up:** agents go ahead when a choice is easy to undo, and list it for you to review.
- **No double work:** an issue belongs to whoever claimed it, also across Git worktrees.
- **A full history:** every change is logged with who made it and when, and never rewritten.
- **Commits beside the work:** orv finds them in Git by the issue they mention.
- **On your machine only:** one program and one plain text file. No account, no cloud, no telemetry.
- **Made for scripts too:** commands that show something can print JSON, and reports are Markdown.

**[See all features](https://github.com/pyubero/orv/blob/master/docs/FEATURES.md)**, or [what changed in each version](https://github.com/pyubero/orv/blob/master/CHANGELOG.md).

## Why not GitHub Issues or a TODO file?

**GitHub Issues** is made for people who work together online. orv is for one person with several agents on one machine: there is nothing to sign in to, agents claim work without getting in each other's way, and a question can hold an issue up until you answer. If you need teammates, or access from anywhere, GitHub Issues is the better choice. orv doesn't sync with it.

**A TODO file** is simpler, and often enough for one agent and a short list. It can't tell you who is working on what, stop two agents from taking the same task, or let a waiting agent know that you've answered.

## Install

orv is one file with nothing else to install. This is for a regular PC; on ARM, write `arm64` instead of `amd64`.

```bash
curl -fLO https://github.com/pyubero/orv/releases/latest/download/orv-linux-amd64.tar.gz
curl -fLO https://github.com/pyubero/orv/releases/latest/download/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
mkdir -p ~/.local/bin
tar -xzf orv-linux-amd64.tar.gz -C ~/.local/bin orv
orv version
```

The third command should answer `OK`. If the last one says `command not found`, add `export PATH="$HOME/.local/bin:$PATH"` to your `~/.bashrc` and open a new terminal.

With Go installed, `go install github.com/pyubero/orv/cmd/orv@latest` works too.

## Start using it

```bash
cd my-app
orv init                 # set up orv in this folder; it asks three short questions
orv integrate claude     # tell Claude Code about it, or: orv integrate agents
orv new "Something small that needs doing"
```

Then start an agent in the same folder and tell it: "You are the developer. Work through the open orv issues." It opens the dashboard in your browser, claims the issue, asks you when it needs a decision, and closes the issue when it's done. To open the dashboard yourself, run `orv view`.

## Quick look

Everything works from the terminal too. Set up a project, as you would with `git init`:

```console
$ cd my-app
$ orv init
```

Plan some work:

```console
$ orv new "Store user accounts" --label backend --milestone v0.1
Note: created milestone v0.1
orv-1  Store user accounts  [backend]

$ orv new "Login screen" --label frontend --milestone v0.1 --after orv-1
orv-2  Login screen  [frontend]  (blocked by orv-1)
```

An agent takes the next issue and gets stuck on a decision:

```console
$ export ORV_AGENT=developer
$ orv next --start
orv-1  Store user accounts

$ orv ask "Which database should we use?" --issue orv-1 --kind decision --blocking \
    --option "SQLite: no server to run" \
    --option "PostgreSQL: better for many writers" \
    --recommend 1 --why "The spec doesn't name one, and this runs on one machine"
q-1  waiting for an answer

$ orv wait q-1
```

You see it in the terminal or the dashboard, and answer:

```console
$ orv
1 question needs you
  q-1  Which database should we use?  (developer, decision, blocks orv-1)

my-app: 0 of 2 issues closed

In progress
  orv-1  Store user accounts  [backend]  (in progress: developer, blocked by q-1)

$ orv answer q-1 1 --note "Revisit if we ever need a second server"
q-1  Which database should we use?  (developer, decision, on orv-1)
  Answer: SQLite: no server to run  (by you)
  Note: Revisit if we ever need a second server
```

`orv wait` returns your answer and the agent carries on. If its session has already ended, the next agent to start or open `orv-1` sees the answer there. `orv show q-1` has the full background and options.

If no agent is waiting any more when you answer, orv says so and tells you who has the issue. `orv answer q-1 1 --release` answers and lets the next agent take the issue, in one step.

## Concepts

### Issues

Everything to be done is an issue: a task, a bug, a feature. Labels tell them apart.

- An issue is **open**, **in progress** or **closed**.
- It can have labels, a milestone, a parent issue, and other issues it has to wait for.
- "Blocked" is worked out, never set by hand: an issue is blocked while an issue it waits for or one of its sub-issues is still open, or while a blocking question still waits for an answer.
- An issue can't be closed while it has open sub-issues.
- Starting an issue claims it. Anyone else who tries is told who has it, and can take it over explicitly. Reopening an issue in progress gives up the claim, so `orv next` offers it again.
- You can put an issue **on hold**, with a reason, for work that has to wait or that you want to do yourself. `orv next` then skips it and `orv start` refuses it, until you end the hold. Its sub-issues can't be started either. Agents can do this for you when you tell them so, and the history shows who did.

```console
$ orv hold orv-2 --why "not before the designs are ready"
orv-2  Login screen  [frontend]  (on hold: not before the designs are ready)
$ orv hold orv-2 --end
orv-2  Login screen  [frontend]
```

### Milestones

A milestone groups issues towards a goal, such as a release. orv shows how many of its issues are closed, not an estimated percentage. Naming a new milestone on an issue creates it, and it can't be closed while it has open issues. When you close it, you can name the Git tag it shipped as: `orv milestone close v0.1 --tag v0.1.0`.

### Questions

When an agent shouldn't decide alone, it asks. There are three kinds:

- **Question**: something is unclear and the agent needs information.
- **Decision**: there are several ways forward and you pick one.
- **Approval**: the agent wants to do something and is asking first, such as adding a dependency.

A question can carry the options considered, the agent's recommendation and its reasons, and it says whether work can go on in the meantime. It can also name files to look at, such as a mockup to approve: the question's page opens them with a click, and the terminal shows their paths. You can answer with an option's number, its name or your own words, and answer again if you change your mind: the latest answer counts, and earlier ones stay in the history. An agent already working on the issue hears about a changed answer, or a note from you, the next time it adds a note, asks something or closes the issue; orv can't interrupt it before that. If a number you type is one option's position and another's name, orv asks you to be clearer instead of guessing. orv always shows who answered, because agents can answer too. A question that no longer matters can be withdrawn, by you or any agent: it stops waiting for you and blocking its issue, and the history shows who withdrew it. You can still answer it afterwards, and then the answer counts. Together, the answers double as the project's decision log.

### Choices made without you

Not every choice is worth stopping for. When one is easy to undo, such as a default or a wording, an agent records what it chose, what else was possible and why, and goes on:

```console
$ orv assume "Which units should a recipe start with?" --issue orv-1 \
    --option "Metric: grams and litres" --option "US: cups and ounces" \
    --choose 1 --why "The sample recipes use grams"
q-2  saved for the owner to review; go on
```

These choices never block anything and don't send a notice. They wait under "Decided without you", on the overview and in `orv`, until you settle them: `orv keep q-2` agrees, and `orv answer q-2 2` changes it. An agent that still works on the issue hears about it the next time it reports; if the issue is closed already, orv [offers an issue](#changing-your-mind) for checking it again. Agents do this at [medium and high](#how-proactive-agents-are) only, and never for approvals, new dependencies, costs or scope.

### Reviewing finished work

Agents close issues themselves, often faster than you can check them. What they finished is listed under "Finished, not reviewed yet" until you've looked at it, with what the agent said it did, checked and didn't check:

```console
$ orv
Finished, not reviewed yet; `orv keep` accepts it, and `orv reopen` sends it back
  orv-1  Store user accounts  (by developer)

my-app: 1 of 2 issues closed

$ orv reopen orv-1 --note "Passwords need to be hashed"
orv-1  Store user accounts  [backend]
```

The overview has the same list, with **Looks good** and **Send back**. An issue you send back is ready for the next agent, with your note in its history. Nothing waits for your review: issues that depend on a finished one can start right away. `orv list --status to-review` lists them all.

Answers work in a similar way. If you answer a question in the chat, the agent records it for you, and it shows under "Answered for you" until you confirm or change it. That way you notice if an agent misunderstood you, or approved something itself.

Issues you close and questions you answer yourself aren't listed, and neither is anything from before v0.3.1.

### Changing your mind

You can answer a question again, also when the work is done. orv then lists the finished issues that may have relied on the old answer, with their commits: the question's own issue, and every issue that waited for it.

```console
$ orv answer q-1 2
q-1  Which format should saved recipes use?  (developer, decision, on orv-1)
  Answer: SQLite: faster with many recipes  (by Sam)

Finished before the answer changed from "JSON: easy to read", so it may not fit any more
  orv-1  Save recipes on the device
    7ead4a7946  Store each recipe as JSON
  orv-2  Recipe page with photo and steps
To create an issue for checking this: orv recheck q-1
```

`orv recheck q-1`, or the button on the question's page, creates an issue with that list. orv can't know which work really used the answer, so nothing is reopened or undone by itself, and it never touches your code.

### Rules

Some answers count for more than one issue. Make such an answer a rule, and no agent has to ask again:

```console
$ orv answer q-3 "British English" --rule
q-3  Which spelling should texts use?  (writer, rule, on orv-4)
  Answer: British English  (by Sam)
$ orv rule
q-3  Which spelling should texts use? British English
```

You can also do it later with `orv rule q-3`, or on the question's page. `orv guide` shows the rules to every agent that starts working, and agents at work are told about new ones the next time they report. To change a rule, answer its question again; `orv rule q-3 --end` ends it. The history keeps both.

Only you can make, change or end a rule. As with approvals, orv tells agents what you decided, but can't make them follow it.

### History

Every change is added to a log that orv never rewrites. The summary view and the detailed view both read from that log, so you can go from "3 of 8 issues closed" down to the individual events and commits.

## Working with agents

Agents learn how to use orv from `orv guide`, which prints instructions that match the installed version. To point them to it, run one or both of these in your project:

```console
$ orv integrate claude   # a note in CLAUDE.md, and skills in .claude/skills
$ orv integrate agents   # a note in AGENTS.md, which many other agents read
```

orv only adds to these files and never changes what is already in them. `orv integrate` on its own shows the note first. The Claude skills cover working through issues, asking good questions, and planning a milestone.

Then give each agent a name and a task, for example: "You are the developer. Work through the open orv issues." `orv guide` suggests roles from a development team, such as `developer`, `tester` and `writer`, but any name works. A second developer working at the same time is `developer-1`, and a name is free again once it has no issue in progress. If you start several agents at the same moment, name them yourself, so that two don't pick the same one. To continue unfinished work in a new session, use the same name again. Several agents can share one folder, but separate Git worktrees keep them out of each other's way.

### How proactive agents are

You decide how far agents go on by themselves. At every level, they give any work you ask for an issue, and close it as soon as it's done and checked.

- **Low**: they do what you ask for, ask you about every choice that is yours, then stop and tell you what is ready.
- **Medium**: they settle choices that are easy to undo themselves, for you to [review later](#choices-made-without-you), and go on with the other issues that are ready, until none is left. This is the default.
- **High**: they also work on another issue while a question waits for you.

`orv init` asks for the level. Change it whenever you like, with `orv config`, `orv proactive high` or on the dashboard's overview; an agent already at work hears of it when it closes its issue. No level lets agents approve their own requests, add dependencies, spend money or widen the scope without asking, and what you tell an agent yourself always comes first. These are instructions that agents follow, not limits that orv enforces.

orv never changes the texts it added to your project, so a project set up with an older version keeps the old ones. They still lead agents to the new `orv guide`. To replace them, delete orv's note in `CLAUDE.md` and the `orv-` folders in `.claude/skills`, then run `orv integrate claude` again.

## Working with Git

orv works without Git, but is better with it. Mention an issue on a `Refs:` line of its own in the commit message:

```
Add account table

Refs: orv-1
```

`orv show orv-1` then lists the commits that mention it, from every local branch and worktree. One line can name several issues: `Refs: orv-1, orv-4`. The links are read from Git each time rather than stored, so they stay correct after a rebase.

- **Commits found in Git are shown separately from what an agent reported.** "The tests pass" is the agent's word; a commit is something orv can look up.
- **Worktrees share one project.** Run `orv init` in the main checkout, and agents working in separate worktrees see the same issues and questions. A bare repository has no main checkout: set orv up in a folder above all its worktrees, or in one worktree if the others don't need it.
- **orv never commits, pushes or changes branches.**

## Your data

Project state stays on your machine, in a `.orv/` folder that Git ignores. It is a single log file in plain text (JSON Lines), with no database. No account, no cloud service, no telemetry.

That has two consequences:

- **A fresh clone starts empty.** To move or share a project, run `orv export my-app.jsonl`, and then `orv import my-app.jsonl` in the other copy. The file holds the whole history, and import only works where there is no project yet: orv doesn't merge two histories. Other people will see `orv-1` in your commit messages without being able to look it up, so commit messages should still make sense on their own.
- **`git clean -fdx` deletes ignored files, and that includes `.orv/`.** Export first if you use it, to a file outside the project folder.

## Reports

`orv report` writes a short Markdown summary: what waits for an answer, what was closed in the last 7 days, what is in progress, and how the milestones stand. `orv report --detailed` adds every issue with its questions, commits and history. To save one, use `orv report > report.md`.

## Dashboard

`orv view` opens a local web page. The overview puts your open questions first, then what agents decided, answered and finished without you, above the issues and recent activity, with open milestones beside them, and a board shows issues as open, in progress and closed. A graph draws every issue, question and milestone, with thick red arrows from whatever still blocks an issue; tick boxes hide what you don't need. You can answer or withdraw questions there, keep or change what agents decided, accept finished work or send it back, create, edit and close issues, put them on hold, add notes, and release an issue from an agent that stopped. An open page updates by itself when something changes, including an issue page when a commit mentions the issue. It is meant to be good-looking, quick and quiet: plain HTML and CSS, no animations.

The menu at the bottom of the sidebar switches between four themes: Ink (black and white, the default), Ember (warm and dark), Tide (dark with teal) and Light. Your browser remembers the choice for a year, for all your projects.

Agents open the dashboard for you when they start working, unless you turn that off in `orv init` or `orv config`: `orv view --background` runs it without a terminal, opens your browser and prints the address. A project has one dashboard at a time, so if it's already running, the agent only tells you the address. It goes on after the agent has finished, until you run `orv view --stop` or restart the computer. After updating orv, stop it once, so that the new version takes over.

With that turned off, agents leave the dashboard to you, and tell you in the chat when a question is waiting. Desktop notices then only come while you run `orv view` yourself.

While the dashboard runs, each new question also appears once as a desktop notice, and in the terminal if you started it from one, with the command to answer it. Wherever you answer, an agent that is waiting carries on by itself. orv can't restart an agent whose session is closed, but the question's page then offers **Send and release**, so that the next agent you start takes the issue and finds your answer there. Desktop notices need `notify-send`, which most desktops already have; on Debian and Ubuntu it comes with the package `libnotify-bin`.

Files that a question names open in your computer's own programs, never in the dashboard itself. Because agents write them, orv only opens web pages, images, PDFs, plain text and Markdown from inside the project or one of its worktrees; for anything else, the question shows the path.

It only listens on your own machine, at `http://127.0.0.1:6780` or on another free port if that one is taken. It has no password, so other people logged in to the same computer could open it, and make changes, while it runs. Changes made there are saved under your Git name.

## What orv doesn't do

**orv records approvals. It does not enforce them.** An agent that skips the question, or ignores your answer, won't be stopped. If you need a hard limit, use your agent's own permission settings or a sandbox.

Names in the log are also taken on trust. Agents identify themselves with `ORV_AGENT`, and nothing stops a program on your account from using another name.

## Commands

```
orv                 What needs you, and where things stand
orv init            Set up orv in this folder
orv config          Show this project's settings, and change them
orv view            Open the dashboard

orv new             Create an issue
orv list            List issues, with filters
orv show            Show an issue with its questions, commits and history, or a question
orv edit            Change an issue's title, text, labels, milestone or links
orv next            Show the next issue that is ready to start
orv start           Claim an issue
orv note            Add a progress note to an issue
orv close           Close an issue, saying what was done
orv reopen          Reopen a closed issue, or put a claimed one back
orv hold            Put an issue on hold, so that nobody starts it, or end the hold
orv milestone       Create, list, close and reopen milestones

orv ask             Ask the project owner something
orv assume          Go ahead with a choice that is easy to undo, for the owner to review
orv keep            Agree with what an agent finished, answered for you or chose itself
orv questions       List questions and answers
orv answer          Answer a question
orv rule            Make an answer a rule for the whole project, or list the rules
orv recheck         Create an issue to check work that may have relied on an old answer
orv withdraw        Withdraw a question that no longer matters
orv wait            Wait until a question is answered or withdrawn

orv log             Show the full history
orv report          Write a Markdown summary, or a detailed report
orv export          Save the project to a file
orv import          Load a project from a file

orv guide           Show agents how to work with orv
orv integrate       Tell agents about orv in CLAUDE.md or AGENTS.md
orv proactive       Show or set how much agents do without being asked
orv version         Show which version this is
```

Commands that show something also accept `--json`.

## Licence

orv is free software under the [GNU General Public License, version 3](LICENSE).
