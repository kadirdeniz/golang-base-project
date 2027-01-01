package todo

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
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

	rows, _ := database.Conn(ctx, r.pool).Query(ctx,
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
	rows, _ := database.Conn(ctx, r.pool).Query(ctx,
		`SELECT id, title, completed_at, created_at, updated_at FROM todos WHERE id = $1`,
		id,
	)

	return collectTodo(rows)
}

func (r *Repository) List(ctx context.Context, query ports.TodoListQuery) (ports.TodoPage, error) {
	orders, ok := listOrders[query.Sort]
	if !ok {
		return ports.TodoPage{}, fmt.Errorf("unknown todo sort field %d", query.Sort)
	}
	orderBy, ok := orders[query.Order]
	if !ok {
		return ports.TodoPage{}, fmt.Errorf("unknown sort order %d", query.Order)
	}
	if query.Page < 1 {
		return ports.TodoPage{}, fmt.Errorf("todo list page %d is below 1", query.Page)
	}
	if query.Limit < 1 {
		return ports.TodoPage{}, fmt.Errorf("todo list limit %d is below 1", query.Limit)
	}

	var where string
	if query.Completed != nil {
		where = ` WHERE ` + completionConditions[*query.Completed]
	}

	conn := database.Conn(ctx, r.pool)
	rows, _ := conn.Query(ctx,
		`SELECT id, title, completed_at, created_at, updated_at FROM todos`+where+` ORDER BY `+orderBy+` LIMIT @limit OFFSET @offset`,
		pgx.NamedArgs{"limit": query.Limit, "offset": pageOffset(query.Page, query.Limit)},
	)
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[schema])
	if err != nil {
		return ports.TodoPage{}, err
	}

	var total int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM todos`+where).Scan(&total); err != nil {
		return ports.TodoPage{}, err
	}

	items := make([]entities.Todo, 0, len(found))
	for _, row := range found {
		items = append(items, toDomain(row))
	}

	return ports.TodoPage{Items: items, Total: total}, nil
}

func (r *Repository) Update(ctx context.Context, id string, patch ports.TodoPatch) (entities.Todo, error) {
	rows, _ := database.Conn(ctx, r.pool).Query(ctx,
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
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `DELETE FROM todos WHERE id = $1`, id)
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

var listOrders = map[ports.TodoSortField]map[ports.SortOrder]string{
	ports.TodoSortCreatedAt: {
		ports.SortAscending:  `created_at ASC, id ASC`,
		ports.SortDescending: `created_at DESC, id DESC`,
	},
	ports.TodoSortTitle: {
		ports.SortAscending:  `title ASC, id ASC`,
		ports.SortDescending: `title DESC, id DESC`,
	},
}

var completionConditions = map[bool]string{
	true:  `completed_at IS NOT NULL`,
	false: `completed_at IS NULL`,
}

func pageOffset(page, limit int) int64 {
	skipped := int64(page - 1)
	if skipped > math.MaxInt64/int64(limit) {
		return math.MaxInt64
	}

	return skipped * int64(limit)
}
