package todo_test

import (
	"context"
	"errors"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	"github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	portsmocks "github.com/kadirdeniz/golang-base-project/test/mocks/core/ports"
)

var _ = Describe("Create", func() {
	var (
		todos   *portsmocks.TodoRepository
		service *todo.Service
		now     time.Time
	)

	BeforeEach(func() {
		todos = &portsmocks.TodoRepository{}
		service = todo.NewService(todos)
		now = time.Now()
	})

	It("stores a new open todo with the trimmed title and returns what the repository stored", func(ctx SpecContext) {
		stored := entities.Todo{ID: "stored-id", Title: "Buy milk", CreatedAt: now, UpdatedAt: now}
		todos.CreateFunc = func(context.Context, entities.Todo) (entities.Todo, error) { return stored, nil }

		got, err := service.Create(ctx, todo.CreateInput{Title: "  Buy milk "})

		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(stored))
		Expect(todos.CreateCalls()).To(HaveExactElements(HaveField("T", And(
			HaveField("Title", "Buy milk"),
			HaveField("ID", Not(BeEmpty())),
			HaveField("CompletedAt", BeZero()),
		))))
	})

	It("returns a repository error unchanged", func(ctx SpecContext) {
		errDB := errors.New("db down")
		todos.CreateFunc = func(context.Context, entities.Todo) (entities.Todo, error) { return entities.Todo{}, errDB }

		_, err := service.Create(ctx, todo.CreateInput{Title: "Buy milk"})

		Expect(err).To(BeIdenticalTo(errDB))
	})
})
