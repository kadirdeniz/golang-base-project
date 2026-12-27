package todo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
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
