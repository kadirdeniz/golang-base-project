//go:build integration

package database_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
	"github.com/kadirdeniz/golang-base-project/test/postgres"
)

var pool *pgxpool.Pool

func TestDatabase(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Database Suite", Label("integration"))
}

var _ = BeforeSuite(func(ctx SpecContext) {
	cfg, stop, err := postgres.Start(ctx)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(stop)

	var closePool func()
	pool, closePool, err = database.NewPool(ctx, cfg)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(closePool)

	Expect(pool.Ping(ctx)).To(Succeed())

	_, err = pool.Exec(ctx, "CREATE TABLE IF NOT EXISTS transaction_probe (id int PRIMARY KEY)")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func(ctx SpecContext) {
		_, err := pool.Exec(ctx, "DROP TABLE IF EXISTS transaction_probe")
		Expect(err).NotTo(HaveOccurred())
	})
})
