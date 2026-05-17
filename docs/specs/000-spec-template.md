# Spec Template

Use this template for every feature spec. File naming: `NNN-feature-name.md` (zero-padded number keeps them ordered).

---

# Spec NNN — Feature Name

## Goal
One sentence: what problem does this solve for the user?

## Background
Why now? What depends on this? What does it NOT cover?

## User Stories
- As a [role], I want to [action] so that [benefit].

## Data Model Changes
SQL schema or struct changes. If none, write "None."

## Routes
| Method | Path | Handler | Description |
|--------|------|---------|-------------|
| GET    | /... | ...     | ...         |

## Logging
> Use `log/slog` (stdlib). Log structured errors with `slog.Error("msg", "err", err)`. Info-level events (e.g. "todo created", "todo deleted") with relevant attributes. No `fmt.Println` or `log.Print` in handler/service/repository code.

## UI Behaviour

### Frontend Stack
| Layer | Technology | Role |
|-------|-----------|------|
| Interactivity | [HTMX](https://htmx.org/) | Drives all AJAX interactions (no custom JS) |
| Styling | [Tailwind CSS](https://tailwindcss.com/) | Utility-first CSS classes |
| Components | [Preline UI](https://preline.co/) | Pre-built Tailwind component patterns |

Describe what the user sees and how HTMX drives the interaction (swap targets, triggers, out-of-band updates).

## Acceptance Criteria
- [ ] Criterion 1
- [ ] Criterion 2

## Out of Scope
Explicit list of things this spec does NOT cover (prevents scope creep).
