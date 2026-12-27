package entities

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Todo struct {
	ID          string
	Title       string
	CompletedAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTodo() Todo {
	return Todo{ID: uuid.Must(uuid.NewV7()).String()}
}

func (t Todo) WithTitle(title string) Todo {
	t.Title = strings.TrimSpace(title)
	return t
}

func (t Todo) Completed() bool {
	return !t.CompletedAt.IsZero()
}
