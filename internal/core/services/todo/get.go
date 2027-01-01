package todo

import (
	"context"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

func (s *Service) Get(ctx context.Context, id string) (entities.Todo, error) {
	return s.todos.Get(ctx, id)
}
