package todo_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	"github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	portsmocks "github.com/kadirdeniz/golang-base-project/test/mocks/core/ports"
)

func TestService_Update(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	stored := entities.Todo{ID: "todo-id", Title: "Buy milk", CreatedAt: now, UpdatedAt: now}

	t.Run("trims the title before it reaches the repository", func(t *testing.T) {
		t.Parallel()

		title := "  Buy milk "
		trimmed := "Buy milk"
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Update(t.Context(), "todo-id", ports.TodoPatch{Title: &trimmed}).Return(stored, nil).Once()

		got, err := todo.NewService(todos).Update(t.Context(), "todo-id", todo.UpdateInput{Title: &title})

		require.NoError(t, err)
		require.Equal(t, stored, got)
	})

	t.Run("passes completed through", func(t *testing.T) {
		t.Parallel()

		completed := true
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Update(t.Context(), "todo-id", ports.TodoPatch{Completed: &completed}).Return(stored, nil).Once()

		got, err := todo.NewService(todos).Update(t.Context(), "todo-id", todo.UpdateInput{Completed: &completed})

		require.NoError(t, err)
		require.Equal(t, stored, got)
	})

	t.Run("passes an empty input as an empty patch", func(t *testing.T) {
		t.Parallel()

		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Update(t.Context(), "todo-id", ports.TodoPatch{}).Return(stored, nil).Once()

		got, err := todo.NewService(todos).Update(t.Context(), "todo-id", todo.UpdateInput{})

		require.NoError(t, err)
		require.Equal(t, stored, got)
	})

	t.Run("returns a repository error unchanged", func(t *testing.T) {
		t.Parallel()

		errDB := errors.New("db down")
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Update(t.Context(), "todo-id", ports.TodoPatch{}).Return(entities.Todo{}, errDB).Once()

		_, err := todo.NewService(todos).Update(t.Context(), "todo-id", todo.UpdateInput{})

		require.Same(t, errDB, err)
	})
}
