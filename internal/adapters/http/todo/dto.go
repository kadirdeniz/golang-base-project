package todo

import (
	"cmp"
	"time"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
)

type listQuery struct {
	Page      int    `query:"page" validate:"omitempty,min=1,max=1000000"`
	Limit     int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Sort      string `query:"sort" validate:"omitempty,oneof=createdAt title"`
	Order     string `query:"order" validate:"omitempty,oneof=asc desc"`
	Completed *bool  `query:"completed"`
}

type CreateRequest struct {
	Title string `json:"title" validate:"required,notblank,nocontrol,max=200"`
}

type UpdateRequest struct {
	Title     *string `json:"title" validate:"omitnil,notblank,nocontrol,max=200"`
	Completed *bool   `json:"completed"`
}

type Response struct {
	ID        string    `json:"id" binding:"required" format:"uuid"`
	Title     string    `json:"title" binding:"required"`
	Completed bool      `json:"completed" binding:"required"`
	CreatedAt time.Time `json:"createdAt" binding:"required" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" binding:"required" format:"date-time"`
}

type ListResponse struct {
	Items []Response `json:"items" binding:"required"`
	Page  int        `json:"page" binding:"required"`
	Limit int        `json:"limit" binding:"required"`
	Total int        `json:"total" binding:"required"`
}

func (r *UpdateRequest) toInput() coretodo.UpdateInput {
	return coretodo.UpdateInput{Title: r.Title, Completed: r.Completed}
}

func toResponse(t entities.Todo) Response {
	return Response{
		ID:        t.ID,
		Title:     t.Title,
		Completed: t.Completed(),
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}

func (q listQuery) toQuery() ports.TodoListQuery {
	sort := cmp.Or(ports.TodoSortField(q.Sort), ports.TodoSortCreatedAt)
	order := ports.SortDescending
	if sort == ports.TodoSortTitle {
		order = ports.SortAscending
	}

	return ports.TodoListQuery{
		Sort:      sort,
		Order:     cmp.Or(ports.SortOrder(q.Order), order),
		Completed: q.Completed,
		Page:      cmp.Or(q.Page, 1),
		Limit:     cmp.Or(q.Limit, 20),
	}
}

func toListResponse(query ports.TodoListQuery, page ports.TodoPage) ListResponse {
	items := make([]Response, 0, len(page.Items))
	for _, t := range page.Items {
		items = append(items, toResponse(t))
	}

	return ListResponse{Items: items, Page: query.Page, Limit: query.Limit, Total: page.Total}
}
