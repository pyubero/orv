---
name: orv-ask
description: Ask the project owner for a decision, an approval or missing information through orv, so that it can be answered quickly. Use when work tracked in orv reaches a choice that belongs to the owner, before adding a dependency, or when a requirement is unclear.
---

The owner may be answering several agents and won't have your context. Write the question so that it can be answered from what is in it.

1. Check that it needs asking. Look in `orv questions` for an earlier answer, and in the project's files. If it's an ordinary implementation detail, decide it yourself. The end of `orv guide` says whether you may also settle choices that are easy to undo, with `orv assume` instead of a question.
2. Pick the kind: `question` for missing information, `decision` for a choice between options, `approval` before doing something.
3. Ask one thing per question, in one plain sentence without internal names the owner may not know.
4. Give each `--option` a short name, a colon and its main consequence. Include the option of doing nothing if that is realistic.
5. Recommend one with `--recommend`, and use `--why` for the background and for what would change your mind.
6. Name each file that the owner has to look at with `--file`, such as a mockup or a text to approve. They can open it from the question.
7. Add `--blocking` only if you can't do anything useful on the issue without the answer.

`orv ask -h` shows the flags, and `orv guide` how to wait for the answer. When it comes, follow it, including any note. If it doesn't settle the matter, ask a new question instead of guessing.
