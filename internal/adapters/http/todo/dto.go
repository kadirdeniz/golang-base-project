package todo

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strconv"
	"time"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
)

const (
	defaultListPage  = 1
	defaultListLimit = 20
	maxListLimit     = 100
	defaultListSort  = "createdAt"
)

var errNullPatch = errors.New("a merge patch must be a JSON object")

var listSorts = map[string]listSort{
	"createdAt": {field: ports.TodoSortCreatedAt, order: ports.SortDescending},
	"title":     {field: ports.TodoSortTitle, order: ports.SortAscending},
}

var listOrders = map[string]ports.SortOrder{
	"asc":  ports.SortAscending,
	"desc": ports.SortDescending,
}

var completionFilters = map[string]bool{
	"true":  true,
	"false": false,
}

type todoPath struct {
	ID string `uri:"todoId" validate:"uuid"`
}

type listQuery struct {
	Page      string `query:"page" validate:"omitempty,number,startsnotwith=0"`
	Limit     string `query:"limit" validate:"omitempty,number,startsnotwith=0"`
	Sort      string `query:"sort" validate:"omitempty,oneof=createdAt title"`
	Order     string `query:"order" validate:"omitempty,oneof=asc desc"`
	Completed string `query:"completed" validate:"omitempty,oneof=true false"`
}

type listSort struct {
	field ports.TodoSortField
	order ports.SortOrder
}

type CreateRequest struct {
	Title string `json:"title" validate:"required,notblank,nocontrol,max=200"`
}

type UpdateRequest struct {
	Title     *string `json:"title" validate:"omitnil,notblank,nocontrol,max=200"`
	Completed *bool   `json:"completed"`
}

type updateRequest UpdateRequest

type Response struct {
	ID        string    `json:"id" format:"uuid"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}

type ListResponse struct {
	Items []Response `json:"items"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
	Total int        `json:"total"`
}

func (r *UpdateRequest) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() == jsontext.KindNull {
		if _, err := dec.ReadToken(); err != nil {
			return err
		}

		return errNullPatch
	}

	return json.UnmarshalDecode(dec, (*updateRequest)(r))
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

func (q listQuery) page() (int, bool) {
	if q.Page == "" {
		return defaultListPage, true
	}

	page, err := strconv.Atoi(q.Page)

	return page, err == nil
}

func (q listQuery) toQuery(page int) ports.TodoListQuery {
	sort := listSorts[defaultListSort]
	if q.Sort != "" {
		sort = listSorts[q.Sort]
	}
	if q.Order != "" {
		sort.order = listOrders[q.Order]
	}

	query := ports.TodoListQuery{Sort: sort.field, Order: sort.order, Page: page, Limit: defaultListLimit}
	if q.Completed != "" {
		completed := completionFilters[q.Completed]
		query.Completed = &completed
	}
	if q.Limit != "" {
		limit, err := strconv.Atoi(q.Limit)
		if errors.Is(err, strconv.ErrRange) {
			limit = maxListLimit
		}
		query.Limit = min(limit, maxListLimit)
	}

	return query
}

func toListResponse(query ports.TodoListQuery, page ports.TodoPage) ListResponse {
	items := make([]Response, 0, len(page.Items))
	for _, t := range page.Items {
		items = append(items, toResponse(t))
	}

	return ListResponse{Items: items, Page: query.Page, Limit: query.Limit, Total: page.Total}
}
