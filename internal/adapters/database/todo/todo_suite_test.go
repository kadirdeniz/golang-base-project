//go:build integration

package todo_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
	"github.com/kadirdeniz/golang-base-project/test/postgres"
)

var pool *pgxpool.Pool

func TestTodo(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Database Todo Suite", Label("integration"))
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
})
