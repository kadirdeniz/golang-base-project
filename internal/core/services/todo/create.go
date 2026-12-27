package todo

import (
	"context"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

type CreateInput struct {
	Title string
}

func (s *Service) Create(ctx context.Context, input CreateInput) (entities.Todo, error) {
	return s.todos.Create(ctx, entities.NewTodo().WithTitle(input.Title))
}
