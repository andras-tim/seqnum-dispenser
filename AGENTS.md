# seqnum-dispenser - agent instructions

## Repo overview

A small HTTP service (FastAPI + SQLite) that hands out yearly document sequence numbers (`2026-0042`) and logs who
got which, plus a tray / menu bar client (Go) for macOS and Windows.

The repo is self-contained: its code, plans, decisions and agent notes all live here.

```
.claude/plans/       design plans, with the reasoning behind the decisions
.claude/skills/      repo skills
docs/                api, architecture, client config, release steps
server/              Python package (pyproject.toml), Dockerfile, tests
clients/             Go module of the tray app; mac/ and win/ hold the per-OS packaging
```

Start with [.claude/plans/2026-12-17-seqnum-dispenser.md](.claude/plans/2026-12-17-seqnum-dispenser.md).

## Hard rule

A number is never issued twice, under any race. Every change to the storage or the issue path keeps the race test
(`server/tests`) green and passing against two processes on one database file.

## Running

TODO (owner): fill in once the server and client skeletons exist (test, build and run commands).

## Commit conventions

See the `commit-messages` skill: `<area>: Subject`, brief bullet-list bodies, referencing the patch a fix regresses.
No `Co-Authored-By` or similar trailers.

## Docs

A README states what is, this file and the skills state what to do. Plans (what will or might happen, with the
reasoning) live in `.claude/plans/YYYY-MM-DD-title.md` and stay after they are applied.

Knowledge about working in this repo (a correction, a "remember" / "emlékezz", a rule for runs, commits or docs) goes
into this file or the repo's `.claude/skills/` in the same turn, never into Claude's private memory: memory is not
versioned, and other sessions and agents do not see it.
