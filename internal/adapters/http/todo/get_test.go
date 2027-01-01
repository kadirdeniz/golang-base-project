package todo_test

import (
	"errors"
	nethttp "net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	todomocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/todo"
)

func TestGet(t *testing.T) {
	t.Parallel()

	t.Run("answers 200 with the todo", func(t *testing.T) {
		t.Parallel()

		stored := storedTodo()
		service := todomocks.NewService(t)
		service.EXPECT().Get(mock.Anything, stored.ID).Return(stored, nil).Once()

		resp := send(t, service, nethttp.MethodGet, "/api/v1/todos/"+stored.ID, "", "")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"id":"`+stored.ID+`","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`, resp.Body)
	})

	t.Run("accepts an id in upper case and passes it on as sent", func(t *testing.T) {
		t.Parallel()

		stored := storedTodo()
		stored.ID = "01940000-0000-7000-8000-00000000abcd"
		service := todomocks.NewService(t)
		service.EXPECT().Get(mock.Anything, "01940000-0000-7000-8000-00000000ABCD").Return(stored, nil).Once()

		resp := send(t, service, nethttp.MethodGet, "/api/v1/todos/01940000-0000-7000-8000-00000000ABCD", "", "")

		require.Equal(t, nethttp.StatusOK, resp.StatusCode)
		require.JSONEq(t, `{"id":"01940000-0000-7000-8000-00000000abcd","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`, resp.Body)
	})

	t.Run("answers 404 for a missing todo", func(t *testing.T) {
		t.Parallel()

		id := storedTodo().ID
		service := todomocks.NewService(t)
		service.EXPECT().Get(mock.Anything, id).Return(entities.Todo{}, ports.ErrNotFound).Once()

		resp := send(t, service, nethttp.MethodGet, "/api/v1/todos/"+id, "", "")

		require.Equal(t, nethttp.StatusNotFound, resp.StatusCode)
		require.Equal(t, "application/problem+json", resp.Header.Get("Content-Type"))
		require.JSONEq(t, `{"type":"/problems/not-found","title":"The resource was not found.","status":404,"requestId":"test-request-id"}`, resp.Body)
	})

	t.Run("answers 400 for an id that is not a UUID", func(t *testing.T) {
		t.Parallel()

		resp := send(t, todomocks.NewService(t), nethttp.MethodGet, "/api/v1/todos/not%20a%20uuid", "", "")

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":[{"parameter":"todoId","code":"invalid"}]}`, resp.Body)
	})

	t.Run("rejects a query parameter it does not define", func(t *testing.T) {
		t.Parallel()

		resp := send(t, todomocks.NewService(t), nethttp.MethodGet, "/api/v1/todos/"+storedTodo().ID+"?x=1", "", "")

		require.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/invalid-parameters","title":"The request parameters are not valid.","status":400,"requestId":"test-request-id","errors":[{"parameter":"x","code":"unknown"}]}`, resp.Body)
	})

	t.Run("answers 500 when the service fails", func(t *testing.T) {
		t.Parallel()

		id := storedTodo().ID
		service := todomocks.NewService(t)
		service.EXPECT().Get(mock.Anything, id).Return(entities.Todo{}, errors.New("secret detail")).Once()

		resp := send(t, service, nethttp.MethodGet, "/api/v1/todos/"+id, "", "", "Request failed")

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`, resp.Body)
		require.NotContains(t, resp.Body, "secret detail")
	})
}
