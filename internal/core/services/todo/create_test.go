package todo_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	portsmocks "github.com/kadirdeniz/golang-base-project/test/mocks/core/ports"
)

func TestService_Create(t *testing.T) {
	t.Parallel()

	t.Run("stores a new open todo with the trimmed title and returns what the repository stored", func(t *testing.T) {
		t.Parallel()

		now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
		stored := entities.Todo{ID: "stored-id", Title: "Buy milk", CreatedAt: now, UpdatedAt: now}
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Create(mock.Anything, mock.MatchedBy(func(got entities.Todo) bool {
			return got.Title == "Buy milk" && got.ID != "" && got.CompletedAt.IsZero()
		})).Return(stored, nil).Once()

		got, err := todo.NewService(todos).Create(t.Context(), todo.CreateInput{Title: "  Buy milk "})

		require.NoError(t, err)
		require.Equal(t, stored, got)
	})

	t.Run("returns a repository error unchanged", func(t *testing.T) {
		t.Parallel()

		errDB := errors.New("db down")
		todos := portsmocks.NewTodoRepository(t)
		todos.EXPECT().Create(mock.Anything, mock.MatchedBy(func(got entities.Todo) bool {
			return got.Title == "Buy milk"
		})).Return(entities.Todo{}, errDB).Once()

		_, err := todo.NewService(todos).Create(t.Context(), todo.CreateInput{Title: "Buy milk"})

		require.Same(t, errDB, err)
	})
}
