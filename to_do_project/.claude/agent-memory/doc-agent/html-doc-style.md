---
name: html-doc-style
description: Visual style conventions for standalone HTML documentation files in docs/ — must match project-setup.html exactly
metadata:
  type: reference
---

## Reference file

`/home/ts/jetworks/GitHub/golang/test_to_do_list_htmx/docs/project-setup.html` is the style reference for all HTML docs in this project. New docs must match it exactly.

## Required CSS classes (inline `<style>` block — no external CSS)

```css
.kw   { color: #cba6f7; }                        /* Go/SQL keywords */
.cm   { color: #6c7086; font-style: italic; }    /* comments */
.st   { color: #a6e3a1; }                        /* strings */
.fn   { color: #89b4fa; }                        /* function names */
.ty   { color: #f9e2af; }                        /* types */
.op   { color: #89dceb; }                        /* operators / SQL keywords */
.nu   { color: #fab387; }                        /* numbers */
.flow { background: #0f172a; color: #94a3b8; border-left: 3px solid #6366f1; border-radius: 0 0.5rem 0.5rem 0; }
.checklist li { ... }                             /* checkbox list items */
```

## Code block style

```css
pre { background: #1e1e2e; color: #cdd6f4; border-radius: 0.5rem; padding: 1.25rem 1.5rem; }
```

## Layout structure

1. `<header class="bg-indigo-700 text-white px-6 py-8 shadow-md">` — top banner
2. `<div class="max-w-5xl mx-auto px-4 py-10 lg:flex lg:gap-10">` — outer container
3. `<nav class="sidebar shrink-0 w-56 hidden lg:block text-sm">` — sticky sidebar
4. `<main class="min-w-0 flex-1 space-y-14">` — content area
5. `<footer class="mt-16 border-t border-slate-200 bg-white py-6 text-center text-xs text-slate-400">` — footer

## Numbered step badges (for ordered sections)

```html
<span class="inline-flex items-center justify-center h-8 w-8 rounded-full bg-indigo-600 text-white font-bold text-sm shrink-0">N</span>
```

## CDN dependencies (head only)

```html
<script src="https://cdn.tailwindcss.com"></script>
```
No other external CSS/JS — all styling via inline Tailwind classes and the inline `<style>` block.

## Sidebar sticky behaviour

```css
@media (min-width: 1024px) {
  .sidebar { position: sticky; top: 2rem; max-height: calc(100vh - 4rem); overflow-y: auto; }
}
```

**How to apply:** Copy the `<style>` block and layout skeleton from `project-setup.html` when creating new HTML docs. Do not use external stylesheets or import new CDN resources.
