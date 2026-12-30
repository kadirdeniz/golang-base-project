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

func TestService_List(t *testing.T) {
	t.Parallel()

	completed := true
	createdAt := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	query := ports.TodoListQuery{
		Sort:      ports.TodoSortTitleAsc,
		Completed: &completed,
		After:     &ports.TodoPosition{ID: "after-id", CreatedAt: createdAt, Title: "Apple"},
		Limit:     20,
	}

	t.Run("passes the query through and returns the page", func(t *testing.T) {
		t.Parallel()

		page := ports.TodoPage{
			Items: []entities.Todo{{ID: "todo-id", Title: "Buy milk", CreatedAt: createdAt, UpdatedAt: createdAt}},
			Next:  &ports.TodoPosition{ID: "todo-id", CreatedAt: createdAt, Title: "Buy milk"},
		}
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().List(t.Context(), query).Return(page, nil).Once()

		got, err := todo.NewService(todos).List(t.Context(), query)

		require.NoError(t, err)
		require.Equal(t, page, got)
	})

	t.Run("returns a repository error unchanged", func(t *testing.T) {
		t.Parallel()

		errDB := errors.New("db down")
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().List(t.Context(), query).Return(ports.TodoPage{}, errDB).Once()

		_, err := todo.NewService(todos).List(t.Context(), query)

		require.Same(t, errDB, err)
	})
}
