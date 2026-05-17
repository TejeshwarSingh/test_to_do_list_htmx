package todo

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tejeshwarsingh/todo/internal/model"
)

// TestListEmpty checks the empty-state copy is exactly the string the spec's
// acceptance criteria refer to ("No todos yet. Add one above!"). The string
// is asserted verbatim so a future refactor doesn't accidentally change UX.
func TestListEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := List(nil).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "No todos yet. Add one above!") {
		t.Errorf("missing empty-state message; got: %s", out)
	}
	if !strings.Contains(out, `id="todo-list"`) {
		t.Errorf("missing #todo-list anchor; got: %s", out)
	}
}

// TestListRendersAllItems verifies the list renders one <li> per todo and
// applies the line-through class only to completed items.
func TestListRendersAllItems(t *testing.T) {
	now := time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC)
	todos := []model.Todo{
		{ID: 1, Title: "open task", Completed: false, CreatedAt: now, UpdatedAt: now},
		{ID: 2, Title: "done task", Completed: true, CreatedAt: now, UpdatedAt: now},
	}

	var buf bytes.Buffer
	if err := List(todos).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, `id="todo-1"`) || !strings.Contains(out, `id="todo-2"`) {
		t.Errorf("missing per-todo li anchors; got: %s", out)
	}
	if !strings.Contains(out, "open task") || !strings.Contains(out, "done task") {
		t.Errorf("missing todo titles; got: %s", out)
	}
	// The completed item should have line-through; the open one should not.
	// We assert the substring `line-through">done task` to bind the class
	// to the right title.
	if !strings.Contains(out, `line-through select-none">done task`) {
		t.Errorf("completed todo missing strikethrough; got: %s", out)
	}
	if strings.Contains(out, `line-through select-none">open task`) {
		t.Errorf("open todo should not have strikethrough; got: %s", out)
	}
}
