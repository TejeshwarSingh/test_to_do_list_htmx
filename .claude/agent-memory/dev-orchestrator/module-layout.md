---
name: module-layout
description: Go module root is /to_do_project subfolder, NOT the repo root. Module path is github.com/tejeshwarsingh/todo.
metadata:
  type: project
---

The repo root (`test_to_do_list_htmx/`) only contains CLAUDE.md, docs/, and the `to_do_project/` subfolder. All Go code lives inside `to_do_project/` which is the actual module root (`go.mod` lives there). Module path: `github.com/tejeshwarsingh/todo`.

**Why:** The user set up the repo this way deliberately — `to_do_project/` is described in the task spec as "the Go module root." Probably so the repo root can host non-Go assets (docs, specs, future tooling) cleanly.

**How to apply:** All Go commands must be run from `to_do_project/` (or with `-C to_do_project`). All file paths for new Go files must be absolute paths under `/home/ts/jetworks/GitHub/golang/test_to_do_list_htmx/to_do_project/`. Import paths use the `github.com/tejeshwarsingh/todo/...` prefix. Don't try to `go mod init` at the repo root.
