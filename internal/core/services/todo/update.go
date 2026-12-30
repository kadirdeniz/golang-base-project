package todo

import (
	"context"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
)

type UpdateInput struct {
	Title     *string
	Completed *bool
}

func (s *Service) Update(ctx context.Context, id string, input UpdateInput) (entities.Todo, error) {
	patch := ports.TodoPatch{Completed: input.Completed}
	if input.Title != nil {
		title := entities.Todo{}.WithTitle(*input.Title).Title
		patch.Title = &title
	}
	return s.todos.Update(ctx, id, patch)
}
