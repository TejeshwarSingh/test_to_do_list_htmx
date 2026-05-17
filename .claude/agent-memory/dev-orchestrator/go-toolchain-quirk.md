---
name: go-toolchain-quirk
description: On this host /snap/bin/go is a snap symlink that produces no stdout in this shell; use /snap/go/current/bin/go directly.
metadata:
  type: project
---

`/snap/bin/go` is a symlink to `/usr/bin/snap`. When invoked from this harness's bash environment, every Go command returns exit 0 but produces no output, which makes debugging build failures impossible.

**Why:** Snap's wrapper interacts badly with how Bash tool calls are sandboxed/captured here — likely a TTY/pipe issue. The real Go toolchain is intact at `/snap/go/current/bin/go`.

**How to apply:** Prepend `export PATH=/snap/go/current/bin:/home/ts/go/bin:$PATH;` (or use absolute path `/snap/go/current/bin/go`) for every Bash invocation that runs `go`, `templ`, `goose`, etc. `/home/ts/go/bin` is where `go install` puts third-party CLIs like templ. Verify the toolchain works at the start of a session with `go version` — if it returns no output, the snap symlink is in play.
