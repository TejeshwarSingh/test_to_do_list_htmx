# Specs Index

Specs are implemented in order. Each spec depends on all lower-numbered specs being complete.

| # | Spec | Status | Depends On |
|---|------|--------|------------|
| 000 | [Spec Template](000-spec-template.md) | reference | — |
| 001 | [Project Setup & Scaffolding](001-project-setup.md) | done | — |
| 002 | [Data Model & Migration](002-data-model-and-migration.md) | done | 001 |
| 003 | [List Todos](003-list-todos.md) | done | 002 |
| 004 | [Create Todo](004-create-todo.md) | done | 003 |
| 005 | [Toggle Completion](005-toggle-complete.md) | done | 003 |
| 006 | [Delete Todo](006-delete-todo.md) | done | 003 |

## How to use these specs

1. Pick the next `pending` spec.
2. Read it fully before writing any code.
3. Implement until all acceptance criteria are checked off.
4. Change its status to `done`.
5. Move to the next spec.
