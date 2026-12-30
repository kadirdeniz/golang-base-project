package entities_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

func TestNewTodo(t *testing.T) {
	t.Parallel()

	t.Run("has a UUID v7 id and is open", func(t *testing.T) {
		t.Parallel()

		todo := entities.NewTodo()

		id, err := uuid.Parse(todo.ID)
		require.NoError(t, err)
		require.Equal(t, uuid.Version(7), id.Version())
		require.False(t, todo.Completed())
	})
}

func TestTodo_WithTitle(t *testing.T) {
	t.Parallel()

	t.Run("trims surrounding spaces", func(t *testing.T) {
		t.Parallel()

		require.Equal(t, "Buy milk", entities.NewTodo().WithTitle("  Buy milk \n").Title)
	})
}

func TestTodo_Completed(t *testing.T) {
	t.Parallel()

	t.Run("is true once CompletedAt is set", func(t *testing.T) {
		t.Parallel()

		todo := entities.NewTodo()
		todo.CompletedAt = time.Now()

		require.True(t, todo.Completed())
	})
}
