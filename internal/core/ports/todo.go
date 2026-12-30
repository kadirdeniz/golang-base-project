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

type TodoRepository interface {
	Create(ctx context.Context, t entities.Todo) (entities.Todo, error)
	Get(ctx context.Context, id string) (entities.Todo, error)
	Update(ctx context.Context, id string, patch TodoPatch) (entities.Todo, error)
	Delete(ctx context.Context, id string) error
}
