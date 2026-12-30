//go:build integration

package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
	"github.com/kadirdeniz/golang-base-project/test/postgres"
)

func newProbePool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	pool := postgres.Pool(t)
	_, err := pool.Exec(t.Context(), "CREATE TABLE transaction_probe (id int PRIMARY KEY)")
	require.NoError(t, err)

	return pool
}

func insertProbe(ctx context.Context, pool *pgxpool.Pool, id int) error {
	_, err := database.Conn(ctx, pool).Exec(ctx, "INSERT INTO transaction_probe (id) VALUES ($1)", id)
	return err
}

func countProbeRows(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM transaction_probe").Scan(&count))

	return count
}

func TestTransactor_WithinTx(t *testing.T) {
	t.Parallel()

	t.Run("commits every write when the function succeeds", func(t *testing.T) {
		t.Parallel()

		pool := newProbePool(t)

		err := database.NewTransactor(pool).WithinTx(t.Context(), func(ctx context.Context) error {
			return insertProbe(ctx, pool, 1)
		})

		require.NoError(t, err)
		require.Equal(t, 1, countProbeRows(t, pool))
	})

	t.Run("rolls back every write and returns the error when the function fails", func(t *testing.T) {
		t.Parallel()

		pool := newProbePool(t)
		errFail := errors.New("use case failed")

		err := database.NewTransactor(pool).WithinTx(t.Context(), func(ctx context.Context) error {
			if err := insertProbe(ctx, pool, 1); err != nil {
				return err
			}
			return errFail
		})

		require.ErrorIs(t, err, errFail)
		require.Zero(t, countProbeRows(t, pool))
	})

	t.Run("joins an outer transaction", func(t *testing.T) {
		t.Parallel()

		pool := newProbePool(t)
		transactor := database.NewTransactor(pool)
		errFail := errors.New("use case failed")

		err := transactor.WithinTx(t.Context(), func(ctx context.Context) error {
			if err := transactor.WithinTx(ctx, func(ctx context.Context) error {
				return insertProbe(ctx, pool, 1)
			}); err != nil {
				return err
			}
			return errFail
		})

		require.ErrorIs(t, err, errFail)
		require.Zero(t, countProbeRows(t, pool))
	})

	t.Run("hands out the transaction inside WithinTx and the pool outside it", func(t *testing.T) {
		t.Parallel()

		pool := newProbePool(t)

		_, ok := database.TxFromContext(t.Context())
		require.False(t, ok)
		require.Same(t, pool, database.Conn(t.Context(), pool))

		err := database.NewTransactor(pool).WithinTx(t.Context(), func(ctx context.Context) error {
			tx, ok := database.TxFromContext(ctx)
			require.True(t, ok)
			require.Same(t, tx, database.Conn(ctx, pool))

			return nil
		})

		require.NoError(t, err)
	})
}
