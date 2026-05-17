---
name: project-doc-conventions
description: Documentation conventions for this project — spec format, project-setup.html pattern, key file locations, and recurring rules for documenting HTMX/templ/slog
metadata:
  type: project
---

## Spec file format

Specs live in `docs/specs/` numbered `NNN-slug.md`. The established template (see `docs/specs/000-spec-template.md`) uses these sections: Goal, Background, User Stories, Data Model Changes, Routes, Repository, UI Behaviour (with Frontend Stack table), HTMX flow diagram, templ components table, Logging, Acceptance Criteria, Out of Scope.

Status values: Planned | In Progress | Complete. Index at `docs/specs/README.md`.

## project-setup.html

A standalone self-contained HTML file at `docs/project-setup.html`. Uses a single Tailwind CDN `<script>` tag for styling — no other external dependencies. Dark-background `<pre>` blocks for code. Sidebar nav on `lg:` screens. One numbered `<section>` per spec step. Each step contains: Why paragraph, implementation sub-articles, HTMX flow `<pre class="flow">`, and an Acceptance Criteria `<ul class="checklist">`.

**Why:** The user wants a browser-readable guide that documents every step from scratch. It covers all 6 specs (001–006) and the dev workflow.

**How to apply:** If the user asks to update or extend this guide, maintain the same HTML structure, inline colour classes, and `<pre class="flow">` pattern for HTMX flows.

## HTMX documentation rules

Always document: the `hx-*` attributes used, the swap target selector, the swap strategy (`outerHTML` / `innerHTML`), whether the response is a partial or full page, and the HTMX flow as a plain-text diagram showing browser → server → response → DOM update.

## slog logging rules

- JSON handler, initialised once in `main`, injected via constructors.
- `slog.Info` for successful mutations, `slog.Warn` for expected 404s, `slog.Error` for DB failures.
- Error always passed as a structured attribute: `slog.Error("msg", "err", err)` — never interpolated into the message string.
- No `fmt.Println` or `log.Print` in handler/service/repository.

## templ component classification

Always note whether a component is a "full page" (wraps base layout) or a "partial" (fragment returned by HTMX endpoints). `list.templ` is dual-use (full page on initial load, partial on create/delete).
