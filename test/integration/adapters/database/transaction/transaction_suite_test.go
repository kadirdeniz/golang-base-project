package transaction_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/configs"
	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
)

var pool *pgxpool.Pool

func TestTransaction(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Database Transaction Suite")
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

	_, err = pool.Exec(ctx, "CREATE TABLE IF NOT EXISTS transaction_probe (id int PRIMARY KEY)")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func(ctx SpecContext) {
		_, err := pool.Exec(ctx, "DROP TABLE IF EXISTS transaction_probe")
		Expect(err).NotTo(HaveOccurred())
	})
})
