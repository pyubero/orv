# Changelog

What changed for you in each version, newest first.

## v0.3.1 — not released yet

**New**

- You can put an issue on hold, with a reason, with `orv hold` or on the issue's page. Agents leave it alone until you end the hold: `orv next` skips it, and `orv start` refuses it. Use it for work that has to wait, or that you want to do yourself.
- You can see which finished work you haven't looked at yet. Issues that agents close are listed on the overview and in `orv`, with what the agent said it did, checked and didn't check. **Looks good** or `orv keep` accepts one, and **Send back** or `orv reopen` returns it with your note. Nothing waits for your review.
- Answers that an agent recorded for you, for example from the chat, are listed until you confirm or change them.
- Your answers don't get lost when an agent's session has ended. If a question holds up an issue and no agent waits for your answer, orv says so. `orv answer --release`, or **Send and release** on the question's page, answers and lets the next agent take the issue.
- You can open what you're asked to approve. Agents name the files with `orv ask --file`, and the question's page opens them with a click. That works for web pages, images, PDFs, plain text and Markdown inside the project; for anything else you see the path.

**Fixed**

- An open question page updates by itself again. In v0.3.0 it only said that the project had changed.

**Updating**

- You can't go back once a project has had an issue on hold, or you have accepted finished work: v0.3.0 and older can't open it then.
- Work finished and answers recorded before this version aren't listed for review.
- The `orv-ask` skill mentions `--file` now. The README says how to replace the skills in a project that already has them; `orv guide` tells agents about it in any case.

## v0.3.0 — 2026-12-31

**New**

- Agents don't stop for choices that are easy to undo. They go ahead and say what they chose, what else was possible and why, with `orv assume`. The choices wait under "Decided without you" on the overview and in `orv`, where you keep or change each one.
- You can change your mind safely. When you change an answer or such a choice, orv lists the finished issues that may have relied on the old one, with their commits. `orv recheck`, or a button on the question's page, creates an issue for checking them. Nothing is reopened or undone by itself.
- An answer can become a rule for the whole project, with `orv rule`, `orv answer --rule` or on the question's page. Every agent then follows it without asking again, and agents at work are told about it.

**Changed**

- Agents at medium settle choices that are easy to undo themselves; before, only agents at high did. Set the level to low if you want to be asked about every choice. Approvals, new dependencies, costs and scope wait for you at every level.
- Agents at high record such choices for you to review, instead of leaving them in notes.

**Updating**

- You can't go back once a project has a choice made with `orv assume`, or a rule: v0.2.0 and older can't open it then.
- The `orv-ask` skill mentions `orv assume` now. The README says how to replace the skills in a project that already has them; the old ones still work.

## v0.2.0 — 2026-12-31

**New**

- You choose how far agents go on by themselves. At low, they do what you ask and stop. At medium, the default, they go on with the other issues that are ready. At high, they also work on while a question waits for you, and settle small unclear points themselves.
- Agents open the dashboard for you when they start working, and tell you its address. It runs in the background, one per project, until `orv view --stop`. You can turn this off.
- `orv config` shows a project's name, level and dashboard setting, and asks what to change. `orv proactive` and the menu on the overview change the level alone.

**Changed**

- Agents give any work you ask for an issue, and close it as soon as it's done and checked.
- `orv init` asks for the level and the dashboard setting too, and refuses at once in a folder that already has orv.

**Updating**

- Install it again as the README says, then restart `orv view` if it is running.
- Your projects work as they are. They start at medium, with agents opening the dashboard; `orv config` changes that.
- You can't go back once a project's name, level or dashboard setting was changed: v0.1.1 and older can't open it then.
- orv doesn't replace the note and skills it added to a project earlier. They still work, and the README says how to get the new ones.

## v0.1.1 — 2026-12-30

**New**

- The dashboard has a Graph page. It shows every issue, question and milestone, coloured by status, with thick red arrows for whatever still blocks an issue. Tick boxes hide what you don't need.

**Fixed**

- An answer can have an option and text together. Before, the dashboard refused it if the text was in the wrong box; now there is only one box.
- "None of these" takes back an option you picked.

**Changed**

- On the overview, recent activity is below the issues, where its lines have room.

## v0.1.0 — 2026-12-30

The first release.

- Issues with milestones, labels and links, which agents claim one at a time
- Questions, decisions and approvals that wait for the owner's answer
- A full history, with the Git commits that mention each issue
- A local dashboard with four themes
- Reports, and moving a project with export and import
- Instructions for agents, with a note and skills for Claude Code
