package todo_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	portsmocks "github.com/kadirdeniz/golang-base-project/test/mocks/core/ports"
)

func TestService_Delete(t *testing.T) {
	t.Parallel()

	t.Run("passes the id to the repository", func(t *testing.T) {
		t.Parallel()

		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Delete(t.Context(), "todo-id").Return(nil).Once()

		err := todo.NewService(todos).Delete(t.Context(), "todo-id")

		require.NoError(t, err)
	})

	t.Run("returns a repository error unchanged", func(t *testing.T) {
		t.Parallel()

		errDB := errors.New("db down")
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Delete(t.Context(), "todo-id").Return(errDB).Once()

		err := todo.NewService(todos).Delete(t.Context(), "todo-id")

		require.Same(t, errDB, err)
	})
}
