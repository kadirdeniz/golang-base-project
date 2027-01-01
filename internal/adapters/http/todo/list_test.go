package todo_test

import (
	"errors"
	"math"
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

func requireParameterErrors(t *testing.T, resp fibertest.Reply, errs string) {
	t.Helper()

	require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
	require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
	require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":`+errs+`}`, resp.Body)
}

func requireEmptyPage(t *testing.T, resp fibertest.Reply, page, limit int) {
	t.Helper()

	require.Equal(t, nethttp.StatusOK, resp.StatusCode)
	require.JSONEq(t, `{"items":[],"page":`+strconv.Itoa(page)+`,"limit":`+strconv.Itoa(limit)+`,"total":0}`, resp.Body)
}

func TestList(t *testing.T) {
	t.Parallel()

	t.Run("uses page 1, limit 20 and the newest first by default", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: 1, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{storedTodo()}, Total: 1}, nil).Once()

		resp := listTodos(t, service, "")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, fiber.MIMEApplicationJSONCharsetUTF8, resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"items":[`+storedTodoJSON+`],"page":1,"limit":20,"total":1}`, resp.Body)
	})

	t.Run("orders each sort in its default direction without an order", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			sort  string
			field ports.TodoSortField
			order ports.SortOrder
		}{
			{sort: "createdAt", field: ports.TodoSortCreatedAt, order: ports.SortDescending},
			{sort: "title", field: ports.TodoSortTitle, order: ports.SortAscending},
		}

		for _, tt := range tests {
			t.Run(tt.sort, func(t *testing.T) {
				t.Parallel()

				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: tt.field, Order: tt.order, Page: 1, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				requireEmptyPage(t, listTodos(t, service, "?sort="+tt.sort), 1, 20)
			})
		}
	})

	t.Run("uses the order sent", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			query string
			field ports.TodoSortField
			order ports.SortOrder
		}{
			{name: "createdAt ascending", query: "?sort=createdAt&order=asc", field: ports.TodoSortCreatedAt, order: ports.SortAscending},
			{name: "createdAt descending", query: "?sort=createdAt&order=desc", field: ports.TodoSortCreatedAt, order: ports.SortDescending},
			{name: "title ascending", query: "?sort=title&order=asc", field: ports.TodoSortTitle, order: ports.SortAscending},
			{name: "title descending", query: "?sort=title&order=desc", field: ports.TodoSortTitle, order: ports.SortDescending},
			{name: "ascending without a sort", query: "?order=asc", field: ports.TodoSortCreatedAt, order: ports.SortAscending},
			{name: "descending without a sort", query: "?order=desc", field: ports.TodoSortCreatedAt, order: ports.SortDescending},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: tt.field, Order: tt.order, Page: 1, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				requireEmptyPage(t, listTodos(t, service, tt.query), 1, 20)
			})
		}
	})

	t.Run("passes every parameter on", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortTitle, Order: ports.SortDescending, Completed: new(false), Page: 3, Limit: 5}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

		requireEmptyPage(t, listTodos(t, service, "?page=3&limit=5&sort=title&order=desc&completed=false"), 3, 5)
	})

	t.Run("accepts pages", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			page string
			want int
		}{
			{page: "1", want: 1},
			{page: "2", want: 2},
			{page: "9223372036854775807", want: math.MaxInt},
		}

		for _, tt := range tests {
			t.Run(tt.page, func(t *testing.T) {
				t.Parallel()

				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: tt.want, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				requireEmptyPage(t, listTodos(t, service, "?page="+tt.page), tt.want, 20)
			})
		}
	})

	t.Run("rejects invalid pages", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			page string
		}{
			{name: "zero", page: "0"},
			{name: "negative", page: "-1"},
			{name: "not a number", page: "abc"},
			{name: "not an integer", page: "1.5"},
			{name: "with a leading zero", page: "05"},
			{name: "with a plus sign", page: "%2B1"},
			{name: "one too large for an int", page: "9223372036854775808"},
			{name: "far too large for an int", page: "99999999999999999999"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?page="+tt.page)

				requireParameterErrors(t, resp, `[{"parameter":"page","code":"invalid"}]`)
			})
		}
	})

	t.Run("accepts and lowers limits and answers the limit applied", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			limit string
			want  int
		}{
			{limit: "1", want: 1},
			{limit: "100", want: 100},
			{limit: "101", want: 100},
			{limit: "99999999999999999999", want: 100},
		}

		for _, tt := range tests {
			t.Run(tt.limit, func(t *testing.T) {
				t.Parallel()

				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: 1, Limit: tt.want}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				requireEmptyPage(t, listTodos(t, service, "?limit="+tt.limit), 1, tt.want)
			})
		}
	})

	t.Run("rejects invalid limits", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			limit string
		}{
			{name: "zero", limit: "0"},
			{name: "negative", limit: "-1"},
			{name: "not a number", limit: "abc"},
			{name: "not an integer", limit: "1.5"},
			{name: "with a leading zero", limit: "05"},
			{name: "with a plus sign", limit: "%2B1"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?limit="+tt.limit)

				requireParameterErrors(t, resp, `[{"parameter":"limit","code":"invalid"}]`)
			})
		}
	})

	t.Run("rejects an unknown sort", func(t *testing.T) {
		t.Parallel()

		for _, sort := range []string{"updatedAt", "Title", "-createdAt", "-title", "title,createdAt"} {
			t.Run(sort, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?sort="+sort)

				requireParameterErrors(t, resp, `[{"parameter":"sort","code":"invalid"}]`)
			})
		}
	})

	t.Run("rejects an unknown order", func(t *testing.T) {
		t.Parallel()

		for _, order := range []string{"up", "ASC", "Desc", "descending", "-"} {
			t.Run(order, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?order="+order)

				requireParameterErrors(t, resp, `[{"parameter":"order","code":"invalid"}]`)
			})
		}
	})

	t.Run("maps the completed filter", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			query string
			want  *bool
		}{
			{name: "true", query: "?completed=true", want: new(true)},
			{name: "false", query: "?completed=false", want: new(false)},
			{name: "absent", query: "", want: nil},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Completed: tt.want, Page: 1, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				requireEmptyPage(t, listTodos(t, service, tt.query), 1, 20)
			})
		}
	})

	t.Run("rejects completed values other than true and false", func(t *testing.T) {
		t.Parallel()

		for _, completed := range []string{"1", "yes", "TRUE"} {
			t.Run(completed, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?completed="+completed)

				requireParameterErrors(t, resp, `[{"parameter":"completed","code":"invalid"}]`)
			})
		}
	})

	t.Run("rejects an empty or a repeated parameter", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			query     string
			parameter string
		}{
			{name: "an empty page", query: "?page=", parameter: "page"},
			{name: "a repeated page", query: "?page=1&page=2", parameter: "page"},
			{name: "an empty limit", query: "?limit=", parameter: "limit"},
			{name: "a repeated limit", query: "?limit=10&limit=10", parameter: "limit"},
			{name: "an empty sort", query: "?sort", parameter: "sort"},
			{name: "a repeated sort", query: "?sort=title&sort=createdAt", parameter: "sort"},
			{name: "an empty order", query: "?order=", parameter: "order"},
			{name: "a repeated order", query: "?order=asc&order=desc", parameter: "order"},
			{name: "an empty completed", query: "?completed=", parameter: "completed"},
			{name: "a repeated completed", query: "?completed=true&completed=false", parameter: "completed"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), tt.query)

				requireParameterErrors(t, resp, `[{"parameter":"`+tt.parameter+`","code":"invalid"}]`)
			})
		}
	})

	t.Run("rejects unknown parameters", func(t *testing.T) {
		t.Parallel()

		for _, parameter := range []string{"complted", "cursor", "offset"} {
			t.Run(parameter, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?"+parameter+"=1")

				requireParameterErrors(t, resp, `[{"parameter":"`+parameter+`","code":"unknown"}]`)
			})
		}
	})

	t.Run("reports every parameter error sorted", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			query string
			errs  string
		}{
			{
				name:  "an unknown and an invalid parameter",
				query: "?zeta=1&limit=0",
				errs:  `[{"parameter":"limit","code":"invalid"},{"parameter":"zeta","code":"unknown"}]`,
			},
			{
				name:  "every parameter invalid",
				query: "?zeta=1&sort=up&order=up&page=0&limit=0&completed=1",
				errs:  `[{"parameter":"completed","code":"invalid"},{"parameter":"limit","code":"invalid"},{"parameter":"order","code":"invalid"},{"parameter":"page","code":"invalid"},{"parameter":"sort","code":"invalid"},{"parameter":"zeta","code":"unknown"}]`,
			},
			{
				name:  "a page too large for an int and an invalid order",
				query: "?page=99999999999999999999&order=up",
				errs:  `[{"parameter":"order","code":"invalid"},{"parameter":"page","code":"invalid"}]`,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), tt.query)

				requireParameterErrors(t, resp, tt.errs)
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

	t.Run("reports an empty query key as unknown without a parameter", func(t *testing.T) {
		t.Parallel()

		resp := listTodos(t, todomocks.NewService(t), "?=1")

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":[{"code":"unknown"}]}`, resp.Body)
	})

	t.Run("answers 500 when the service fails", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAt, Order: ports.SortDescending, Page: 1, Limit: 20}).Return(ports.TodoPage{}, errors.New("secret detail")).Once()

		resp := send(t, service, nethttp.MethodGet, "/api/v1/todos", "", "", "Request failed")

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`, resp.Body)
		require.NotContains(t, resp.Body, "secret detail")
	})
}
