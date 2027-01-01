package todo_test

import (
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	nethttp "net/http"
	"strings"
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

func requireInvalidCursor(t *testing.T, resp fibertest.Reply) {
	t.Helper()

	require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
	require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
	require.JSONEq(t, `{"type":"/problems/invalid-cursor","title":"The cursor is not valid for this request.","status":400,"requestId":"test-request-id"}`, resp.Body)
}

func nextCursor(t *testing.T, resp fibertest.Reply) string {
	t.Helper()

	require.Equal(t, nethttp.StatusOK, resp.StatusCode)

	var body struct {
		NextCursor *string `json:"nextCursor"`
	}
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	require.NotNil(t, body.NextCursor)

	return *body.NextCursor
}

func issueCursor(t *testing.T, query string, received ports.TodoListQuery) string {
	t.Helper()

	stored := storedTodo()
	next := &ports.TodoPosition{ID: stored.ID, CreatedAt: stored.CreatedAt}
	if received.Sort == ports.TodoSortTitleAsc || received.Sort == ports.TodoSortTitleDesc {
		next = &ports.TodoPosition{ID: stored.ID, Title: stored.Title}
	}
	service := todomocks.NewService(t)
	service.EXPECT().List(mock.Anything, received).Return(ports.TodoPage{Items: []entities.Todo{stored}, Next: next}, nil).Once()

	return nextCursor(t, listTodos(t, service, query))
}

func TestList(t *testing.T) {
	t.Parallel()

	t.Run("uses limit 20 and -createdAt by default", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{storedTodo()}}, nil).Once()

		resp := listTodos(t, service, "")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, fiber.MIMEApplicationJSONCharsetUTF8, resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"items":[`+storedTodoJSON+`],"nextCursor":null}`, resp.Body)
	})

	t.Run("accepts and lowers limits", func(t *testing.T) {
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
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Limit: tt.want}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				resp := listTodos(t, service, "?limit="+tt.limit)

				require.Equal(t, nethttp.StatusOK, resp.StatusCode)
				require.JSONEq(t, `{"items":[],"nextCursor":null}`, resp.Body)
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
			{name: "empty", limit: ""},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?limit="+tt.limit)

				requireParameterErrors(t, resp, `[{"parameter":"limit","code":"invalid"}]`)
			})
		}
	})

	t.Run("maps every sort", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			sort string
			want ports.TodoSort
		}{
			{sort: "createdAt", want: ports.TodoSortCreatedAtAsc},
			{sort: "-createdAt", want: ports.TodoSortCreatedAtDesc},
			{sort: "title", want: ports.TodoSortTitleAsc},
			{sort: "-title", want: ports.TodoSortTitleDesc},
		}

		for _, tt := range tests {
			t.Run(tt.sort, func(t *testing.T) {
				t.Parallel()

				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: tt.want, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				resp := listTodos(t, service, "?sort="+tt.sort)

				require.Equal(t, nethttp.StatusOK, resp.StatusCode)
				require.JSONEq(t, `{"items":[],"nextCursor":null}`, resp.Body)
			})
		}
	})

	t.Run("rejects an unknown sort", func(t *testing.T) {
		t.Parallel()

		for _, sort := range []string{"updatedAt", "Title", "--title"} {
			t.Run(sort, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?sort="+sort)

				requireParameterErrors(t, resp, `[{"parameter":"sort","code":"invalid"}]`)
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
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Completed: tt.want, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				resp := listTodos(t, service, tt.query)

				require.Equal(t, nethttp.StatusOK, resp.StatusCode)
				require.JSONEq(t, `{"items":[],"nextCursor":null}`, resp.Body)
			})
		}
	})

	t.Run("rejects completed values other than true and false", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			completed string
		}{
			{name: "1", completed: "1"},
			{name: "yes", completed: "yes"},
			{name: "TRUE", completed: "TRUE"},
			{name: "empty", completed: ""},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := listTodos(t, todomocks.NewService(t), "?completed="+tt.completed)

				requireParameterErrors(t, resp, `[{"parameter":"completed","code":"invalid"}]`)
			})
		}
	})

	t.Run("rejects unknown parameters", func(t *testing.T) {
		t.Parallel()

		resp := listTodos(t, todomocks.NewService(t), "?complted=true")

		requireParameterErrors(t, resp, `[{"parameter":"complted","code":"unknown"}]`)
	})

	t.Run("rejects a repeated parameter", func(t *testing.T) {
		t.Parallel()

		resp := listTodos(t, todomocks.NewService(t), "?sort=title&sort=-title")

		requireParameterErrors(t, resp, `[{"parameter":"sort","code":"invalid"}]`)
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
				query: "?zeta=1&sort=up&limit=0&cursor=not-a-cursor&completed=1",
				errs:  `[{"parameter":"completed","code":"invalid"},{"parameter":"cursor","code":"invalid"},{"parameter":"limit","code":"invalid"},{"parameter":"sort","code":"invalid"},{"parameter":"zeta","code":"unknown"}]`,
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

	t.Run("answers items and a null nextCursor on the last page", func(t *testing.T) {
		t.Parallel()

		completed := entities.Todo{
			ID:          "01940000-0000-7000-8000-000000000001",
			Title:       "Call mom",
			CompletedAt: time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC),
			CreatedAt:   time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC),
			UpdatedAt:   time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC),
		}
		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{storedTodo(), completed}}, nil).Once()

		resp := listTodos(t, service, "")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"items":[`+storedTodoJSON+`,{"id":"01940000-0000-7000-8000-000000000001","title":"Call mom","completed":true,"createdAt":"2026-12-26T09:00:00Z","updatedAt":"2026-12-28T08:00:00Z"}],"nextCursor":null}`, resp.Body)
	})

	t.Run("answers an empty items array", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Limit: 20}).Return(ports.TodoPage{}, nil).Once()

		resp := listTodos(t, service, "")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"items":[],"nextCursor":null}`, resp.Body)
	})

	t.Run("returns a nextCursor that the next request accepts", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			query     string
			sort      ports.TodoSort
			completed *bool
			next      ports.TodoPosition
		}{
			{
				name: "by default",
				sort: ports.TodoSortCreatedAtDesc,
				next: ports.TodoPosition{ID: "01940000-0000-7000-8000-00000000000a", CreatedAt: time.Date(2026, 12, 27, 10, 0, 0, 123456000, time.UTC)},
			},
			{
				name:      "by creation time with a filter",
				query:     "sort=createdAt&completed=true",
				sort:      ports.TodoSortCreatedAtAsc,
				completed: new(true),
				next:      ports.TodoPosition{ID: "01940000-0000-7000-8000-00000000000b", CreatedAt: time.Date(2026, 12, 31, 23, 59, 59, 999999000, time.UTC)},
			},
			{
				name:  "by title",
				query: "sort=title",
				sort:  ports.TodoSortTitleAsc,
				next:  ports.TodoPosition{ID: "01940000-0000-7000-8000-00000000000c", Title: "Çay & simit? 100% / +"},
			},
			{
				name:      "by title descending with a filter",
				query:     "sort=-title&completed=false",
				sort:      ports.TodoSortTitleDesc,
				completed: new(false),
				next:      ports.TodoPosition{ID: "01940000-0000-7000-8000-00000000000d", Title: "İzmir"},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				next := tt.next
				service := todomocks.NewService(t)
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: tt.sort, Completed: tt.completed, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{storedTodo()}, Next: &next}, nil).Once()
				service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: tt.sort, Completed: tt.completed, After: &next, Limit: 20}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

				cursor := nextCursor(t, listTodos(t, service, "?"+tt.query))
				resp := listTodos(t, service, "?"+strings.TrimPrefix(tt.query+"&cursor="+cursor, "&"))

				require.Equal(t, nethttp.StatusOK, resp.StatusCode)
				require.JSONEq(t, `{"items":[],"nextCursor":null}`, resp.Body)
			})
		}
	})

	t.Run("treats an absent sort as -createdAt when it checks a cursor", func(t *testing.T) {
		t.Parallel()

		stored := storedTodo()
		cursor := issueCursor(t, "", ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Limit: 20})
		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{
			Sort:  ports.TodoSortCreatedAtDesc,
			After: &ports.TodoPosition{ID: stored.ID, CreatedAt: stored.CreatedAt},
			Limit: 20,
		}).Return(ports.TodoPage{Items: []entities.Todo{}}, nil).Once()

		resp := listTodos(t, service, "?sort=-createdAt&cursor="+cursor)

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"items":[],"nextCursor":null}`, resp.Body)
	})

	t.Run("reports an empty query key as unknown without a parameter", func(t *testing.T) {
		t.Parallel()

		resp := listTodos(t, todomocks.NewService(t), "?=1")

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":[{"code":"unknown"}]}`, resp.Body)
	})

	t.Run("rejects a cursor that cannot be decoded", func(t *testing.T) {
		t.Parallel()

		encode := func(payload string) string {
			return base64.RawURLEncoding.EncodeToString([]byte(payload))
		}
		tests := []struct {
			name   string
			sort   string
			cursor string
		}{
			{name: "with base64 padding", cursor: "e30="},
			{name: "not JSON", cursor: encode(`not json`)},
			{name: "with an unknown member", cursor: encode(`{"v":1,"sort":"-createdAt","id":"01940000-0000-7000-8000-000000000000","createdAt":"2026-12-27T10:00:00Z","extra":true}`)},
			{name: "of another version", cursor: encode(`{"v":2,"sort":"-createdAt","id":"01940000-0000-7000-8000-000000000000","createdAt":"2026-12-27T10:00:00Z"}`)},
			{name: "without a version", cursor: encode(`{"sort":"-createdAt","id":"01940000-0000-7000-8000-000000000000","createdAt":"2026-12-27T10:00:00Z"}`)},
			{name: "with an id that is not a UUID", cursor: encode(`{"v":1,"sort":"-createdAt","id":"not-a-uuid","createdAt":"2026-12-27T10:00:00Z"}`)},
			{name: "with a creation time that is not a time", cursor: encode(`{"v":1,"sort":"-createdAt","id":"01940000-0000-7000-8000-000000000000","createdAt":"yesterday"}`)},
			{name: "of a -createdAt sort without its creation time", cursor: encode(`{"v":1,"sort":"-createdAt","id":"01940000-0000-7000-8000-000000000000","title":"Buy milk"}`)},
			{name: "of a createdAt sort without its creation time", sort: "createdAt", cursor: encode(`{"v":1,"sort":"createdAt","id":"01940000-0000-7000-8000-000000000000"}`)},
			{name: "of a title sort without its title", sort: "title", cursor: encode(`{"v":1,"sort":"title","id":"01940000-0000-7000-8000-000000000000","createdAt":"2026-12-27T10:00:00Z"}`)},
			{name: "of a -title sort with an empty title", sort: "-title", cursor: encode(`{"v":1,"sort":"-title","id":"01940000-0000-7000-8000-000000000000","title":""}`)},
			{name: "of a title sort with a control character in the title", sort: "title", cursor: encode(`{"v":1,"sort":"title","id":"01940000-0000-7000-8000-000000000000","title":"a\u0000b"}`)},
			{name: "of an unknown sort", cursor: encode(`{"v":1,"sort":"updatedAt","id":"01940000-0000-7000-8000-000000000000","createdAt":"2026-12-27T10:00:00Z"}`)},
			{name: "empty", cursor: ""},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				query := "?cursor=" + tt.cursor
				if tt.sort != "" {
					query = "?sort=" + tt.sort + "&cursor=" + tt.cursor
				}
				resp := listTodos(t, todomocks.NewService(t), query)

				requireParameterErrors(t, resp, `[{"parameter":"cursor","code":"invalid"}]`)
			})
		}
	})

	t.Run("rejects a cursor issued for another sort", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			issuedTo string
			received ports.TodoListQuery
			sentWith string
		}{
			{name: "title sent with -title", issuedTo: "?sort=title", received: ports.TodoListQuery{Sort: ports.TodoSortTitleAsc, Limit: 20}, sentWith: "?sort=-title&cursor="},
			{name: "-createdAt sent with createdAt", issuedTo: "", received: ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Limit: 20}, sentWith: "?sort=createdAt&cursor="},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				cursor := issueCursor(t, tt.issuedTo, tt.received)

				requireInvalidCursor(t, listTodos(t, todomocks.NewService(t), tt.sentWith+cursor))
			})
		}
	})

	t.Run("rejects a cursor issued for another filter", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name     string
			issuedTo string
			received ports.TodoListQuery
			sentWith string
		}{
			{name: "true sent with false", issuedTo: "?completed=true", received: ports.TodoListQuery{Completed: new(true), Limit: 20}, sentWith: "?completed=false&cursor="},
			{name: "true sent without a filter", issuedTo: "?completed=true", received: ports.TodoListQuery{Completed: new(true), Limit: 20}, sentWith: "?cursor="},
			{name: "all sent with false", issuedTo: "", received: ports.TodoListQuery{Limit: 20}, sentWith: "?completed=false&cursor="},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				cursor := issueCursor(t, tt.issuedTo, tt.received)

				requireInvalidCursor(t, listTodos(t, todomocks.NewService(t), tt.sentWith+cursor))
			})
		}
	})

	t.Run("rejects a cursor sent without its sort", func(t *testing.T) {
		t.Parallel()

		cursor := issueCursor(t, "?sort=title", ports.TodoListQuery{Sort: ports.TodoSortTitleAsc, Limit: 20})

		requireInvalidCursor(t, listTodos(t, todomocks.NewService(t), "?cursor="+cursor))
	})

	t.Run("reports parameter errors before it checks the cursor", func(t *testing.T) {
		t.Parallel()

		cursor := issueCursor(t, "?sort=title", ports.TodoListQuery{Sort: ports.TodoSortTitleAsc, Limit: 20})

		resp := listTodos(t, todomocks.NewService(t), "?sort=-title&limit=0&cursor="+cursor)

		requireParameterErrors(t, resp, `[{"parameter":"limit","code":"invalid"}]`)
	})

	t.Run("answers 500 when the service fails", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().List(mock.Anything, ports.TodoListQuery{Sort: ports.TodoSortCreatedAtDesc, Limit: 20}).Return(ports.TodoPage{}, errors.New("secret detail")).Once()

		resp := send(t, service, nethttp.MethodGet, "/api/v1/todos", "", "", "Request failed")

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`, resp.Body)
		require.NotContains(t, resp.Body, "secret detail")
	})
}
