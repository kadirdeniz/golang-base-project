package todo

import "time"

type CreateRequest struct {
	Title string `json:"title" validate:"required,notblank,nocontrol,max=200"`
}

type Response struct {
	ID        string    `json:"id" format:"uuid"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}
