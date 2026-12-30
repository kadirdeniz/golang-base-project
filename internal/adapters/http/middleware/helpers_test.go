package middleware_test

import (
	"io"
	nethttp "net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	middlewaremocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/middleware"
)

type reply struct {
	StatusCode int
	Header     nethttp.Header
	Body       string
}

func send(t *testing.T, app *fiber.App, req *nethttp.Request) reply {
	t.Helper()

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	require.NoError(t, err)

	content, readErr := io.ReadAll(resp.Body)
	require.NoError(t, readErr)
	require.NoError(t, resp.Body.Close())

	return reply{StatusCode: resp.StatusCode, Header: resp.Header, Body: string(content)}
}

func argsMatching(want ...any) any {
	return mock.MatchedBy(func(args []any) bool {
		if len(args) != len(want) {
			return false
		}

		for i := range want {
			if check, ok := want[i].(func(any) bool); ok {
				if !check(args[i]) {
					return false
				}
				continue
			}

			if args[i] != want[i] {
				return false
			}
		}

		return true
	})
}

func expectPanicLogged(logger *middlewaremocks.Logger) {
	logger.EXPECT().Error(mock.Anything, "Panic recovered", mock.MatchedBy(func(args []any) bool {
		return len(args) == 10
	})).Once()
}
