---
name: update-docs
description: Reconcile every repository document with work completed through the current project or tutorial chapter, including newly added and previously modified documentation, then validate and commit only the documentation changes. Use at the end of a chapter, when the user asks to update all docs from current repository state, or when the user invokes update-docs and expects a documentation commit.
---

# Update Repository Documentation

Use the repository and verified work from the current session as the source of truth. Run the workflow from the repository root.

## Workflow

1. Establish the chapter boundary.
   - Read applicable repository instructions before editing.
   - Take a baseline of `git status --short`, including staged and untracked files. Preserve unrelated user changes.
   - Use the chapter named by the user. If absent, inspect the journey document and recent Git history. Ask only when ambiguity could record work under the wrong chapter.
   - Find the previous documentation boundary with the journey history and `git log`; include committed work since that boundary plus current worktree changes.

2. Discover documentation dynamically on every run.
   - Enumerate tracked and untracked, non-ignored paths with `git ls-files --cached --others --exclude-standard`.
   - Treat `README*`, `CHANGELOG*`, `JOURNEY*`, documentation directories, and files ending in `.md`, `.mdx`, `.rst`, or `.adoc` as documentation candidates.
   - Exclude `.git/`, `.agents/skills/`, dependency trees, caches, generated output, and vendored content unless the user explicitly places them in scope.
   - Do not keep a fixed document list. Newly added documents must enter this inventory automatically on later chapters.
   - Inspect `git diff`, `git diff --cached`, and recent commits so both new documents and changes to existing documents are considered.

3. Reconstruct the completed work.
   - Inspect the current source, configuration, manifests, tests, and relevant commit history rather than relying on document claims.
   - Reuse verification evidence from the current session. Run safe, read-only checks when needed.
   - Never claim a test, deployment, or external-state check passed unless it was actually observed. Date environment-specific observations when they may become stale.

4. Reconcile every affected document.
   - Update the current chapter in the journey document with goals, implementation, decisions, verification evidence, issues, lessons, and remaining work.
   - Check every discovered candidate for stale paths, commands, versions, architecture, status, links, and references affected by the chapter.
   - Create or edit only what repository evidence supports. Leave unaffected documents unchanged and preserve each document's purpose, style, language, and encoding.
   - Keep forward-looking work clearly separated from completed and verified work.

5. Validate the documentation set.
   - Repeat discovery after editing so a newly created document cannot be missed.
   - Review all documentation diffs for internal consistency, accidental secrets, unsupported claims, and chapter misclassification.
   - Run `git diff --check` and any safe repository-specific documentation checks available.
   - Report unavailable checks honestly; do not turn missing tooling into a success claim.

6. Commit the documentation changes.
   - Determine the exact documentation paths created or changed for this chapter.
   - Stage those paths explicitly. Never use `git add .` or stage unrelated source, configuration, generated files, or pre-existing user changes.
   - Inspect `git diff --cached --check` and the staged diff before committing.
   - Keep unrelated paths out of the commit even when they were already staged; use a path-limited commit or stop for user direction if isolation is unsafe.
   - Commit with `docs: update chapter <number> documentation`, adapting the chapter label only when the repository uses another convention.
   - Do not create an empty commit. If reconciliation produces no documentation change, report that no commit was necessary.
   - Do not amend, rebase, push, tag, or open a pull request unless the user explicitly requests it.

## Completion Report

State the chapter recorded, documents created or updated, validation performed, commit hash and subject, and any checks or claims that remain unresolved.
