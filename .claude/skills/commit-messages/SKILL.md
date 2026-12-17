---
name: commit-messages
description: How git commit messages are written in this repo - read this before writing OR amending any commit in this repo. Format is `<area>: <Capitalized subject>` where area is the component path (e.g. server/api, server/storage, clients/tray, clients/mac, docs, AGENTS.md). Bodies are brief bullet lists (`- ...`), not prose paragraphs, because short lists scan faster. A commit that fixes a mistake from an earlier patch MUST reference that patch (short SHA + its subject). Line length: subject up to 220 chars, every other line up to 120. Never add Co-Authored-By or any attribution/sign-off trailer. Use this skill whenever you are about to commit, write a commit message, amend, reword, squash, or fix up history. Trigger on: git commit, commit message, "make a commit", "commit this", amend, reword, fixup, squash, regression fix.
---

# commit-messages - the commit message style

Read this before writing or amending any commit message in this repo.

## Subject line

`<area>: <Capitalized subject>`

- **area** = the component being changed, as a path - name the component, not
  the full file path. Examples: `server/api`, `server/storage`, `server/ui`,
  `clients/tray`, `clients/mac`, `clients/win`, `docs`, `AGENTS.md`.
- One area / one concern per commit. Split unrelated changes.
- Subject may be long (up to 220 chars) - descriptive is fine.

Examples:

```
server/storage: Add the per-year counter and log tables
server/api: Read the user from X-Remote-User, 400 when it is empty
clients/mac: Native notifications through UNUserNotificationCenter
```

## Body - brief bullet lists, not prose

Short bullet lists are easier to read and understand than paragraphs. When a
commit needs a body, write one point per line:

```
- what changed, and the why if it isn't obvious
- second point
- third point
```

A subject alone (no body) is fine for trivial changes. Reach for a body when
there's a reason worth recording - and when you do, prefer bullets over a wall
of prose.

## Reference the patch a fix regresses

If the commit fixes a mistake an earlier patch introduced, name that patch so
history is self-documenting. Lead the body with it:

```
Fixup of <short-sha> (<that commit's subject>):

- what was wrong
- how this fixes it
```

Find the offending commit with `git log -S<symbol>` / `git blame` / `git log
--oneline | grep ...` before writing the message - guessing the SHA is worse than
omitting it.

## Line length

- **Subject (first line):** up to **220** chars.
- **Every other line:** up to **120** chars - wrap longer bullets onto a
  continuation line rather than overflowing.

## Never add trailers

No `Co-Authored-By`, no `Signed-off-by`, no tool attribution. Just the message.

## Writing multi-line messages non-interactively

Pipe the message in:

```bash
git commit -F - <<'EOF'
server/storage: Take the write lock before reading the counter

Fixup of <short-sha> (server/storage: Add the per-year counter and log tables):

- a deferred transaction read the counter before it held the write lock
- BEGIN IMMEDIATE takes the lock first, so concurrent issues queue up
EOF
```
