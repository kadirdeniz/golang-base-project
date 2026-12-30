package todo_test

import (
	"context"
	"errors"
	"fmt"
	nethttp "net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	todomocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/todo"
)

func storedTodo() entities.Todo {
	at := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	return entities.Todo{
		ID:        "01940000-0000-7000-8000-000000000000",
		Title:     "Buy milk",
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func TestCreate(t *testing.T) {
	t.Parallel()

	t.Run("creates the todo and answers 201 with it and its location", func(t *testing.T) {
		t.Parallel()

		stored := storedTodo()
		service := todomocks.NewService(t)
		service.EXPECT().Create(mock.Anything, coretodo.CreateInput{Title: "Buy milk"}).Return(stored, nil).Once()

		resp := post(t, service, `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON)

		require.Equal(t, nethttp.StatusCreated, resp.StatusCode)
		require.Equal(t, "/api/v1/todos/"+stored.ID, resp.Header.Get("Location"))
		require.JSONEq(t, `{"id":"`+stored.ID+`","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`, resp.Body)
	})

	t.Run("rejects a member the request does not define", func(t *testing.T) {
		t.Parallel()

		resp := post(t, todomocks.NewService(t), `{"title":"Buy milk","id":"mine"}`, fiber.MIMEApplicationJSON)

		require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/id","code":"unknown"}]}`, resp.Body)
	})

	t.Run("rejects a query parameter it does not define", func(t *testing.T) {
		t.Parallel()

		resp := send(t, todomocks.NewService(t), nethttp.MethodPost, "/api/v1/todos?x=1", `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON)

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":[{"parameter":"x","code":"unknown"}]}`, resp.Body)
	})

	t.Run("accepts 200 characters counted as characters, not bytes", func(t *testing.T) {
		t.Parallel()

		title := strings.Repeat("ğ", 200)
		service := todomocks.NewService(t)
		service.EXPECT().Create(mock.Anything, coretodo.CreateInput{Title: title}).Return(storedTodo(), nil).Once()

		resp := post(t, service, `{"title":"`+title+`"}`, fiber.MIMEApplicationJSON)

		require.Equal(t, nethttp.StatusCreated, resp.StatusCode)
	})

	t.Run("rejects an invalid title without calling the service", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			body string
			code string
		}{
			{name: "missing", body: `{}`, code: "required"},
			{name: "blank", body: `{"title":"   "}`, code: "required"},
			{name: "too long", body: `{"title":"` + strings.Repeat("a", 201) + `"}`, code: "too_long"},
			{name: "with a NUL character", body: `{"title":"a\u0000b"}`, code: "invalid"},
			{name: "with a line break", body: `{"title":"Buy\nmilk"}`, code: "invalid"},
			{name: "not a string", body: `{"title":5}`, code: "invalid"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := post(t, todomocks.NewService(t), tt.body, fiber.MIMEApplicationJSON)

				require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
				require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"`+tt.code+`"}]}`, resp.Body)
			})
		}
	})

	t.Run("answers 400 to malformed JSON", func(t *testing.T) {
		t.Parallel()

		resp := post(t, todomocks.NewService(t), `{"title":`, fiber.MIMEApplicationJSON)

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/malformed-body","title":"The request body is not valid JSON.","status":400,"requestId":"test-request-id"}`, resp.Body)
	})

	t.Run("accepts JSON with a charset", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().Create(mock.Anything, coretodo.CreateInput{Title: "Buy milk"}).Return(storedTodo(), nil).Once()

		resp := post(t, service, `{"title":"Buy milk"}`, "application/json; charset=utf-8")

		require.Equal(t, nethttp.StatusCreated, resp.StatusCode)
	})

	t.Run("answers 415 to a body that is not JSON without calling the service", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name        string
			body        string
			contentType string
		}{
			{name: "text", body: `Buy milk`, contentType: fiber.MIMETextPlain},
			{name: "a form", body: `title=Buy+milk&id=mine`, contentType: fiber.MIMEApplicationForm},
			{
				name:        "a multipart form",
				body:        "--b\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nBuy milk\r\n--b\r\nContent-Disposition: form-data; name=\"id\"\r\n\r\nmine\r\n--b--\r\n",
				contentType: fiber.MIMEMultipartForm + "; boundary=b",
			},
			{name: "XML", body: `<CreateRequest><title>Buy milk</title><id>mine</id></CreateRequest>`, contentType: fiber.MIMEApplicationXML},
			{name: "no Content-Type", body: `{"title":"Buy milk"}`, contentType: ""},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := post(t, todomocks.NewService(t), tt.body, tt.contentType)

				require.Equal(t, nethttp.StatusUnsupportedMediaType, resp.StatusCode)
				require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
				require.JSONEq(t, `{"type":"about:blank","title":"Unsupported Media Type","status":415,"requestId":"test-request-id"}`, resp.Body)
			})
		}
	})

	t.Run("answers 413 to a body over the limit", func(t *testing.T) {
		t.Parallel()

		resp := post(t, todomocks.NewService(t), `{"title":"`+strings.Repeat("a", 2<<20)+`"}`, fiber.MIMEApplicationJSON)

		require.Equal(t, nethttp.StatusRequestEntityTooLarge, resp.StatusCode)
	})

	t.Run("hides an unexpected error behind 500", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().Create(mock.Anything, coretodo.CreateInput{Title: "Buy milk"}).Return(entities.Todo{}, errors.New("secret detail")).Once()

		resp := post(t, service, `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON, "Request failed")

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`, resp.Body)
		require.NotContains(t, resp.Body, "secret detail")
	})

	t.Run("answers 503 when the request deadline passed", func(t *testing.T) {
		t.Parallel()

		service := todomocks.NewService(t)
		service.EXPECT().Create(mock.Anything, coretodo.CreateInput{Title: "Buy milk"}).Return(entities.Todo{}, fmt.Errorf("insert todo: %w", context.DeadlineExceeded)).Once()

		resp := post(t, service, `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON, "Request failed")

		require.Equal(t, nethttp.StatusServiceUnavailable, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/request-timeout","title":"The request took too long.","status":503,"requestId":"test-request-id"}`, resp.Body)
	})
}
