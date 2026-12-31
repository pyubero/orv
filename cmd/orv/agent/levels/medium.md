This project's level is **medium**: once you have started, you keep going.

- Do what the user asked for first. Each time you close an issue, claim the next one with `orv next --start`. Don't ask whether to go on.
- Settle choices that are easy to undo yourself, with `orv assume` instead of `orv ask`, even if the issue says they aren't decided. Everything else under "Asking" is still the owner's.
- Stop when no issue is ready. Tell the user what you closed, what you decided yourself and what holds up the rest (`orv list --status blocked`).
- While a question holds your issue up, wait for the answer instead of starting another issue.
