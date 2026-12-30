//go:build integration

package todo_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	tododb "github.com/kadirdeniz/golang-base-project/internal/adapters/database/todo"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/test/postgres"
)

func TestMain(m *testing.M) {
	time.Local = time.FixedZone("TRT", 3*60*60)
	postgres.Main(m)
}

func TestRepository_Create(t *testing.T) {
	t.Parallel()

	t.Run("stores an open todo and returns the database timestamps", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)
		todo := entities.NewTodo().WithTitle("Buy milk")

		got, err := tododb.NewRepository(pool).Create(t.Context(), todo)

		require.NoError(t, err)
		require.Equal(t, todo.ID, got.ID)
		require.Equal(t, "Buy milk", got.Title)
		require.Zero(t, got.CompletedAt)
		require.WithinDuration(t, time.Now(), got.CreatedAt, time.Second)
		require.Equal(t, got.CreatedAt, got.UpdatedAt)

		var completedAt *time.Time
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT completed_at FROM todos WHERE id = $1", todo.ID).Scan(&completedAt))
		require.Nil(t, completedAt)
	})

	t.Run("stores the completion time of a completed todo", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)
		todo := entities.NewTodo().WithTitle("Buy milk")
		todo.CompletedAt = time.Now().UTC().Truncate(time.Microsecond)

		got, err := tododb.NewRepository(pool).Create(t.Context(), todo)

		require.NoError(t, err)
		require.WithinDuration(t, todo.CompletedAt, got.CompletedAt, time.Microsecond)
	})

	t.Run("returns times in UTC whatever the process time zone", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)
		todo := entities.NewTodo().WithTitle("Buy milk")
		todo.CompletedAt = time.Now().UTC().Truncate(time.Microsecond)

		got, err := tododb.NewRepository(pool).Create(t.Context(), todo)

		require.NoError(t, err)
		require.Equal(t, time.UTC, got.CreatedAt.Location())
		require.Equal(t, time.UTC, got.UpdatedAt.Location())
		require.Equal(t, time.UTC, got.CompletedAt.Location())
	})

	t.Run("returns an error matching context.DeadlineExceeded when the deadline has passed", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)
		expired, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
		defer cancel()

		_, err := tododb.NewRepository(pool).Create(expired, entities.NewTodo().WithTitle("Buy milk"))

		require.ErrorIs(t, err, context.DeadlineExceeded)
	})
}
