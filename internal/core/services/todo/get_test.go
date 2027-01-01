package todo_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	portsmocks "github.com/kadirdeniz/golang-base-project/test/mocks/core/ports"
)

func TestService_Get(t *testing.T) {
	t.Parallel()

	t.Run("returns what the repository returns", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
		stored := entities.Todo{ID: "todo-id", Title: "Buy milk", CreatedAt: now, UpdatedAt: now}
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Get(t.Context(), "todo-id").Return(stored, nil).Once()

		got, err := todo.NewService(todos).Get(t.Context(), "todo-id")

		require.NoError(t, err)
		require.Equal(t, stored, got)
	})

	t.Run("returns a repository error unchanged", func(t *testing.T) {
		t.Parallel()

		errDB := errors.New("db down")
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Get(t.Context(), "todo-id").Return(entities.Todo{}, errDB).Once()

		_, err := todo.NewService(todos).Get(t.Context(), "todo-id")

		require.Same(t, errDB, err)
	})
}
