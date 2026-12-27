package pool_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/configs"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
)

var pool *pgxpool.Pool

func TestPool(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Database Pool Suite")
}

var _ = BeforeSuite(func(ctx SpecContext) {
	cfg, err := configs.Load()
	Expect(err).NotTo(HaveOccurred())
	Expect(cfg.DB.Name).To(HaveSuffix("_test"), "integration specs run only against a *_test database")

	var closePool func()
	pool, closePool, err = database.NewPool(ctx, cfg.DB)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(closePool)

	Expect(pool.Ping(ctx)).To(Succeed())
})
