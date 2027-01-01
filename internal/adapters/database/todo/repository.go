package todo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, t entities.Todo) (entities.Todo, error) {
	var completedAt *time.Time
	if !t.CompletedAt.IsZero() {
		completedAt = &t.CompletedAt
	}

	rows, _ := r.pool.Query(ctx,
		`INSERT INTO todos (id, title, completed_at) VALUES ($1, $2, $3) RETURNING id, title, completed_at, created_at, updated_at`,
		t.ID, t.Title, completedAt,
	)

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[schema])
	if err != nil {
		return entities.Todo{}, err
	}

	return toDomain(row), nil
}

func (r *Repository) Get(ctx context.Context, id string) (entities.Todo, error) {
	rows, _ := r.pool.Query(ctx,
		`SELECT id, title, completed_at, created_at, updated_at FROM todos WHERE id = $1`,
		id,
	)

	return collectTodo(rows)
}

func (r *Repository) List(ctx context.Context, query ports.TodoListQuery) (ports.TodoPage, error) {
	args := pgx.NamedArgs{"completed": query.Completed, "limit": query.Limit, "offset": (query.Page - 1) * query.Limit}
	rows, _ := r.pool.Query(ctx,
		`SELECT id, title, completed_at, created_at, updated_at FROM todos`+listFilter+orderBy(query)+` LIMIT @limit OFFSET @offset`,
		args,
	)
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[schema])
	if err != nil {
		return ports.TodoPage{}, err
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM todos`+listFilter, args).Scan(&total); err != nil {
		return ports.TodoPage{}, err
	}

	items := make([]entities.Todo, 0, len(found))
	for _, row := range found {
		items = append(items, toDomain(row))
	}

	return ports.TodoPage{Items: items, Total: total}, nil
}

func (r *Repository) Update(ctx context.Context, id string, patch ports.TodoPatch) (entities.Todo, error) {
	rows, _ := r.pool.Query(ctx,
		`UPDATE todos SET
			title = coalesce($2::text, title),
			completed_at = CASE WHEN $3::boolean IS NULL THEN completed_at WHEN $3::boolean THEN coalesce(completed_at, now()) ELSE NULL END,
			updated_at = now()
		WHERE id = $1
		RETURNING id, title, completed_at, created_at, updated_at`,
		id, patch.Title, patch.Completed,
	)

	return collectTodo(rows)
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM todos WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ports.ErrNotFound
	}

	return nil
}

func collectTodo(rows pgx.Rows) (entities.Todo, error) {
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[schema])
	if errors.Is(err, pgx.ErrNoRows) {
		return entities.Todo{}, ports.ErrNotFound
	}
	if err != nil {
		return entities.Todo{}, err
	}

	return toDomain(row), nil
}

const listFilter = ` WHERE (@completed::boolean IS NULL OR (completed_at IS NOT NULL) = @completed)`

func orderBy(query ports.TodoListQuery) string {
	column := `created_at`
	if query.Sort == ports.TodoSortTitle {
		column = `title`
	}
	direction := ` ASC`
	if query.Order == ports.SortDescending {
		direction = ` DESC`
	}

	return ` ORDER BY ` + column + direction + `, id` + direction
}
