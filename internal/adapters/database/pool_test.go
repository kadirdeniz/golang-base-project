//go:build integration

package database_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
	"github.com/kadirdeniz/golang-base-project/test/postgres"
)

func TestMain(m *testing.M) {
	postgres.Main(m)
}

func TestNewPool(t *testing.T) {
	t.Parallel()

	t.Run("sets the server-side timeouts on every connection", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)

		var statement, idle string
		require.NoError(t, pool.QueryRow(t.Context(), "SHOW statement_timeout").Scan(&statement))
		require.NoError(t, pool.QueryRow(t.Context(), "SHOW idle_in_transaction_session_timeout").Scan(&idle))
		require.Equal(t, "15s", statement)
		require.Equal(t, "1min", idle)
	})

	t.Run("caps the pool at DB_MAX_CONNS", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)

		require.Equal(t, int32(10), pool.Config().MaxConns)
	})

	t.Run("returns an error matching context.DeadlineExceeded when a query outlives the deadline", func(t *testing.T) {
		t.Parallel()

		pool := postgres.Pool(t)
		short, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()

		_, err := database.Conn(short, pool).Exec(short, "SELECT pg_sleep(1)")

		require.ErrorIs(t, err, context.DeadlineExceeded)
	})
}
