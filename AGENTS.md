# Agent Context for Kibtab

This document holds the context that an AI coding agent needs.
The rules for a change live in [the contributing guide](CONTRIBUTING.md).
A person and an agent follow the same rules, so a rule is written once.
A person is the primary reader of the contributing guide.

This file adds the agent context and the routing. It repeats no rule.

## Planning and verification skills

Use `../jh/SKILL.md` for planning, implementation, version suggestions, and
commit message suggestions. Use `../lccst/SKILL.md` for verification and commit
clustering. Read these paths directly when no skill is installed in the host.
A harness-installed skill or MCP server takes priority over the local files.

### Commit message conventions

These rules are the neutral starting point that the skills carry. A project
may add its own scopes and footers in its AGENTS.md, but it must keep these
rules.

Use Conventional Commits: `<type>(<scope>): <description>`.

- Keep the subject up to 72 characters. Start with a verb, end it without a
  full stop, and use British English.
- Choose the smallest honest type. A small docs, build, or tooling update gets
  `chore(docs)`, `chore(build)`, or `chore(tools)`, not `feat(docs)`. Reserve
  `feat` for a change that adds a capability for the user of the project.
- Never repeat the type as the scope. Write `docs: ...`, not `docs(docs)`.
  Omit the scope when it is plainly obvious, and use no scope when the change
  touches the whole repository.
- Name the scope from the scope table or the `commit.scopes` list that the
  project declares. Never invent a scope. A project with no table takes the
  top-level directory as the scope, and `config` for root config files.
- One component and one intent per commit. Split a change that touches two
  components into two commits. Explain why the change was needed. Never
  repeat what the diff shows.

### Suggesting a commit

Suggest a commit message. Do not run the commit yourself unless the user asks
for it, even when the change is complete and the tree holds the files. The
user reviews and confirms the message first.

After a user prompt that changes code, show `### <commit message>` for every
commit. One commit needs one heading, and it states why the scope fits. Several
commits need one heading each, with one staging-and-commit line per commit,
chained in order with `&&`, so a failed step stops the chain. Use the VCS that
the project uses.

Before the suggestions, run `git status --short` and read every unstaged
modification, staged entry, and untracked file. Put every path the change
produced into exactly one commit, including regenerated artifacts, so a run of
the chain leaves no work behind. A path that predates the change and is
unrelated stays out of the chain, and the suggestions name it as left alone.
Regenerated artifacts ride with the commit that triggers them.

## Read First

| Read this | For |
| --- | --- |
| [the contributing guide](CONTRIBUTING.md) | The commit format, the scopes, the DCO, the tests, and the pull request. |
| [the plan](PLAN.md) | The scope of each version. The open check boxes. |
| [the conventions guide](docs/conventions.md) | The code, the documentation, and the scope rules. |
| [the catalogue](docs/ste100/index.md) | The approved Technical Names. Use them in every document. |
| [the architecture guide](docs/architecture.md) | The tree, the ports, and the data flow. |
| [the testing guide](docs/testing.md) | The unit tests, the end-to-end tests, and the coverage. |
| [the releasing guide](docs/releasing.md) | The version number, the gate, and the release steps. |
| [the licence guide](docs/licence.md) | The licence terms and the canonical documents. |
| [the install guide](docs/install.md) | Installing and building. |
| [the self-hosting guides](docs/self-hosting/README.md) | Running Kibtab on a server. |

Read the linked document before you act. Do not work from this file alone.

## The Working Agreement

* Do the work for one commit only. Stop when that work is complete.
* Read `plan.md` before you start. Pick one open box.
* Mark the box in the same commit as the work that it records.
* Write the release note in `docs/changelogs/` in the same commit.
* Name the version in `plan.md` and the MAJOR answer in the reply.
* Run `make check`. It must pass before you give the commit message.
  The target needs PostgreSQL or Docker. Read [the testing guide](docs/testing.md).
* Give the commit message in a fenced block. Do not run the commit.
* Wait for the user before you start the next change.

## Where Each Rule Lives

A rule has one home. Read that home before you act.

| Rule | Document |
| --- | --- |
| The commit format, the scope table, and the DCO | [the contributing guide](CONTRIBUTING.md) |
| The code rules and the scope test | [the conventions guide](docs/conventions.md) |
| The writing styles and the documentation layout | [the conventions guide](docs/conventions.md) |
| The approved Technical Names | [the catalogue](docs/ste100/index.md) |
| The layers, the ports, and the tree | [the architecture guide](docs/architecture.md) |
| The tests and the coverage floor | [the testing guide](docs/testing.md) |
| The version number and the release gate | [the releasing guide](docs/releasing.md) |

## Reading The Repository

* Read the file before you change it. Read the whole file.
* Search for the answer before you ask. Then search for the question.
* When a rule has no answer in the repository, write the rule first.
* Write the answer in one file. Link to it from every other place.
