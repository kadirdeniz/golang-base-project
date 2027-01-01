package ports

import (
	"context"
	"errors"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

var ErrNotFound = errors.New("not found")

type TodoPatch struct {
	Title     *string
	Completed *bool
}

type TodoSortField string

const (
	TodoSortCreatedAt TodoSortField = "createdAt"
	TodoSortTitle     TodoSortField = "title"
)

type SortOrder string

const (
	SortAscending  SortOrder = "asc"
	SortDescending SortOrder = "desc"
)

type TodoListQuery struct {
	Sort      TodoSortField
	Order     SortOrder
	Completed *bool
	Page      int
	Limit     int
}

type TodoPage struct {
	Items []entities.Todo
	Total int
}

type TodoRepository interface {
	Create(ctx context.Context, t entities.Todo) (entities.Todo, error)
	Get(ctx context.Context, id string) (entities.Todo, error)
	List(ctx context.Context, query TodoListQuery) (TodoPage, error)
	Update(ctx context.Context, id string, patch TodoPatch) (entities.Todo, error)
	Delete(ctx context.Context, id string) error
}
