package todo

import "github.com/kadirdeniz/golang-base-project/internal/core/entities"

func toDomain(row schema) entities.Todo {
	t := entities.Todo{
		ID:        row.ID,
		Title:     row.Title,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	if row.CompletedAt != nil {
		t.CompletedAt = *row.CompletedAt
	}

	return t
}
