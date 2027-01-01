package todo_test

import (
	"errors"
	nethttp "net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/core/ports"
	todomocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/todo"
)

func TestDelete(t *testing.T) {
	t.Parallel()

	t.Run("answers 204 with no body", func(t *testing.T) {
		t.Parallel()

		id := storedTodo().ID
		service := todomocks.NewService(t)
		service.EXPECT().Delete(mock.Anything, id).Return(nil).Once()

		resp := send(t, service, nethttp.MethodDelete, "/api/v1/todos/"+id, "", "")

		require.Equal(t, nethttp.StatusNoContent, resp.StatusCode)
		require.Empty(t, resp.Body)
	})

	t.Run("passes a urn:uuid id on in canonical form", func(t *testing.T) {
		t.Parallel()

		id := storedTodo().ID
		service := todomocks.NewService(t)
		service.EXPECT().Delete(mock.Anything, id).Return(nil).Once()

		resp := send(t, service, nethttp.MethodDelete, "/api/v1/todos/urn:uuid:"+id, "", "")

		require.Equal(t, nethttp.StatusNoContent, resp.StatusCode)
		require.Empty(t, resp.Body)
	})

	t.Run("answers 404 for a missing todo", func(t *testing.T) {
		t.Parallel()

		id := storedTodo().ID
		service := todomocks.NewService(t)
		service.EXPECT().Delete(mock.Anything, id).Return(ports.ErrNotFound).Once()

		resp := send(t, service, nethttp.MethodDelete, "/api/v1/todos/"+id, "", "")

		require.Equal(t, nethttp.StatusNotFound, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/not-found","title":"The resource was not found.","status":404,"requestId":"test-request-id"}`, resp.Body)
	})

	t.Run("answers 404 for an id that is not a UUID without calling the service", func(t *testing.T) {
		t.Parallel()

		resp := send(t, todomocks.NewService(t), nethttp.MethodDelete, "/api/v1/todos/not%20a%20uuid", "", "")

		require.Equal(t, nethttp.StatusNotFound, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/not-found","title":"The resource was not found.","status":404,"requestId":"test-request-id"}`, resp.Body)
	})

	t.Run("answers 500 when the service fails", func(t *testing.T) {
		t.Parallel()

		id := storedTodo().ID
		service := todomocks.NewService(t)
		service.EXPECT().Delete(mock.Anything, id).Return(errors.New("secret detail")).Once()

		resp := send(t, service, nethttp.MethodDelete, "/api/v1/todos/"+id, "", "", "Request failed")

		require.Equal(t, nethttp.StatusInternalServerError, resp.StatusCode)
		require.JSONEq(t, `{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`, resp.Body)
		require.NotContains(t, resp.Body, "secret detail")
	})
}
