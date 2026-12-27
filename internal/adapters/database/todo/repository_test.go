//go:build integration

package todo_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	tododb "github.com/kadirdeniz/golang-base-project/internal/adapters/database/todo"
	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

var _ = Describe("Repository", Serial, func() {
	var repo *tododb.Repository

	BeforeEach(func(ctx SpecContext) {
		_, err := pool.Exec(ctx, "TRUNCATE todos CASCADE")
		Expect(err).NotTo(HaveOccurred())

		repo = tododb.NewRepository(pool)
	})

	It("stores an open todo and returns the database timestamps", func(ctx SpecContext) {
		t := entities.NewTodo().WithTitle("Buy milk")

		got, err := repo.Create(ctx, t)

		Expect(err).NotTo(HaveOccurred())
		Expect(got.ID).To(Equal(t.ID))
		Expect(got.Title).To(Equal("Buy milk"))
		Expect(got.CompletedAt).To(BeZero())
		Expect(got.CreatedAt).To(BeTemporally("~", time.Now(), time.Second))
		Expect(got.UpdatedAt).To(Equal(got.CreatedAt))

		var completedAt *time.Time
		Expect(pool.QueryRow(ctx, "SELECT completed_at FROM todos WHERE id = $1", t.ID).Scan(&completedAt)).To(Succeed())
		Expect(completedAt).To(BeNil())
	})

	It("stores the completion time of a completed todo", func(ctx SpecContext) {
		t := entities.NewTodo().WithTitle("Buy milk")
		t.CompletedAt = time.Now().UTC().Truncate(time.Microsecond)

		got, err := repo.Create(ctx, t)

		Expect(err).NotTo(HaveOccurred())
		Expect(got.CompletedAt).To(BeTemporally("~", t.CompletedAt, time.Microsecond))
	})

	It("returns times in UTC whatever the process time zone", func(ctx SpecContext) {
		previous := time.Local
		time.Local = time.FixedZone("TRT", 3*60*60)
		DeferCleanup(func() { time.Local = previous })

		t := entities.NewTodo().WithTitle("Buy milk")
		t.CompletedAt = time.Now().UTC().Truncate(time.Microsecond)

		got, err := repo.Create(ctx, t)

		Expect(err).NotTo(HaveOccurred())
		Expect(got.CreatedAt.Location()).To(Equal(time.UTC))
		Expect(got.UpdatedAt.Location()).To(Equal(time.UTC))
		Expect(got.CompletedAt.Location()).To(Equal(time.UTC))
	})

	It("returns an error matching context.DeadlineExceeded when the deadline has passed", func(ctx SpecContext) {
		expired, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
		defer cancel()

		_, err := repo.Create(expired, entities.NewTodo().WithTitle("Buy milk"))

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})
})
