// Package repository contains the database-access layer.
//
// Each method takes a context.Context for cancellation, returns domain
// `model.Todo` values (never raw rows), and wraps pgx errors with %w so
// callers can use errors.Is/As where useful (e.g. ErrNotFound).
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tejeshwarsingh/todo/internal/model"
)

// ErrNotFound is returned when a lookup-by-id finds zero rows.
//
// Handlers compare against this with errors.Is to map to HTTP 404 without
// leaking the underlying SQL state.
var ErrNotFound = errors.New("todo not found")

// TodoRepository is the only type allowed to talk to the todos table.
type TodoRepository struct {
	pool *pgxpool.Pool
}

// NewTodoRepository wires a repository against the given connection pool.
func NewTodoRepository(pool *pgxpool.Pool) *TodoRepository {
	return &TodoRepository{pool: pool}
}

// columns is the canonical column list used by every SELECT/RETURNING so the
// scan order in scanTodo stays correct.
const columns = "id, title, completed, created_at, updated_at"

// Create inserts a new todo with the given title and returns the persisted
// row (id, timestamps populated by the DB). Title is assumed pre-validated
// by the caller; the column's CHECK constraint is a defense-in-depth backstop.
func (r *TodoRepository) Create(ctx context.Context, title string) (model.Todo, error) {
	const q = `INSERT INTO todos (title) VALUES ($1) RETURNING ` + columns

	t, err := scanTodo(r.pool.QueryRow(ctx, q, title))
	if err != nil {
		return model.Todo{}, fmt.Errorf("insert todo: %w", err)
	}
	return t, nil
}

// Toggle flips the `completed` flag on the given todo and bumps updated_at.
// Returns the post-update row so handlers can re-render the item with the
// new state. If no row exists with the given id, ErrNotFound is returned.
func (r *TodoRepository) Toggle(ctx context.Context, id int64) (model.Todo, error) {
	const q = `UPDATE todos
	           SET completed = NOT completed, updated_at = NOW()
	           WHERE id = $1
	           RETURNING ` + columns

	t, err := scanTodo(r.pool.QueryRow(ctx, q, id))
	if err != nil {
		return model.Todo{}, translateNoRows(fmt.Errorf("toggle todo %d: %w", id, err))
	}
	return t, nil
}

// Delete removes the todo with the given id. Returns ErrNotFound if no row
// matched so the handler can map cleanly to HTTP 404.
func (r *TodoRepository) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM todos WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete todo %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CountAll returns the number of rows in todos. Used by the delete handler
// to decide whether to send the empty-state partial back to HTMX after
// removing the last item (spec 006, Option A).
func (r *TodoRepository) CountAll(ctx context.Context) (int64, error) {
	const q = `SELECT COUNT(*) FROM todos`
	var n int64
	if err := r.pool.QueryRow(ctx, q).Scan(&n); err != nil {
		return 0, fmt.Errorf("count todos: %w", err)
	}
	return n, nil
}

// List returns every todo ordered newest-first. Empty list is not an error.
func (r *TodoRepository) List(ctx context.Context) ([]model.Todo, error) {
	const q = `SELECT ` + columns + ` FROM todos ORDER BY created_at DESC, id DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("query todos: %w", err)
	}
	defer rows.Close()

	todos := make([]model.Todo, 0)
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}
		todos = append(todos, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate todos: %w", err)
	}
	return todos, nil
}

// scanTodo decodes a row whose columns are in `columns` order. We use a
// minimal interface so the same function works for pgx.Rows and pgx.Row.
type scanner interface {
	Scan(dest ...any) error
}

func scanTodo(s scanner) (model.Todo, error) {
	var t model.Todo
	if err := s.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return model.Todo{}, err
	}
	return t, nil
}

// translateNoRows converts pgx's ErrNoRows into our public ErrNotFound so
// repository callers don't have to import pgx just to handle 404s.
func translateNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
