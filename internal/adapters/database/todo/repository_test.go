//go:build integration

package todo_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	tododb "github.com/kadirdeniz/golang-base-project/internal/adapters/database/todo"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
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

func TestRepository_Get(t *testing.T) {
	t.Parallel()

	t.Run("returns the stored todo", func(t *testing.T) {
		t.Parallel()

		repo := tododb.NewRepository(postgres.Pool(t))
		created, err := repo.Create(t.Context(), entities.NewTodo().WithTitle("Buy milk"))
		require.NoError(t, err)

		got, err := repo.Get(t.Context(), created.ID)

		require.NoError(t, err)
		require.Equal(t, created, got)
	})

	t.Run("returns ErrNotFound for a missing id", func(t *testing.T) {
		t.Parallel()

		repo := tododb.NewRepository(postgres.Pool(t))

		_, err := repo.Get(t.Context(), entities.NewTodo().ID)

		require.ErrorIs(t, err, ports.ErrNotFound)
	})
}

func TestRepository_Update(t *testing.T) {
	t.Parallel()

	create := func(t *testing.T) (*tododb.Repository, entities.Todo) {
		t.Helper()

		repo := tododb.NewRepository(postgres.Pool(t))
		created, err := repo.Create(t.Context(), entities.NewTodo().WithTitle("Buy milk"))
		require.NoError(t, err)

		return repo, created
	}
	ptr := func(v bool) *bool { return &v }

	t.Run("changes only the title when only the title is given", func(t *testing.T) {
		t.Parallel()

		repo, created := create(t)
		title := "Buy bread"

		got, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Title: &title})

		require.NoError(t, err)
		require.Equal(t, "Buy bread", got.Title)
		require.Zero(t, got.CompletedAt)
	})

	t.Run("completes a todo with the database time", func(t *testing.T) {
		t.Parallel()

		repo, created := create(t)

		got, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Completed: ptr(true)})

		require.NoError(t, err)
		require.True(t, got.Completed())
		require.WithinDuration(t, time.Now(), got.CompletedAt, time.Second)
		require.Equal(t, "Buy milk", got.Title)
	})

	t.Run("keeps the first completion time when completed again", func(t *testing.T) {
		t.Parallel()

		repo, created := create(t)
		first, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Completed: ptr(true)})
		require.NoError(t, err)

		second, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Completed: ptr(true)})

		require.NoError(t, err)
		require.Equal(t, first.CompletedAt, second.CompletedAt)
	})

	t.Run("clears the completion time when uncompleted", func(t *testing.T) {
		t.Parallel()

		repo, created := create(t)
		_, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Completed: ptr(true)})
		require.NoError(t, err)

		got, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Completed: ptr(false)})

		require.NoError(t, err)
		require.Zero(t, got.CompletedAt)
	})

	t.Run("leaves completion unchanged when completed is absent", func(t *testing.T) {
		t.Parallel()

		repo, created := create(t)
		completed, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Completed: ptr(true)})
		require.NoError(t, err)
		title := "Buy bread"

		got, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Title: &title})

		require.NoError(t, err)
		require.Equal(t, completed.CompletedAt, got.CompletedAt)
	})

	t.Run("moves updated_at on every update, an empty patch included", func(t *testing.T) {
		t.Parallel()

		repo, created := create(t)

		got, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{})

		require.NoError(t, err)
		require.True(t, got.UpdatedAt.After(created.CreatedAt))
		require.Equal(t, created.CreatedAt, got.CreatedAt)
		require.Equal(t, created.Title, got.Title)
	})

	t.Run("returns ErrNotFound for a missing id", func(t *testing.T) {
		t.Parallel()

		repo := tododb.NewRepository(postgres.Pool(t))

		_, err := repo.Update(t.Context(), entities.NewTodo().ID, ports.TodoPatch{})

		require.ErrorIs(t, err, ports.ErrNotFound)
	})

	t.Run("returns times in UTC", func(t *testing.T) {
		t.Parallel()

		repo, created := create(t)

		got, err := repo.Update(t.Context(), created.ID, ports.TodoPatch{Completed: ptr(true)})

		require.NoError(t, err)
		require.Equal(t, time.UTC, got.CreatedAt.Location())
		require.Equal(t, time.UTC, got.UpdatedAt.Location())
		require.Equal(t, time.UTC, got.CompletedAt.Location())
	})
}

func TestRepository_Delete(t *testing.T) {
	t.Parallel()

	t.Run("removes the todo", func(t *testing.T) {
		t.Parallel()

		repo := tododb.NewRepository(postgres.Pool(t))
		created, err := repo.Create(t.Context(), entities.NewTodo().WithTitle("Buy milk"))
		require.NoError(t, err)

		require.NoError(t, repo.Delete(t.Context(), created.ID))

		_, err = repo.Get(t.Context(), created.ID)
		require.ErrorIs(t, err, ports.ErrNotFound)
	})

	t.Run("returns ErrNotFound for a missing id", func(t *testing.T) {
		t.Parallel()

		repo := tododb.NewRepository(postgres.Pool(t))

		err := repo.Delete(t.Context(), entities.NewTodo().ID)

		require.ErrorIs(t, err, ports.ErrNotFound)
	})
}
