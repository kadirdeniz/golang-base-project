//go:build integration

package todo_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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

func TestRepository_List(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	at := func(v time.Time) *time.Time { return &v }
	ptr := func(v bool) *bool { return &v }
	id := func(n int) string { return fmt.Sprintf("00000000-0000-7000-8000-%012d", n) }
	seeds := []struct {
		id          string
		title       string
		createdAt   time.Time
		completedAt *time.Time
	}{
		{id: id(1), title: "apple", createdAt: base.Add(time.Hour)},
		{id: id(2), title: "Çay", createdAt: base.Add(time.Hour)},
		{id: id(9), title: "ılık", createdAt: base.Add(2 * time.Hour), completedAt: at(base.Add(150 * time.Minute))},
		{id: id(3), title: "apple", createdAt: base.Add(3 * time.Hour)},
		{id: id(8), title: "İzmir", createdAt: base.Add(4 * time.Hour), completedAt: at(base.Add(270 * time.Minute))},
		{id: id(6), title: "Zebra", createdAt: base.Add(5 * time.Hour)},
		{id: id(5), title: "banana", createdAt: base.Add(5 * time.Hour)},
		{id: id(7), title: "istanbul", createdAt: base.Add(6 * time.Hour), completedAt: at(base.Add(390 * time.Minute))},
		{id: id(4), title: "Zebra", createdAt: base.Add(7 * time.Hour)},
	}
	seed := func(t *testing.T) *pgxpool.Pool {
		t.Helper()

		pool := postgres.Pool(t)
		for _, s := range seeds {
			_, err := pool.Exec(t.Context(),
				`INSERT INTO todos (id, title, completed_at, created_at) VALUES ($1, $2, $3, $4)`,
				s.id, s.title, s.completedAt, s.createdAt,
			)
			require.NoError(t, err)
		}

		return pool
	}
	pageThrough := func(t *testing.T, repo *tododb.Repository, query ports.TodoListQuery) []ports.TodoPage {
		t.Helper()

		var pages []ports.TodoPage
		for range len(seeds) + 1 {
			page, err := repo.List(t.Context(), query)
			require.NoError(t, err)
			pages = append(pages, page)
			if page.Next == nil {
				return pages
			}
			query.After = page.Next
		}
		require.FailNow(t, "the pages never end", "limit %d", query.Limit)

		return nil
	}
	idsOf := func(pages []ports.TodoPage) []string {
		var ids []string
		for _, page := range pages {
			for _, todo := range page.Items {
				ids = append(ids, todo.ID)
			}
		}

		return ids
	}

	t.Run("pages through every sort without skipping or repeating a todo", func(t *testing.T) {
		t.Parallel()

		byCreatedAt := func(todo entities.Todo) ports.TodoPosition {
			return ports.TodoPosition{ID: todo.ID, CreatedAt: todo.CreatedAt}
		}
		byTitle := func(todo entities.Todo) ports.TodoPosition {
			return ports.TodoPosition{ID: todo.ID, Title: todo.Title}
		}
		tests := []struct {
			name     string
			sort     ports.TodoSort
			orderBy  string
			position func(entities.Todo) ports.TodoPosition
		}{
			{
				name:     "newest first",
				sort:     ports.TodoSortCreatedAtDesc,
				orderBy:  `created_at DESC, id DESC`,
				position: byCreatedAt,
			},
			{
				name:     "oldest first",
				sort:     ports.TodoSortCreatedAtAsc,
				orderBy:  `created_at ASC, id ASC`,
				position: byCreatedAt,
			},
			{
				name:     "title ascending",
				sort:     ports.TodoSortTitleAsc,
				orderBy:  `title COLLATE "und-x-icu" ASC, id ASC`,
				position: byTitle,
			},
			{
				name:     "title descending",
				sort:     ports.TodoSortTitleDesc,
				orderBy:  `title COLLATE "und-x-icu" DESC, id DESC`,
				position: byTitle,
			},
		}
		filters := []struct {
			completed *bool
			where     string
		}{
			{where: `TRUE`},
			{completed: ptr(true), where: `completed_at IS NOT NULL`},
			{completed: ptr(false), where: `completed_at IS NULL`},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				pool := seed(t)
				repo := tododb.NewRepository(pool)

				for _, f := range filters {
					rows, err := pool.Query(t.Context(), `SELECT id FROM todos WHERE `+f.where+` ORDER BY `+tt.orderBy)
					require.NoError(t, err)
					want, err := pgx.CollectRows(rows, pgx.RowTo[string])
					require.NoError(t, err)

					for _, limit := range []int{1, 2, 4} {
						pages := pageThrough(t, repo, ports.TodoListQuery{Sort: tt.sort, Completed: f.completed, Limit: limit})

						require.Equal(t, want, idsOf(pages), "%s, limit %d", f.where, limit)
						for i, page := range pages[:len(pages)-1] {
							require.Len(t, page.Items, limit, "%s, limit %d, page %d", f.where, limit, i)
							require.Equal(t, tt.position(page.Items[limit-1]), *page.Next, "%s, limit %d, page %d", f.where, limit, i)
						}
						require.NotEmpty(t, pages[len(pages)-1].Items, "%s, limit %d", f.where, limit)
						require.Nil(t, pages[len(pages)-1].Next, "%s, limit %d", f.where, limit)
					}
				}
			})
		}
	})

	t.Run("filters by completion", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			completed *bool
			want      []int
		}{
			{name: "completed todos", completed: ptr(true), want: []int{2, 4, 7}},
			{name: "open todos", completed: ptr(false), want: []int{0, 1, 3, 5, 6, 8}},
			{name: "every todo", want: []int{0, 1, 2, 3, 4, 5, 6, 7, 8}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				pool := seed(t)
				want := make([]string, len(tt.want))
				for i, seeded := range tt.want {
					want[i] = seeds[seeded].id
				}

				pages := pageThrough(t, tododb.NewRepository(pool), ports.TodoListQuery{Completed: tt.completed, Limit: 2})

				require.ElementsMatch(t, want, idsOf(pages))
			})
		}
	})

	t.Run("has an index for every sort and the ICU collation on title", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)

		rows, err := pool.Query(t.Context(), "SELECT indexname FROM pg_indexes WHERE tablename = 'todos' ORDER BY indexname")
		require.NoError(t, err)
		indexes, err := pgx.CollectRows(rows, pgx.RowTo[string])
		require.NoError(t, err)
		require.Contains(t, indexes, "todos_created_at_id_idx")
		require.Contains(t, indexes, "todos_title_id_idx")

		var collation string
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT collation_name FROM information_schema.columns WHERE table_name = 'todos' AND column_name = 'title'").Scan(&collation))
		require.Equal(t, "und-x-icu", collation)
	})

	t.Run("returns an empty page with no next position for no todos", func(t *testing.T) {
		t.Parallel()

		page, err := tododb.NewRepository(postgres.Pool(t)).List(t.Context(), ports.TodoListQuery{Limit: 20})

		require.NoError(t, err)
		require.NotNil(t, page.Items)
		require.Empty(t, page.Items)
		require.Nil(t, page.Next)
	})

	t.Run("returns times in UTC", func(t *testing.T) {
		t.Parallel()

		pool := seed(t)

		page, err := tododb.NewRepository(pool).List(t.Context(), ports.TodoListQuery{Completed: ptr(true), Limit: 20})

		require.NoError(t, err)
		require.Len(t, page.Items, 3)
		for _, todo := range page.Items {
			require.Equal(t, time.UTC, todo.CreatedAt.Location())
			require.Equal(t, time.UTC, todo.UpdatedAt.Location())
			require.Equal(t, time.UTC, todo.CompletedAt.Location())
		}
	})

	t.Run("returns an error for an unknown sort", func(t *testing.T) {
		t.Parallel()

		_, err := tododb.NewRepository(postgres.Pool(t)).List(t.Context(), ports.TodoListQuery{Sort: ports.TodoSort(99), Limit: 20})

		require.EqualError(t, err, "unknown todo sort 99")
	})

	t.Run("returns an error for a limit below 1", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			limit int
			want  string
		}{
			{name: "zero", limit: 0, want: "todo list limit 0 is below 1"},
			{name: "a negative limit", limit: -1, want: "todo list limit -1 is below 1"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				_, err := tododb.NewRepository(seed(t)).List(t.Context(), ports.TodoListQuery{Limit: tt.limit})

				require.EqualError(t, err, tt.want)
			})
		}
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
