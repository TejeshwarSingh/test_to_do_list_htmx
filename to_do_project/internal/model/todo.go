// Package model holds the domain types shared across handlers, services, and
// repositories. Types here should be plain data — no methods that depend on
// I/O, no struct tags for third-party libraries beyond the standard library.
package model

import "time"

// Todo is a single to-do entry as stored in the `todos` table.
//
// Field order mirrors the column order in the migration so the mapping in
// the repository (scan via positional column list) is easy to keep in sync.
type Todo struct {
	ID        int64
	Title     string
	Completed bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
