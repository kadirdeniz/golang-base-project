package ports

import (
	"context"
	"errors"
	"time"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

var ErrNotFound = errors.New("not found")

type TodoPatch struct {
	Title     *string
	Completed *bool
}

type TodoSort int

const (
	TodoSortCreatedAtDesc TodoSort = iota
	TodoSortCreatedAtAsc
	TodoSortTitleAsc
	TodoSortTitleDesc
)

type TodoPosition struct {
	ID        string
	CreatedAt time.Time
	Title     string
}

type TodoListQuery struct {
	Sort      TodoSort
	Completed *bool
	After     *TodoPosition
	Limit     int
}

type TodoPage struct {
	Items []entities.Todo
	Next  *TodoPosition
}

type TodoRepository interface {
	Create(ctx context.Context, t entities.Todo) (entities.Todo, error)
	Get(ctx context.Context, id string) (entities.Todo, error)
	List(ctx context.Context, query TodoListQuery) (TodoPage, error)
	Update(ctx context.Context, id string, patch TodoPatch) (entities.Todo, error)
	Delete(ctx context.Context, id string) error
}
