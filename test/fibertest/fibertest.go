package fibertest

import (
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

type Reply struct {
	StatusCode int
	Header     http.Header
	Body       string
}

func Send(tb testing.TB, app *fiber.App, req *http.Request) Reply {
	tb.Helper()

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	require.NoError(tb, err)

	body, err := io.ReadAll(resp.Body)
	require.NoError(tb, err)
	require.NoError(tb, resp.Body.Close())

	return Reply{StatusCode: resp.StatusCode, Header: resp.Header, Body: string(body)}
}
