package todo

import "github.com/kadirdeniz/golang-base-project/internal/core/entities"

func toDomain(row schema) entities.Todo {
	t := entities.Todo{
		ID:        row.ID,
		Title:     row.Title,
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
	if row.CompletedAt != nil {
		t.CompletedAt = row.CompletedAt.UTC()
	}

	return t
}
