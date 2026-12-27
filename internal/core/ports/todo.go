package ports

import (
	"context"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

type TodoRepository interface {
	Create(ctx context.Context, t entities.Todo) (entities.Todo, error)
}
