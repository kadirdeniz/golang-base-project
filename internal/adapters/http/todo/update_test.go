package todo_test

import (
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
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	"github.com/kadirdeniz/golang-base-project/test/fibertest"
	todomocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/todo"
)

const mergePatchJSON = "application/merge-patch+json"

func patchTodo(t *testing.T, service httptodo.Service, body, contentType string) fibertest.Reply {
	t.Helper()

	return send(t, service, nethttp.MethodPatch, "/api/v1/todos/"+storedTodo().ID, body, contentType)
}

func TestUpdate(t *testing.T) {
	t.Parallel()

	t.Run("updates the title", func(t *testing.T) {
		t.Parallel()

		updated := storedTodo()
		updated.Title = "Buy oat milk"
		updated.UpdatedAt = time.Date(2026, 12, 28, 9, 30, 0, 0, time.UTC)
		service := todomocks.NewService(t)
		service.EXPECT().Update(mock.Anything, updated.ID, coretodo.UpdateInput{Title: new("Buy oat milk")}).Return(updated, nil).Once()

		resp := patchTodo(t, service, `{"title":"Buy oat milk"}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.Equal(t, fiber.MIMEApplicationJSONCharsetUTF8, resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"id":"`+updated.ID+`","title":"Buy oat milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-28T09:30:00Z"}`, resp.Body)
	})

	t.Run("completes the todo", func(t *testing.T) {
		t.Parallel()

		completed := storedTodo()
		completed.CompletedAt = time.Date(2026, 12, 28, 9, 30, 0, 0, time.UTC)
		completed.UpdatedAt = completed.CompletedAt
		service := todomocks.NewService(t)
		service.EXPECT().Update(mock.Anything, completed.ID, coretodo.UpdateInput{Completed: new(true)}).Return(completed, nil).Once()

		resp := patchTodo(t, service, `{"completed":true}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"id":"`+completed.ID+`","title":"Buy milk","completed":true,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-28T09:30:00Z"}`, resp.Body)
	})

	t.Run("reopens the todo", func(t *testing.T) {
		t.Parallel()

		stored := storedTodo()
		service := todomocks.NewService(t)
		service.EXPECT().Update(mock.Anything, stored.ID, coretodo.UpdateInput{Completed: new(false)}).Return(stored, nil).Once()

		resp := patchTodo(t, service, `{"completed":false}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"id":"`+stored.ID+`","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`, resp.Body)
	})

	t.Run("accepts application/json and application/merge-patch+json alike", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name        string
			contentType string
		}{
			{name: "JSON", contentType: fiber.MIMEApplicationJSON},
			{name: "merge patch", contentType: mergePatchJSON},
			{name: "merge patch in mixed case with a charset", contentType: "Application/Merge-Patch+JSON; charset=utf-8"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				stored := storedTodo()
				service := todomocks.NewService(t)
				service.EXPECT().Update(mock.Anything, stored.ID, coretodo.UpdateInput{Title: new("Buy milk"), Completed: new(false)}).Return(stored, nil).Once()

				resp := patchTodo(t, service, `{"title":"Buy milk","completed":false}`, tt.contentType)

				require.Equal(t, nethttp.StatusOK, resp.StatusCode)
				require.JSONEq(t, `{"id":"`+stored.ID+`","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`, resp.Body)
			})
		}
	})

	t.Run("accepts an empty object", func(t *testing.T) {
		t.Parallel()

		stored := storedTodo()
		service := todomocks.NewService(t)
		service.EXPECT().Update(mock.Anything, stored.ID, coretodo.UpdateInput{}).Return(stored, nil).Once()

		resp := patchTodo(t, service, `{}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"id":"`+stored.ID+`","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`, resp.Body)
	})

	t.Run("rejects null on a member", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			member string
			body   string
		}{
			{member: "title", body: `{"title":null,"completed":true}`},
			{member: "completed", body: `{"title":"Buy milk","completed":null}`},
		}

		for _, tt := range tests {
			t.Run(tt.member, func(t *testing.T) {
				t.Parallel()

				resp := patchTodo(t, todomocks.NewService(t), tt.body, mergePatchJSON)

				require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
				require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
				require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/`+tt.member+`","code":"required"}]}`, resp.Body)
			})
		}
	})

	t.Run("reports null on both members together", func(t *testing.T) {
		t.Parallel()

		resp := patchTodo(t, todomocks.NewService(t), `{"completed":null,"title":null}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"required"},{"pointer":"#/completed","code":"required"}]}`, resp.Body)
	})

	t.Run("rejects an invalid title without calling the service", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			body string
			code string
		}{
			{name: "empty", body: `{"title":""}`, code: "required"},
			{name: "blank", body: `{"title":"   "}`, code: "required"},
			{name: "too long", body: `{"title":"` + strings.Repeat("a", 201) + `"}`, code: "too_long"},
			{name: "with a NUL character", body: `{"title":"a\u0000b"}`, code: "invalid"},
			{name: "with a line break", body: `{"title":"Buy\nmilk"}`, code: "invalid"},
			{name: "not a string", body: `{"title":5}`, code: "invalid"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := patchTodo(t, todomocks.NewService(t), tt.body, mergePatchJSON)

				require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
				require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"`+tt.code+`"}]}`, resp.Body)
			})
		}
	})

	t.Run("accepts 200 characters counted as characters, not bytes", func(t *testing.T) {
		t.Parallel()

		title := strings.Repeat("ğ", 200)
		updated := storedTodo()
		updated.Title = title
		service := todomocks.NewService(t)
		service.EXPECT().Update(mock.Anything, updated.ID, coretodo.UpdateInput{Title: &title}).Return(updated, nil).Once()

		resp := patchTodo(t, service, `{"title":"`+title+`"}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"id":"`+updated.ID+`","title":"`+title+`","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`, resp.Body)
	})

	t.Run("rejects a body that is not an object", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			body string
		}{
			{name: "null", body: `null`},
			{name: "an array", body: `[]`},
			{name: "a string", body: `"Buy milk"`},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := patchTodo(t, todomocks.NewService(t), tt.body, mergePatchJSON)

				require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
				require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#","code":"invalid"}]}`, resp.Body)
			})
		}
	})

	t.Run("rejects a completion that is not a boolean", func(t *testing.T) {
		t.Parallel()

		resp := patchTodo(t, todomocks.NewService(t), `{"completed":"true"}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/completed","code":"invalid"}]}`, resp.Body)
	})

	t.Run("rejects an unknown member", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			member string
			body   string
		}{
			{member: "id", body: `{"title":"Buy milk","id":"01940000-0000-7000-8000-000000000001"}`},
			{member: "createdAt", body: `{"createdAt":"2026-12-28T09:30:00Z"}`},
		}

		for _, tt := range tests {
			t.Run(tt.member, func(t *testing.T) {
				t.Parallel()

				resp := patchTodo(t, todomocks.NewService(t), tt.body, mergePatchJSON)

				require.Equal(t, nethttp.StatusUnprocessableEntity, resp.StatusCode)
				require.JSONEq(t, `{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/`+tt.member+`","code":"unknown"}]}`, resp.Body)
			})
		}
	})

	t.Run("answers 400 to malformed JSON", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			body string
		}{
			{name: "cut off", body: `{"title":`},
			{name: "a misspelt null", body: `{"title":nul}`},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				resp := patchTodo(t, todomocks.NewService(t), tt.body, mergePatchJSON)

				require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
				require.JSONEq(t, `{"type":"/problems/malformed-body","title":"The request body is not valid JSON.","status":400,"requestId":"test-request-id"}`, resp.Body)
			})
		}
	})

	t.Run("answers 400 for an id that is not a UUID before reading the body", func(t *testing.T) {
		t.Parallel()

		resp := send(t, todomocks.NewService(t), nethttp.MethodPatch, "/api/v1/todos/not-a-uuid", `{"title":null}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":[{"parameter":"todoId","code":"invalid"}]}`, resp.Body)
	})

	t.Run("answers 404 for a missing todo", func(t *testing.T) {
		t.Parallel()

		id := storedTodo().ID
		service := todomocks.NewService(t)
		service.EXPECT().Update(mock.Anything, id, coretodo.UpdateInput{Completed: new(true)}).Return(entities.Todo{}, ports.ErrNotFound).Once()

		resp := patchTodo(t, service, `{"completed":true}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusNotFound, resp.StatusCode)
		require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"type":"/problems/not-found","title":"The resource was not found.","status":404,"requestId":"test-request-id"}`, resp.Body)
	})

	t.Run("answers 415 with Accept-Patch for another media type", func(t *testing.T) {
		t.Parallel()

		resp := patchTodo(t, todomocks.NewService(t), `title=Buy+milk`, fiber.MIMEApplicationForm)

		require.Equal(t, nethttp.StatusUnsupportedMediaType, resp.StatusCode)
		require.Equal(t, "application/merge-patch+json, application/json", resp.Header.Get(fiber.HeaderAcceptPatch))
		require.Equal(t, "application/problem+json", resp.Header.Get(fiber.HeaderContentType))
		require.JSONEq(t, `{"type":"about:blank","title":"Unsupported Media Type","status":415,"requestId":"test-request-id"}`, resp.Body)
	})

	t.Run("rejects a query parameter it does not define", func(t *testing.T) {
		t.Parallel()

		resp := send(t, todomocks.NewService(t), nethttp.MethodPatch, "/api/v1/todos/"+storedTodo().ID+"?x=1", `{"completed":true}`, mergePatchJSON)

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":[{"parameter":"x","code":"unknown"}]}`, resp.Body)
	})
}
