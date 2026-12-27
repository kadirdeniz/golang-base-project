//go:build integration

package database_test

import (
	"context"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/database"
)

var _ = Describe("Transactor", Serial, func() {
	var (
		transactor *database.Transactor
		errFail    error
	)

	BeforeEach(func(ctx SpecContext) {
		_, err := pool.Exec(ctx, "TRUNCATE transaction_probe CASCADE")
		Expect(err).NotTo(HaveOccurred())

		transactor = database.NewTransactor(pool)
		errFail = errors.New("use case failed")
	})

	insert := func(ctx context.Context, id int) error {
		_, err := database.Conn(ctx, pool).Exec(ctx, "INSERT INTO transaction_probe (id) VALUES ($1)", id)
		return err
	}

	countRows := func(ctx SpecContext) int {
		GinkgoHelper()

		var count int
		Expect(pool.QueryRow(ctx, "SELECT count(*) FROM transaction_probe").Scan(&count)).To(Succeed())

		return count
	}

	It("commits every write when the function succeeds", func(ctx SpecContext) {
		Expect(transactor.WithinTx(ctx, func(ctx context.Context) error {
			return insert(ctx, 1)
		})).To(Succeed())

		Expect(countRows(ctx)).To(Equal(1))
	})

	It("rolls back every write and returns the error when the function fails", func(ctx SpecContext) {
		err := transactor.WithinTx(ctx, func(ctx context.Context) error {
			if err := insert(ctx, 1); err != nil {
				return err
			}
			return errFail
		})

		Expect(err).To(MatchError(errFail))
		Expect(countRows(ctx)).To(BeZero())
	})

	It("joins an outer transaction", func(ctx SpecContext) {
		err := transactor.WithinTx(ctx, func(ctx context.Context) error {
			if err := transactor.WithinTx(ctx, func(ctx context.Context) error {
				return insert(ctx, 1)
			}); err != nil {
				return err
			}
			return errFail
		})

		Expect(err).To(MatchError(errFail))
		Expect(countRows(ctx)).To(BeZero())
	})

	It("hands out the transaction inside WithinTx and the pool outside it", func(ctx SpecContext) {
		_, ok := database.TxFromContext(ctx)
		Expect(ok).To(BeFalse())
		Expect(database.Conn(ctx, pool)).To(BeIdenticalTo(pool))

		Expect(transactor.WithinTx(ctx, func(ctx context.Context) error {
			tx, ok := database.TxFromContext(ctx)
			Expect(ok).To(BeTrue())
			Expect(database.Conn(ctx, pool)).To(BeIdenticalTo(tx))

			return nil
		})).To(Succeed())
	})
})
