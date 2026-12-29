# Project Collaboration Rules

## Communication and Execution

- Reply in the language used by the user unless the user explicitly requests another language. Keep plans and handoffs brief for simple tasks.
- Before changing code or documentation, present the proposed changes and obtain explicit user confirmation, unless the user explicitly asks to proceed without confirmation. Reuse approval for the agreed scope. If the scope expands, confirm only the additions.
- Keep edits focused on the requested task. Preserve unrelated work and avoid incidental refactoring. Reuse existing components and shared logic where they fit.
- Update documentation when instructions, requirements, or limitations change, or when existing guidance becomes inaccurate. Cosmetic changes alone rarely need documentation.
- Perform static validation only. If a change requires runtime, browser, or manual verification, list the verification steps in the handoff and clearly state that the user must perform them.
- Read `docs/zh/development/architecture.md` when project architecture context is needed.
- Read `docs/zh/development/plugins.md` for plugin-related work.

## Git and Commits

- When the user explicitly requests a commit, stage and commit the changes related to the current task.
- Do not run `git push` unless the user explicitly requests it.
- Prefer a commit message supplied by the user. Otherwise, generate a concise message from the actual changes and follow `CONTRIBUTING.md` without requesting additional confirmation.
- After committing, report the commit hash, commit message, changed files, and statistics for user review.
- If the staging area contains clearly unrelated changes or changes with ambiguous scope, stop and ask the user before committing.

## Frontend Design

- Frontend implementations must be polished and visually appealing.
- Avoid stereotypical AI-style blue or purple gradients.
- Prefer Naive UI and Tailwind CSS for page layout and styling.
- Account for light, dark, and custom themes. Use the existing theme tokens and allow room for both Chinese and English labels.

## Prohibited Content

- Never record passwords in `AGENTS.md`.
