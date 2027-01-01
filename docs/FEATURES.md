# Everything orv does

One line for each feature that works today. The [README](../README.md) explains them, `orv <command> -h` lists the options, and ideas for later are in the [roadmap](../ROADMAP.md).

## Set up

- `orv init` sets orv up in a folder, with or without Git.
- `orv config` shows the project's settings, then asks about each: its name, how proactive agents are, and whether they open the dashboard by themselves. `orv init` asks the same.
- `orv integrate` tells agents about orv: a note and three skills for Claude Code, or a note in `AGENTS.md` for other agents. It only adds, and never changes what is there.
- `orv proactive` shows or sets how much agents do without being asked: low, medium or high. `orv init` asks for it too, and the dashboard's overview can change it.
- `orv version` shows which version you have.
- One program with nothing else to install, for Linux on regular PCs and ARM. The ARM build hasn't been run yet.

## Plan work

- `orv new` creates an issue with a title, a description, labels and a milestone.
- `orv edit` changes any of them later.
- An issue can be part of another one, and can't be closed while it has open sub-issues.
- An issue can wait for others. orv works out what is blocked, and refuses issues that would wait for each other forever.
- `orv milestone` creates, lists, closes and reopens milestones, counts their closed issues, and can name the Git tag one shipped as.
- `orv list` filters issues by status, label and milestone.

## Do the work

- `orv next` shows the next issue that is ready, and claims it with `--start`.
- `orv start` claims a particular issue. Anyone else is told who has it, and can take it over with `--take`.
- `orv note` adds progress to an issue.
- `orv close` closes it, saying what was done, and reminds an agent how far to go on by itself.
- `orv reopen` opens it again, or puts a claimed issue back for others.
- `orv hold` puts an issue on hold with a reason, such as "not before the launch" or "the owner does this". `orv next` skips it and its sub-issues until the hold ends.
- An agent hears what others added to its issue, such as a changed answer, whenever it adds a note, asks something or closes the issue.

## Ask and decide

- `orv ask` asks the owner a question, a decision between options, or an approval, with the background and a recommendation.
- A question can name files to look at, such as a mockup or a document. Its page opens them with a click, if they are web pages, images, PDFs, plain text or Markdown inside the project, and shows the path of any other.
- A blocking question holds its issue up until you answer.
- `orv answer` answers with an option's number, its name or your own words, with a note if you like. Answer again to change your mind; the latest answer counts.
- `orv wait` lets an agent wait for the answer and carry on by itself.
- When you answer a blocking question and no agent waits for it any more, orv says so. `orv answer --release`, or **Send and release** on the question's page, also lets the next agent take the issue.
- `orv assume` records a choice that is easy to undo, with what else was possible and why, so that an agent can go ahead and you can review it later. It is for agents at medium and high.
- `orv keep` agrees with such a choice, and `orv answer` changes it. The agent hears about both.
- Answers that an agent recorded for you, such as a yes you gave in the chat, are listed until you confirm them with `orv keep` or change them.
- When you change an answer or a choice, orv lists the finished issues that may have relied on the old one, with their commits: the question's own issue, and those that waited for it.
- `orv recheck` creates an issue with that list, for checking the work again. Nothing is reopened or undone by itself.
- `orv rule` makes an answer a rule for the whole project, ends one, or lists them all. `orv answer --rule` answers and makes the rule in one step.
- `orv guide` shows the rules to every agent, and agents at work are told when one changes. Answering again changes the rule, and only you can make, change or end one.
- `orv questions` lists questions and answers, which together are the project's decision log.
- `orv withdraw` takes back a question that no longer matters.
- orv records approvals, but it doesn't enforce them.

## See where things stand

- `orv` on its own shows what needs you, what agents decided, answered and finished without you, what is in progress and what is ready.
- `orv show` shows an issue with its questions, commits and history, or a question with its background and options.
- `orv log` shows the full history. Nothing in it is ever rewritten.
- `orv report` writes a Markdown summary, or every issue in detail.
- Commands that show something can print JSON with `--json`.

## Review finished work

- Issues that agents closed are listed until you've looked at them, with what the agent said it did, checked and didn't check.
- `orv keep` accepts one, and `orv reopen` sends it back with your note, ready for the next agent.
- Nothing waits for your review, and what was finished before v0.3.1 isn't listed.

## Use the dashboard

- `orv view` opens it in your browser, with pages for the overview, questions, a board, a graph, issues, milestones and activity.
- `orv view --background` starts it without a terminal and opens the browser; if it is already running, it only gives the address. `orv view --stop` ends it.
- The graph shows every issue, question and milestone, coloured by status. What has to finish first is on the left, and thick red arrows show what still blocks an issue.
- Tick boxes hide closed issues, settled questions, issues without links, finished links or the grouping by milestone.
- You can answer and withdraw questions there, keep or change what agents decided without you, accept finished work or send it back, create, edit, close and reopen issues, put them on hold, add notes, release an issue from an agent that stopped, and manage milestones.
- Open pages update by themselves, and never throw away what you are typing.
- If something changed while you were editing it, orv tells you before anything is overwritten.
- New questions show as a desktop notice and in the terminal that runs `orv view`.
- Four themes: Ink, Ember, Tide and Light. The browser remembers your choice.
- It fits narrow windows, writes every status out instead of using only colour, and keeps text contrast at 4.5 to 1 or more.
- It only answers your own machine, refuses requests from other websites, and loads nothing from the internet.

## Work with several agents

- `orv guide` prints the instructions for agents, always matching the installed version and the project's level of proactiveness.
- Agents open the dashboard for you when they start, and tell you its address.
- Agents give any work you ask for an issue, and close it as soon as it's done and checked.
- Each agent has a name, such as `developer` or `tester`, and every change is logged under it.
- Agents can work at the same time: orv saves one change after the other, so none gets lost.
- The three Claude Code skills cover working through issues, asking good questions and planning a milestone.

## Work with Git

- Commits show on every issue they name on a `Refs:` line, from all local branches and worktrees, also after a rebase.
- All worktrees of a repository share one project.
- orv never commits, pushes or changes branches, and its own data stays out of Git.

## Keep and move your data

- Everything is in one plain text file, in an `.orv` folder inside your project. There is no database, account or telemetry.
- `orv export` saves the whole project to a file, and `orv import` loads it in another copy.
- orv checks a change before saving it. If the file is damaged, orv says where and changes nothing.
