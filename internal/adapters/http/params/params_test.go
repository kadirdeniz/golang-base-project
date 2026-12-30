package params_test

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	nethttp "net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/http/params"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
)

type cursor struct {
	Version   int       `json:"v"`
	Sort      string    `json:"sort"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
}

func handle(t *testing.T, route, target string, read func(c fiber.Ctx) error) error {
	t.Helper()

	errs := make(chan error, 1)
	app := fiber.New()
	app.Get(route, func(c fiber.Ctx) error {
		errs <- read(c)
		return c.SendStatus(fiber.StatusNoContent)
	})

	req := httptest.NewRequestWithContext(t.Context(), nethttp.MethodGet, target, nil)
	require.Equal(t, nethttp.StatusNoContent, fibertest.Send(t, app, req).StatusCode)

	return <-errs
}

func requireErrors(t *testing.T, want params.Errors, err error) {
	t.Helper()

	var got params.Errors
	require.ErrorAs(t, err, &got)
	require.Equal(t, want, got)
}

func TestRead(t *testing.T) {
	t.Parallel()

	t.Run("reports keys it does not allow and repeated keys, sorted by parameter", func(t *testing.T) {
		t.Parallel()

		err := handle(t, "/todos", "/todos?zeta=1&limit=1&sort=title&limit=2&alpha=1", func(c fiber.Ctx) error {
			return params.Read(c, "limit", "sort").Err()
		})

		requireErrors(t, params.Errors{
			{Parameter: "alpha", Code: "unknown"},
			{Parameter: "limit", Code: "invalid"},
			{Parameter: "zeta", Code: "unknown"},
		}, err)
	})

	t.Run("reports an empty key as unknown without a parameter name", func(t *testing.T) {
		t.Parallel()

		err := handle(t, "/todos", "/todos?=1", func(c fiber.Ctx) error {
			return params.Read(c).Err()
		})

		requireErrors(t, params.Errors{{Code: "unknown"}}, err)
	})

	t.Run("reports a repeated key it does not allow once, as unknown", func(t *testing.T) {
		t.Parallel()

		err := handle(t, "/todos", "/todos?x=1&x=2", func(c fiber.Ctx) error {
			return params.Read(c).Err()
		})

		requireErrors(t, params.Errors{{Parameter: "x", Code: "unknown"}}, err)
	})

	t.Run("records nothing when every key is allowed and given once", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
		}{
			{name: "without a query", target: "/todos"},
			{name: "with allowed keys", target: "/todos?limit=1&sort=title"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				err := handle(t, "/todos", tt.target, func(c fiber.Ctx) error {
					return params.Read(c, "limit", "sort").Err()
				})

				require.NoError(t, err)
			})
		}
	})
}

func TestValues_Get(t *testing.T) {
	t.Parallel()

	t.Run("returns a value that is present", func(t *testing.T) {
		t.Parallel()

		var value string
		var ok bool
		err := handle(t, "/todos", "/todos?sort=-title", func(c fiber.Ctx) error {
			v := params.Read(c, "sort")
			value, ok = v.Get("sort")
			return v.Err()
		})

		require.NoError(t, err)
		require.True(t, ok)
		require.Equal(t, "-title", value)
	})

	t.Run("reports an absent value without recording an error", func(t *testing.T) {
		t.Parallel()

		var ok bool
		err := handle(t, "/todos", "/todos", func(c fiber.Ctx) error {
			v := params.Read(c, "sort")
			_, ok = v.Get("sort")
			return v.Err()
		})

		require.NoError(t, err)
		require.False(t, ok)
	})

	t.Run("records an empty value as invalid", func(t *testing.T) {
		t.Parallel()

		for _, target := range []string{"/todos?sort=", "/todos?sort"} {
			t.Run(target, func(t *testing.T) {
				t.Parallel()

				var ok bool
				err := handle(t, "/todos", target, func(c fiber.Ctx) error {
					v := params.Read(c, "sort")
					_, ok = v.Get("sort")
					return v.Err()
				})

				require.False(t, ok)
				requireErrors(t, params.Errors{{Parameter: "sort", Code: "invalid"}}, err)
			})
		}
	})

	t.Run("does not return a repeated value", func(t *testing.T) {
		t.Parallel()

		var ok bool
		err := handle(t, "/todos", "/todos?sort=title&sort=-title", func(c fiber.Ctx) error {
			v := params.Read(c, "sort")
			_, ok = v.Get("sort")
			return v.Err()
		})

		require.False(t, ok)
		requireErrors(t, params.Errors{{Parameter: "sort", Code: "invalid"}}, err)
	})
}

func TestValues_Invalid(t *testing.T) {
	t.Parallel()

	t.Run("records the parameter as invalid once", func(t *testing.T) {
		t.Parallel()

		err := handle(t, "/todos", "/todos?limit=many", func(c fiber.Ctx) error {
			v := params.Read(c, "limit")
			v.Invalid("limit")
			v.Invalid("limit")
			return v.Err()
		})

		requireErrors(t, params.Errors{{Parameter: "limit", Code: "invalid"}}, err)
	})
}

func TestValues_PathUUID(t *testing.T) {
	t.Parallel()

	t.Run("returns a UUID in lower case", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
		}{
			{name: "in lower case", target: "/todos/01940000-0000-7000-8000-00000000abcd"},
			{name: "in upper case", target: "/todos/01940000-0000-7000-8000-00000000ABCD"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var id string
				err := handle(t, "/todos/:todoId", tt.target, func(c fiber.Ctx) error {
					v := params.Read(c)
					id = v.PathUUID("todoId")
					return v.Err()
				})

				require.NoError(t, err)
				require.Equal(t, "01940000-0000-7000-8000-00000000abcd", id)
			})
		}
	})

	t.Run("records a value that is not a UUID as invalid", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name   string
			target string
		}{
			{name: "not a UUID", target: "/todos/not-a-uuid"},
			{name: "a UUID without hyphens", target: "/todos/01940000000070008000000000000000"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var id string
				err := handle(t, "/todos/:todoId", tt.target, func(c fiber.Ctx) error {
					v := params.Read(c)
					id = v.PathUUID("todoId")
					return v.Err()
				})

				require.Empty(t, id)
				requireErrors(t, params.Errors{{Parameter: "todoId", Code: "invalid"}}, err)
			})
		}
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
