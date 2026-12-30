package todo

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/params"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/patch"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
	defaultListSort  = "-createdAt"
	cursorVersion    = 1
)

var errNullPatch = errors.New("a merge patch must be a JSON object")

var listSorts = map[string]ports.TodoSort{
	"-createdAt": ports.TodoSortCreatedAtDesc,
	"createdAt":  ports.TodoSortCreatedAtAsc,
	"title":      ports.TodoSortTitleAsc,
	"-title":     ports.TodoSortTitleDesc,
}

var completionFilters = map[string]bool{
	"true":  true,
	"false": false,
}

type CreateRequest struct {
	Title string `json:"title" validate:"required,notblank,nocontrol,max=200"`
}

type UpdateRequest struct {
	Title     patch.Field[string] `json:"title" swaggertype:"string" maxLength:"200"`
	Completed patch.Field[bool]   `json:"completed" swaggertype:"boolean"`
}

type updateRequest UpdateRequest

type updateTitle struct {
	Title string `json:"title" validate:"required,notblank,nocontrol,max=200"`
}

type Response struct {
	ID        string    `json:"id" format:"uuid"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}

type ListResponse struct {
	Items      []Response `json:"items"`
	NextCursor *string    `json:"nextCursor" extensions:"nullable"`
}

type listRequest struct {
	sort      string
	completed *bool
	limit     int
	cursor    *cursor
}

type cursor struct {
	Version   int       `json:"v"`
	Sort      string    `json:"sort"`
	Completed *bool     `json:"completed,omitzero"`
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt,omitzero"`
	Title     string    `json:"title,omitzero"`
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

func (r *UpdateRequest) toInput(validator fiber.StructValidator) (coretodo.UpdateInput, error) {
	var nulls validation.Errors
	if r.Title.Null {
		nulls = append(nulls, validation.FieldError{Path: []string{"title"}, Code: "required"})
	}
	if r.Completed.Null {
		nulls = append(nulls, validation.FieldError{Path: []string{"completed"}, Code: "required"})
	}
	if len(nulls) > 0 {
		return coretodo.UpdateInput{}, nulls
	}

	var input coretodo.UpdateInput
	if r.Title.Set {
		if err := validator.Validate(updateTitle{Title: r.Title.Value}); err != nil {
			return coretodo.UpdateInput{}, err
		}
		input.Title = &r.Title.Value
	}
	if r.Completed.Set {
		input.Completed = &r.Completed.Value
	}

	return input, nil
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

func readListRequest(values *params.Values) listRequest {
	req := listRequest{sort: defaultListSort, limit: defaultListLimit}

	if value, ok := values.Get("limit"); ok {
		limit, err := strconv.Atoi(value)
		switch {
		case errors.Is(err, strconv.ErrRange) && limit > 0:
			req.limit = maxListLimit
		case err != nil || limit < 1:
			values.Invalid("limit")
		default:
			req.limit = min(limit, maxListLimit)
		}
	}

	if value, ok := values.Get("sort"); ok {
		if _, known := listSorts[value]; known {
			req.sort = value
		} else {
			values.Invalid("sort")
		}
	}

	if value, ok := values.Get("completed"); ok {
		if completed, known := completionFilters[value]; known {
			req.completed = &completed
		} else {
			values.Invalid("completed")
		}
	}

	if value, ok := values.Get("cursor"); ok {
		var c cursor
		if err := params.DecodeCursor(value, &c); err == nil && c.valid() {
			req.cursor = &c
		} else {
			values.Invalid("cursor")
		}
	}

	return req
}

func (r listRequest) toQuery() (ports.TodoListQuery, error) {
	query := ports.TodoListQuery{Sort: listSorts[r.sort], Completed: r.completed, Limit: r.limit}
	if r.cursor == nil {
		return query, nil
	}

	if !r.cursor.matches(r.sort, r.completed) {
		return ports.TodoListQuery{}, params.ErrCursorMismatch
	}
	query.After = &ports.TodoPosition{ID: r.cursor.ID, CreatedAt: r.cursor.CreatedAt, Title: r.cursor.Title}

	return query, nil
}

func (r listRequest) toListResponse(page ports.TodoPage) (ListResponse, error) {
	items := make([]Response, 0, len(page.Items))
	for _, t := range page.Items {
		items = append(items, toResponse(t))
	}
	if page.Next == nil {
		return ListResponse{Items: items}, nil
	}

	position := cursor{
		Version:   cursorVersion,
		Sort:      r.sort,
		Completed: r.completed,
		ID:        page.Next.ID,
	}
	if sort := listSorts[r.sort]; sort == ports.TodoSortTitleAsc || sort == ports.TodoSortTitleDesc {
		position.Title = page.Next.Title
	} else {
		position.CreatedAt = page.Next.CreatedAt
	}

	next, err := params.EncodeCursor(position)
	if err != nil {
		return ListResponse{}, err
	}

	return ListResponse{Items: items, NextCursor: &next}, nil
}

func (c cursor) valid() bool {
	id, err := uuid.Parse(c.ID)
	if c.Version != cursorVersion || err != nil || id.String() != c.ID {
		return false
	}

	sort, known := listSorts[c.Sort]
	if !known {
		return false
	}
	if sort == ports.TodoSortTitleAsc || sort == ports.TodoSortTitleDesc {
		return c.Title != "" && !strings.ContainsFunc(c.Title, unicode.IsControl)
	}

	return !c.CreatedAt.IsZero()
}

func (c cursor) matches(sort string, completed *bool) bool {
	if c.Sort != sort {
		return false
	}
	if c.Completed == nil || completed == nil {
		return c.Completed == completed
	}

	return *c.Completed == *completed
}
