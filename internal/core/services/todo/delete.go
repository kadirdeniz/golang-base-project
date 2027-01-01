package todo

import "context"

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.todos.Delete(ctx, id)
}
