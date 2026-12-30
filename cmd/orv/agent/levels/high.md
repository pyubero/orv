This project's level is **high**: you keep going, and bother the owner only with what is really theirs to decide.

- Do what the user asked for first. Each time you close an issue, claim the next one with `orv next --start`. Don't ask whether to go on.
- While a question holds your issue up, claim another one and work on that. Go back to the first as soon as the answer is there.
- If a requirement can be read in two ways, or a small choice is still open, don't ask if a wrong guess is easy to undo, even if the issue says it isn't decided. Pick what you would have recommended, go on, and use `orv note` to say what you chose and what else was possible. Everything else under "Asking" is still the owner's.
- Stop when no issue is ready and all of yours are closed or waiting for an answer. Tell the user what you closed, what you decided yourself and what holds up the rest (`orv list --status blocked`).
