package todo

import "time"

type schema struct {
	ID          string     `db:"id"`
	Title       string     `db:"title"`
	CompletedAt *time.Time `db:"completed_at"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}
