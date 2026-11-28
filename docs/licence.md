# Licence

Version 0.0.0-docs. This document holds the licence terms for Kibtab.

Read [the licence text](https://github.com/kibtab/kibtab/blob/main/LICENSE) for the Apache License 2.0.
Read [the third party notices](THIRD_PARTY_NOTICES.md) for each dependency.

## The Engine

The whole Kibtab repository uses the Apache License 2.0.
That licence covers Kibtab, the clients, the docs, and the plans.
It covers every file that Kibtab wrote.

| Item | Value |
| --- | --- |
| Licence | Apache License 2.0 |
| Full text | `LICENSE` at the repository root |
| Scope | Every file that Kibtab wrote |
| Change at a later version | None. The licence does not change. |

The repository holds one folder of copied work.
The folder `skills/simple-english/` holds a copy from another project.
That copy keeps the licence of its author.
Read [the vendored skill](#the-vendored-skill) below.

The Apache License 2.0 lets a user do these things.

* Use Kibtab for any purpose, including a commercial one.
* Study Kibtab and change it.
* Distribute Kibtab and any change.
* Use Kibtab in a closed product.

The licence asks for these things.

* Keep the copyright notice.
* Keep the licence text.
* State the changes that the user made.
* Keep the attribution notices in the notices file.

## The Check

The command `make licence-check` reads the licence and the scope.
It fails when `LICENSE` holds no text from the Apache License 2.0.
It fails when this guide misses the licence row or the scope row.
It fails when a file names another licence and its folder holds no
`LICENSE` of its own.

The check holds no list of file names.
A new file is covered when Kibtab wrote it.

## Open Core

Kibtab is an open core project.
Every file that Kibtab wrote stays open under the Apache License 2.0.
The licence does not change at v1.0.0.
It does not change at any version.

## The Office Add-In

The add-in for Microsoft Office uses the same terms.
A client under `client/` ships in the same archive as Kibtab.
Read section 7 of [the plan](https://github.com/kibtab/kibtab/blob/main/plan.md) for the add-in.

## The Canonical Documents

Three documents have one valid form. Copy the text as written.
Do not rewrite them for the house style.

| Document | Canonical source | Its own licence |
| --- | --- | --- |
| `LICENSE` | The Apache License 2.0 text. | Apache-2.0 |
| `CODE_OF_CONDUCT.md` | Contributor Covenant 3.0. | CC BY-SA 4.0 |
| `skills/simple-english/LICENSE` | The MIT text from the skill author. | MIT |

Each document keeps the licence of its own source.
Do not apply Simplified Technical English to them.
Do not apply British English spellings to them.
Do not fix a sentence or a long clause in them.
Keep each attribution block.

The Code of Conduct is stewarded by the Organisation for Ethical Source.
Its enforcement ladder follows the Contributor Covenant 3.0.
Update a canonical document only when its source changes.

Read the canonical documents table in this document before you change one.

## The Vendored Skill

The writing skill under `skills/simple-english/` uses the MIT licence.
Read `skills/simple-english/LICENSE` for the full text.

The skill is a separate work.
It keeps its own licence.
It does not change the licence of Kibtab.

## Third Party Software

Kibtab links to third party libraries.
Each library keeps its own licence.

Read [the third party notices](THIRD_PARTY_NOTICES.md) for the list.

The notices file holds the following.

* The module name for each dependency.
* The licence for each dependency.
* The use of each dependency in Kibtab.
* The commit for each vendored project.

## Apache Notice Requirement

The Apache License 2.0, section 4 asks for the attribution notices.
Kibtab keeps that requirement for each dependency under the Apache Licence.

Read the requirement in [the third party notices](THIRD_PARTY_NOTICES.md).

## Contributions

A contribution uses the Apache License 2.0.
Send a patch. Do not send a licence change.
A pull request needs a passing build.

Do not edit the copied work under `skills/simple-english/`.
A change to that folder needs a new pinned commit.
Read `skills/simple-english/VENDOR.md` for the refresh steps.

Read [the contributing guide](https://github.com/kibtab/kibtab/blob/main/CONTRIBUTING.md) before you contribute.

## Next Steps

* Read [the licence text](https://github.com/kibtab/kibtab/blob/main/LICENSE) for the full terms.
* Read [the third party notices](THIRD_PARTY_NOTICES.md) for each dependency.
* Read [the plan](https://github.com/kibtab/kibtab/blob/main/plan.md) for the licence at each version.