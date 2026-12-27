package pool_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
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
})
