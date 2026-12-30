package todo

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	order, ok := listOrders[query.Sort]
	if !ok {
		return ports.TodoPage{}, fmt.Errorf("unknown todo sort %d", query.Sort)
	}
	if query.Limit < 1 {
		return ports.TodoPage{}, fmt.Errorf("todo list limit %d is below 1", query.Limit)
	}

	args := pgx.NamedArgs{"limit": query.Limit + 1}
	var conditions []string
	if query.Completed != nil {
		conditions = append(conditions, completionConditions[*query.Completed])
	}
	if query.After != nil {
		conditions = append(conditions, order.after)
		args["value"] = order.value(*query.After)
		args["id"] = query.After.ID
	}

	sql := `SELECT id, title, completed_at, created_at, updated_at FROM todos`
	if len(conditions) > 0 {
		sql += ` WHERE ` + strings.Join(conditions, ` AND `)
	}
	sql += ` ORDER BY ` + order.orderBy + ` LIMIT @limit`

	rows, _ := database.Conn(ctx, r.pool).Query(ctx, sql, args)
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[schema])
	if err != nil {
		return ports.TodoPage{}, err
	}

	items := make([]entities.Todo, 0, len(found))
	for _, row := range found {
		items = append(items, toDomain(row))
	}
	if len(items) <= query.Limit {
		return ports.TodoPage{Items: items}, nil
	}

	items = items[:query.Limit]

	return ports.TodoPage{Items: items, Next: order.position(items[len(items)-1])}, nil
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

type listOrder struct {
	byTitle bool
	after   string
	orderBy string
}

var listOrders = map[ports.TodoSort]listOrder{
	ports.TodoSortCreatedAtDesc: {after: `(created_at, id) < (@value, @id)`, orderBy: `created_at DESC, id DESC`},
	ports.TodoSortCreatedAtAsc:  {after: `(created_at, id) > (@value, @id)`, orderBy: `created_at ASC, id ASC`},
	ports.TodoSortTitleAsc:      {byTitle: true, after: `(title, id) > (@value, @id)`, orderBy: `title ASC, id ASC`},
	ports.TodoSortTitleDesc:     {byTitle: true, after: `(title, id) < (@value, @id)`, orderBy: `title DESC, id DESC`},
}

var completionConditions = map[bool]string{
	true:  `completed_at IS NOT NULL`,
	false: `completed_at IS NULL`,
}

func (o listOrder) value(position ports.TodoPosition) any {
	if o.byTitle {
		return position.Title
	}

	return position.CreatedAt
}

func (o listOrder) position(t entities.Todo) *ports.TodoPosition {
	if o.byTitle {
		return &ports.TodoPosition{ID: t.ID, Title: t.Title}
	}

	return &ports.TodoPosition{ID: t.ID, CreatedAt: t.CreatedAt}
}
