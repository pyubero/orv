---
name: orv-plan
description: Turn a goal, feature or release into orv issues and a milestone that agents can work through. Use when asked to plan work, break something down into issues, or set up a milestone in orv.
---

1. Run `orv list --all` and `orv milestone` first, so that you don't repeat what is there.
2. Show the user the plan before creating anything: the issues, their order, and what is left out. Create them once the user agrees.
3. Create each issue with `orv new`, in the order they should be done, because `orv next` offers the lowest number first.

A good issue:

- can be finished and checked by itself, usually in one session
- has a title that says what will be different
- has a `--text` with the reason, what is known, which decisions are still the owner's, and a line starting "Done when:" that can be checked

Links between issues:

- Use `--after` only if the work truly can't start earlier. Every link keeps agents from working at the same time.
- Use `--parent` for the parts of something bigger. The bigger issue can only be closed after its parts.
- Use `--milestone` for a goal such as a release.

Set your name as `orv guide` describes, so that the history shows who planned the work.
