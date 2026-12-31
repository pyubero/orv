---
name: orv-work
description: Work on this project with orv, the local issue tracker. Use before making any change the user asks for, also when they don't mention an issue; when asked to pick up, continue or finish an issue such as orv-12, or to work through the open issues; and to find out what to do next.
---

Run `orv guide` and follow it from start to finish. It matches the installed version of orv, so prefer it to anything you remember about orv.

It starts with whether to open the dashboard for the user, and its last part says how far to go on by yourself in this project.

If the user named an issue, claim that one with `orv start` instead of `orv next --start`. If orv says another agent has it, tell the user and don't take it over unless they say so. If they asked for something that has no issue yet, create one with `orv new` and claim it.

You are finished when every issue you worked on is closed, or says in a note or a question what it still needs.
