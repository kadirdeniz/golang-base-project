package todo

import (
	"context"

	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
)

func (s *Service) List(ctx context.Context, query ports.TodoListQuery) (ports.TodoPage, error) {
	return s.todos.List(ctx, query)
}
