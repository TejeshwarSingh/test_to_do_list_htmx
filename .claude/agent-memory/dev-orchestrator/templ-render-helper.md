---
name: templ-render-helper
description: All TodoHandler methods route through a private render(c, status, component) helper in internal/handler/todo.go that sets Content-Type + status + calls component.Render.
metadata:
  type: project
---

To avoid duplicating templ→Echo glue in every handler method, `internal/handler/todo.go` defines:

```go
func render(c echo.Context, status int, component templ.Component) error {
    c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
    c.Response().WriteHeader(status)
    return component.Render(c.Request().Context(), c.Response().Writer)
}
```

Plus a method `renderListPartial(c, status)` that re-queries the list and renders `todo.List`.

**Why:** Without this helper, every handler method would repeat 3 lines of Echo/templ wiring. Keeping it small and private avoids leaking templ details into the public API.

**How to apply:** New handler methods that return a templ component should call `render(c, status, component)` rather than wiring headers themselves. New full-list re-renders (e.g. a hypothetical bulk-update endpoint) should use `renderListPartial`. Always set HX-Retarget/HX-Reswap on the response *before* calling render. See [[htmx-empty-state-pattern]].
