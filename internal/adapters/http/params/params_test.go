package params_test

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	nethttp "net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/params"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/validation"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
)

type cursor struct {
	Version   int       `json:"v"`
	Sort      string    `json:"sort"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
}

type todoPath struct {
	ID string `uri:"todoId" validate:"uuid"`
}

type listQuery struct {
	Limit string `query:"limit" validate:"omitempty,number"`
	Sort  string `query:"sort" validate:"omitempty,oneof=title -title"`
}

type pagePath struct {
	Page int `uri:"page"`
}

type pageQuery struct {
	Page int `query:"page"`
}

func handle(t *testing.T, route, target string, bind func(c fiber.Ctx) params.Errors) params.Errors {
	t.Helper()

	errs := make(chan params.Errors, 1)
	app := fiber.New(fiber.Config{StructValidator: validation.New()})
	app.Get(route, func(c fiber.Ctx) error {
		errs <- bind(c)
		return c.SendStatus(fiber.StatusNoContent)
	})

	req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, target, nil)
	require.Equal(t, nethttp.StatusNoContent, fibertest.Send(t, app, req).StatusCode)

	return <-errs
}

func bindTodo(t *testing.T, target string) params.Errors {
	t.Helper()

	return handle(t, "/todos/:todoId", target, func(c fiber.Ctx) params.Errors {
		return params.Bind(c, &todoPath{}, &listQuery{})
	})
}

func requireErrors(t *testing.T, want params.Errors, err error) {
	t.Helper()

	var got params.Errors
	require.ErrorAs(t, err, &got)
	require.Equal(t, want, got)
}

func TestBind(t *testing.T) {
	t.Parallel()

	t.Run("binds valid path and query values and reports nothing", func(t *testing.T) {
		t.Parallel()

		var path todoPath
		var query listQuery
		errs := handle(t, "/todos/:todoId", "/todos/01940000-0000-7000-8000-00000000ABCD?limit=5&sort=-title", func(c fiber.Ctx) params.Errors {
			var p todoPath
			var q listQuery
			errs := params.Bind(c, &p, &q)
			path = todoPath{ID: strings.Clone(p.ID)}
			query = listQuery{Limit: strings.Clone(q.Limit), Sort: strings.Clone(q.Sort)}
			return errs
		})

		require.Empty(t, errs)
		require.Equal(t, todoPath{ID: "01940000-0000-7000-8000-00000000ABCD"}, path)
		require.Equal(t, listQuery{Limit: "5", Sort: "-title"}, query)
	})

	t.Run("reports keys the query does not define as unknown", func(t *testing.T) {
		t.Parallel()

		errs := bindTodo(t, "/todos/01940000-0000-7000-8000-000000000000?zeta=1&limit=1&alpha=1&todoId=1")

		require.Equal(t, params.Errors{
			{Parameter: "alpha", Code: "unknown"},
			{Parameter: "todoId", Code: "unknown"},
			{Parameter: "zeta", Code: "unknown"},
		}, errs)
	})

	t.Run("reports every key as unknown when the path and the query are nil", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
			want   params.Errors
		}{
			{name: "without a query", target: "/todos"},
			{name: "with keys", target: "/todos?limit=1&x=1", want: params.Errors{{Parameter: "limit", Code: "unknown"}, {Parameter: "x", Code: "unknown"}}},
			{name: "with an empty key", target: "/todos?=1", want: params.Errors{{Code: "unknown"}}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				errs := handle(t, "/todos", tt.target, func(c fiber.Ctx) params.Errors {
					return params.Bind(c, nil, nil)
				})

				require.Equal(t, tt.want, errs)
			})
		}
	})

	t.Run("reports a repeated key as invalid", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
		}{
			{name: "with different values", target: "/todos/01940000-0000-7000-8000-000000000000?sort=title&sort=-title"},
			{name: "with equal values", target: "/todos/01940000-0000-7000-8000-000000000000?sort=title&sort=title"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				require.Equal(t, params.Errors{{Parameter: "sort", Code: "invalid"}}, bindTodo(t, tt.target))
			})
		}
	})

	t.Run("reports an empty value as invalid", func(t *testing.T) {
		t.Parallel()

		for _, target := range []string{"/todos/01940000-0000-7000-8000-000000000000?sort=", "/todos/01940000-0000-7000-8000-000000000000?sort"} {
			t.Run(target, func(t *testing.T) {
				t.Parallel()

				require.Equal(t, params.Errors{{Parameter: "sort", Code: "invalid"}}, bindTodo(t, target))
			})
		}
	})

	t.Run("reports a query value the validator rejects as invalid under its query tag", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
			want   params.Errors
		}{
			{name: "not one of the values", target: "/todos/01940000-0000-7000-8000-000000000000?sort=up", want: params.Errors{{Parameter: "sort", Code: "invalid"}}},
			{name: "not a number", target: "/todos/01940000-0000-7000-8000-000000000000?limit=abc", want: params.Errors{{Parameter: "limit", Code: "invalid"}}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				require.Equal(t, tt.want, bindTodo(t, tt.target))
			})
		}
	})

	t.Run("reports a path value the validator rejects as invalid under its uri tag", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
		}{
			{name: "not a UUID", target: "/todos/not-a-uuid"},
			{name: "a UUID without hyphens", target: "/todos/01940000000070008000000000000000"},
			{name: "a UUID in braces", target: "/todos/%7B01940000-0000-7000-8000-000000000000%7D"},
			{name: "a UUID URN", target: "/todos/urn:uuid:01940000-0000-7000-8000-000000000000"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				require.Equal(t, params.Errors{{Parameter: "todoId", Code: "invalid"}}, bindTodo(t, tt.target))
			})
		}
	})

	t.Run("reports a value the binder cannot convert as invalid under its name", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			route  string
			target string
			path   any
			query  any
		}{
			{name: "in the path", route: "/pages/:page", target: "/pages/abc", path: &pagePath{}},
			{name: "in the query", route: "/pages", target: "/pages?page=abc", query: &pageQuery{}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				errs := handle(t, tt.route, tt.target, func(c fiber.Ctx) params.Errors {
					return params.Bind(c, tt.path, tt.query)
				})

				require.Equal(t, params.Errors{{Parameter: "page", Code: "invalid"}}, errs)
			})
		}
	})

	t.Run("reports a key the binder cannot read only as unknown", func(t *testing.T) {
		t.Parallel()

		require.Equal(t, params.Errors{{Parameter: "sort[", Code: "unknown"}}, bindTodo(t, "/todos/01940000-0000-7000-8000-000000000000?sort[=title"))
	})

	t.Run("reports a binder failure without a parameter as invalid without a parameter name", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			path  any
			query any
		}{
			{name: "in the path", path: new(string)},
			{name: "in the query", query: new(string)},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				errs := handle(t, "/todos/:todoId", "/todos/01940000-0000-7000-8000-000000000000", func(c fiber.Ctx) params.Errors {
					return params.Bind(c, tt.path, tt.query)
				})

				require.Equal(t, params.Errors{{Code: "invalid"}}, errs)
			})
		}
	})

	t.Run("reports one error per parameter, the first code recorded winning", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
			want   params.Errors
		}{
			{name: "an unknown key named like an invalid path parameter", target: "/todos/not-a-uuid?todoId=1", want: params.Errors{{Parameter: "todoId", Code: "unknown"}}},
			{name: "an unknown key repeated", target: "/todos/01940000-0000-7000-8000-000000000000?x=1&x=2", want: params.Errors{{Parameter: "x", Code: "unknown"}}},
			{name: "a repeated key the validator rejects", target: "/todos/01940000-0000-7000-8000-000000000000?sort=up&sort=down", want: params.Errors{{Parameter: "sort", Code: "invalid"}}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				require.Equal(t, tt.want, bindTodo(t, tt.target))
			})
		}
	})

	t.Run("reports every error sorted by parameter", func(t *testing.T) {
		t.Parallel()

		errs := bindTodo(t, "/todos/not-a-uuid?zeta=1&sort=up&limit=abc&alpha=1")

		require.Equal(t, params.Errors{
			{Parameter: "alpha", Code: "unknown"},
			{Parameter: "limit", Code: "invalid"},
			{Parameter: "sort", Code: "invalid"},
			{Parameter: "todoId", Code: "invalid"},
			{Parameter: "zeta", Code: "unknown"},
		}, errs)
	})
}

func TestErrors_Add(t *testing.T) {
	t.Parallel()

	t.Run("appends an error for a parameter without one", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			errs params.Errors
			want params.Errors
		}{
			{name: "to no errors", errs: nil, want: params.Errors{{Parameter: "cursor", Code: "invalid"}}},
			{name: "to other errors", errs: params.Errors{{Parameter: "limit", Code: "invalid"}}, want: params.Errors{{Parameter: "limit", Code: "invalid"}, {Parameter: "cursor", Code: "invalid"}}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				require.Equal(t, tt.want, tt.errs.Add("cursor", "invalid"))
			})
		}
	})

	t.Run("keeps the first code of a parameter", func(t *testing.T) {
		t.Parallel()

		errs := params.Errors{{Parameter: "cursor", Code: "unknown"}}

		require.Equal(t, params.Errors{{Parameter: "cursor", Code: "unknown"}}, errs.Add("cursor", "invalid"))
	})
}

func TestErrors_Err(t *testing.T) {
	t.Parallel()

	t.Run("returns nil without errors", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			errs params.Errors
		}{
			{name: "nil", errs: nil},
			{name: "empty", errs: params.Errors{}},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				require.NoError(t, tt.errs.Err())
			})
		}
	})

	t.Run("returns the errors sorted by parameter", func(t *testing.T) {
		t.Parallel()

		errs := params.Errors{
			{Parameter: "zeta", Code: "unknown"},
			{Parameter: "cursor", Code: "invalid"},
			{Code: "unknown"},
		}

		requireErrors(t, params.Errors{
			{Code: "unknown"},
			{Parameter: "cursor", Code: "invalid"},
			{Parameter: "zeta", Code: "unknown"},
		}, errs.Err())
	})
}

func TestEncodeCursor(t *testing.T) {
	t.Parallel()

	t.Run("encodes a URL-safe cursor that DecodeCursor gives back", func(t *testing.T) {
		t.Parallel()

		want := cursor{Version: 1, Sort: "title", Title: "Çay? >>>", CreatedAt: time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)}

		encoded, err := params.EncodeCursor(want)
		require.NoError(t, err)
		require.Equal(t, url.QueryEscape(encoded), encoded)

		var got cursor
		require.NoError(t, params.DecodeCursor(encoded, &got))
		require.Equal(t, want, got)
	})
}

func TestDecodeCursor(t *testing.T) {
	t.Parallel()

	t.Run("rejects a cursor that is not base64url without padding", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			cursor string
		}{
			{name: "with +", cursor: "e3+0"},
			{name: "with /", cursor: "e3/0"},
			{name: "with =", cursor: "e30="},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var corrupt base64.CorruptInputError
				require.ErrorAs(t, params.DecodeCursor(tt.cursor, &cursor{}), &corrupt)
			})
		}
	})

	t.Run("rejects a cursor that is not JSON", func(t *testing.T) {
		t.Parallel()

		var syntaxErr *jsontext.SyntacticError
		require.ErrorAs(t, params.DecodeCursor(base64.RawURLEncoding.EncodeToString([]byte("not json")), &cursor{}), &syntaxErr)
	})

	t.Run("rejects a member the payload does not define", func(t *testing.T) {
		t.Parallel()

		err := params.DecodeCursor(base64.RawURLEncoding.EncodeToString([]byte(`{"v":1,"extra":true}`)), &cursor{})

		require.ErrorIs(t, err, json.ErrUnknownName)
	})
}
