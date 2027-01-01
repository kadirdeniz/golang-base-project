package todo_test

import (
	"errors"
	nethttp "net/http"
	"strconv"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	httptodo "github.com/kadirdeniz/golang-base-project/internal/adapters/http/todo"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
	todomocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/todo"
)

const storedTodoJSON = `{"id":"01940000-0000-7000-8000-000000000000","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`

func listTodos(t *testing.T, service httptodo.Service, query string) fibertest.Reply {
	t.Helper()

	return send(t, service, nethttp.MethodGet, "/api/v1/todos"+query, "", "")
}

func TestList(t *testing.T) {
	t.Parallel()

	defaults := ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: 1, Limit: 20}

	t.Run("uses page 1, limit 20 and the newest first by default", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, defaults).Return(ports.TodoPage{Items: []entities.Todo{storedTodo()}, Total: 1}, nil).Once()

		resp := listTodos(t, service, "")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, fiber.MIMEApplicationJSONCharsetUTF8, resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"items":[`+storedTodoJSON+`],"page":1,"limit":20,"total":1}`, resp.Body)
	})

	t.Run("passes the parameters on as the core query", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			query string
			want  ports.TodoListQuery
		}{
			{name: "createdAt in its default order", query: "?sort=createdAt", want: defaults},
			{name: "title in its default order", query: "?sort=title", want: ports.TodoListQuery{Sort: ports.TodoSortTitle, Order: ports.SortAscending, Page: 1, Limit: 20}},
			{name: "createdAt in the order sent", query: "?sort=createdAt&order=asc", want: ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortAscending, Page: 1, Limit: 20}},
			{name: "title in the order sent", query: "?sort=title&order=desc", want: ports.TodoListQuery{Sort: ports.TodoSortTitle, Order: ports.SortDescending, Page: 1, Limit: 20}},
			{name: "completed todos", query: "?completed=true", want: ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Completed: new(true), Page: 1, Limit: 20}},
			{name: "open todos", query: "?completed=false", want: ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Completed: new(false), Page: 1, Limit: 20}},
			{name: "the page and the limit sent", query: "?page=3&limit=5", want: ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: 3, Limit: 5}},
			{name: "a zero page and limit as absent", query: "?page=0&limit=0", want: defaults},
			{name: "an unknown parameter ignored", query: "?complted=true", want: defaults},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, tt.want).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				resp := listTodos(t, service, tt.query)

				require.Equal(t, nethttp.StatusOK, resp.StatusCode)
				require.JSONEq(t, `{"items":[],"page":`+strconv.Itoa(tt.want.Page)+`,"limit":`+strconv.Itoa(tt.want.Limit)+`,"total":0}`, resp.Body)
			})
		}
	})

	t.Run("answers the items with the page, the limit and the total", func(t *testing.T) {
		t.Parallel()

		completed := entities.Todo{
			ID:          "01940000-0000-7000-8000-000000000001",
			Title:       "Call mom",
			CompletedAt: time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC),
			CreatedAt:   time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC),
			UpdatedAt:   time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC),
		}
		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: 2, Limit: 2}).Return(ports.TodoPage{Items: []entities.Todo{storedTodo(), completed}, Total: 57}, nil).Once()

		resp := listTodos(t, service, "?page=2&limit=2")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"items":[`+storedTodoJSON+`,{"id":"01940000-0000-7000-8000-000000000001","title":"Call mom","completed":true,"createdAt":"2026-12-26T09:00:00Z","updatedAt":"2026-12-28T08:00:00Z"}],"page":2,"limit":2,"total":57}`, resp.Body)
	})

	t.Run("answers an empty items array and the total for a page past the last", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: 9, Limit: 20}).Return(ports.TodoPage{Total: 5}, nil).Once()

		resp := listTodos(t, service, "?page=9")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"items":[],"page":9,"limit":20,"total":5}`, resp.Body)
	})

	t.Run("answers 422 for an invalid parameter without calling the service", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			query     string
			parameter string
		}{
			{query: "?page=-1", parameter: "page"},
			{query: "?page=abc", parameter: "page"},
			{query: "?page=1000001", parameter: "page"},
			{query: "?limit=101", parameter: "limit"},
			{query: "?sort=bad", parameter: "sort"},
			{query: "?order=up", parameter: "order"},
			{query: "?completed=yes", parameter: "completed"},
		}

		for _, tt := range tests {
			t.Run(tt.query, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), tt.query)

				require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
				require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
				require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"parameter":"`+tt.parameter+`","code":"invalid"}]}`, resp.Body)
			})
		}
	})

	t.Run("answers 500 when the service fails", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, defaults).Return(ports.TodoPage{}, errors.New("secret detail")).Once()

		resp := send(t, service, nethttp.MethodGet, "/api/v1/todos", "", "", "Request failed")

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`, resp.Body)
		require.NotContains(t, resp.Body, "secret detail")
	})
}
