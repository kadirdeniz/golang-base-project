//go:build integration

package database_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
)

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	pool, closePool, err := database.NewPool(t.Context(), server.Database(t))
	require.NoError(t, err)
	t.Cleanup(closePool)
	require.NoError(t, pool.Ping(t.Context()))

	return pool
}
