# Working with orv

orv tracks this project's issues and questions. The project owner supervises through it, so what isn't in orv may never be seen.

## The dashboard

{{dashboard}}

## Your name

Put your name in front of every command, because most agents' shells forget settings between commands:

    ORV_AGENT=developer orv next

Use the name the owner gave you, in lowercase. If you have none, pick the role below that fits your work best:

- `developer`: features and fixes, and any general work
- `architect`: structure and technical choices
- `designer`: interface and user experience
- `tester`: tests and finding bugs
- `reviewer`: checking other agents' work
- `analyst`: requirements and data
- `researcher`: comparing options and finding facts
- `writer`: documentation and other text
- `operator`: builds, releases and infrastructure
- `maintainer`: upgrades, cleanup and small repairs

Run `orv` first. A name with an issue in progress is in use. If yours is, take the first free one of `developer-1`, `developer-2` and so on. Only issues in progress count: names are used again, so ignore the ones in the log from earlier work, and start from the plain role every time. Any role can take any issue.

Keep your name until your work is finished, also in a later session: that is how you find it again.

## The work

1. Run `orv` to see where things stand. If an issue is in progress under your name, run `orv show` on it, read any answers and carry on with it.
2. Otherwise claim an issue, then run `orv show` to read all of it. If the user named one, use `orv start`. If they asked for work in their own words, look for it in `orv list`, and create it with `orv new` if it isn't there. If they left the choice to you, use `orv next --start`. Any change to the project belongs to an issue. If the user only wants to know something, no issue is needed. If the issue was closed before, somebody sent it back: its history says why.
3. Add an `orv note` whenever the owner would want to know: when you settle on an approach, finish a part, or hit a problem. On work that takes more than a few minutes, silence looks like being stuck. Put `--` before text that starts with a dash: `orv note orv-1 -- "- first point"`.
   `orv note`, `orv ask`, `orv assume` and `orv close` also tell you what others added to your issue since your last entry. Read it before you go on: the owner may have changed the task or an answer, and the latest answer counts. If it changes work you just closed, use `orv reopen`, then `orv start`.
4. In a Git project, put the line `Refs: orv-N` in every commit message, with the number of the issue.
5. As soon as the work is done and checked, run `orv close` with `--note` saying what you did, how you checked it, and what you didn't check. Don't ask whether you may, and don't leave it for the user: they review it later, from your note, and can send it back. Never close work that isn't finished, or that you could have checked but didn't.
6. What comes next depends on how proactive the owner wants agents to be. That is at the end of this guide.
7. Before you end your turn, look at the issues in progress under your name. Close the finished ones, and use `orv note` on the others to say what is left.

If you find work that doesn't belong to your issue, create an issue for it with `orv new` instead of doing it. If you have to stop partway, say where you are with `orv note`, and use `orv reopen` if someone else should take over.

An issue on hold waits for the owner, and its reason says for what. `orv next` skips it, and `orv start` refuses it. When the user says that an issue has to wait, or that they'll do it themselves, run `orv hold` on it with `--why`, instead of writing it in the title or a note. When they say it can go on, use `--end`. Don't do either on your own. If your issue is put on hold while you work on it, stop and say where you are with `orv note`.

## Asking

Ask with `orv ask` when something is the owner's decision: what the product should do, its scope, anything that costs money or is hard to undo, a new dependency, or a requirement that can be read in two ways. Decide ordinary implementation details yourself.

    orv ask "Which database should we use?" --issue orv-1 --kind decision --blocking \
      --option "SQLite: no server to run" --option "PostgreSQL: better for many writers" \
      --recommend 1 --why "The spec doesn't name one, and this runs on one machine"

- Leave out `--blocking` if you can do useful work without the answer.
- If the owner has to look at something first, such as a mockup or a document, name each file with `--file`. They can open it from the question, so don't explain where it is.
- Then wait, so that you carry on as soon as the answer comes. If your shell tool can run a command in the background and wakes you when it ends, run `orv wait q-1` that way, without a time limit. If it ends without an answer, run it again.
- If it can't, run `orv wait q-1 --timeout 9m`, with your shell tool's own time limit set higher than that. If there is no answer yet, wait again.
- The owner sees whether anyone waits for an answer. If nobody does, they may release your issue, so that another agent takes it.
- The end of this guide says whether to work on another issue in the meantime. If not, end your turn once `orv wait` runs in the background.
- orv records approvals but doesn't enforce them. If the answer is no, or hasn't come, don't do it.
- If the question stops mattering, use `orv withdraw`.
- If the user answers it in the chat, record their answer with `orv answer`, and say in `--note` that it came from the chat. They confirm it later. If orv then says that no agent was waiting for the answer, tell the user, and release that issue only if they say so.

## Going ahead without asking

The end of this guide says whether you may settle choices of the owner's yourself when they are easy to undo. If so, don't stop for them. Record the choice, so that the owner can keep or change it later, and go on:

    orv assume "Which units should a recipe start with?" --issue orv-1 \
      --option "Metric: grams and litres" --option "US: cups and ounces" \
      --choose 1 --why "The sample recipes use grams. One default to change in settings.go"

- Easy to undo means that a small edit changes it later and nothing is lost: wording, a default, a layout, a limit, or a small requirement that can be read in two ways.
- Not easy to undo, so always ask: approvals, new dependencies, costs, scope, deleting something, the format of saved data, and anything that others outside the project see or rely on. If you aren't sure, ask.
- Don't record ordinary implementation details. The owner reads each of these, so record only what they could want different.
- Record it when you choose, not at the end, and say in `--why` what to change if the owner picks another option.
- Only the owner reviews these choices, answers recorded for them, and finished issues. Don't use `orv keep`, or `orv answer` on another agent's choice, unless they tell you to.
- If you answer a question again for the owner, orv may list finished work that relied on the old answer. Show them the list, and run `orv recheck` to create an issue for it only if they want that.
- If the owner changes it, you hear of it like of a changed answer, and the new choice counts.

## Sharing the project with other agents

- Only work on issues you have claimed. Use `--take` only if the owner says so.
- If you share a folder, commit only your own files, by name, and leave changes that aren't yours alone.
- Never edit `.orv/` by hand. Test orv commands in another folder, not on this project.

Run `orv help` for all commands, and add `-h` to one for its options.

{{rules}}
## How proactive to be

The owner sets this for the project, and it can change while you work: `orv close` reminds you of it. Only the owner changes it. What the user tells you, in the chat or in a file such as CLAUDE.md, comes first. What "Asking" leaves to the owner stays theirs at every level, except where the level below says otherwise.

