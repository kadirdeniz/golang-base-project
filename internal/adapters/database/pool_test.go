//go:build integration

package database_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
)

var _ = Describe("NewPool", func() {
	It("sets the server-side timeouts on every connection", func(ctx SpecContext) {
		var statement, idle string
		Expect(pool.QueryRow(ctx, "SHOW statement_timeout").Scan(&statement)).To(Succeed())
		Expect(pool.QueryRow(ctx, "SHOW idle_in_transaction_session_timeout").Scan(&idle)).To(Succeed())
		Expect(statement).To(Equal("15s"))
		Expect(idle).To(Equal("1min"))
	})

	It("caps the pool at DB_MAX_CONNS", func() {
		Expect(pool.Config().MaxConns).To(Equal(int32(10)))
	})

	It("returns an error matching context.DeadlineExceeded when a query outlives the deadline", func(ctx SpecContext) {
		short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()

		_, err := database.Conn(short, pool).Exec(short, "SELECT pg_sleep(1)")

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})
})
