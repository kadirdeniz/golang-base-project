package entities_test

import (
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
)

var _ = Describe("Todo", func() {
	Describe("NewTodo", func() {
		It("has a UUID v7 id and is open", func() {
			t := entities.NewTodo()
			id, err := uuid.Parse(t.ID)
			Expect(err).NotTo(HaveOccurred())
			Expect(id.Version()).To(Equal(uuid.Version(7)))
			Expect(t.Completed()).To(BeFalse())
		})
	})

	Describe("WithTitle", func() {
		It("trims surrounding spaces", func() {
			Expect(entities.NewTodo().WithTitle("  Buy milk \n").Title).To(Equal("Buy milk"))
		})
	})

	Describe("Completed", func() {
		It("is true once CompletedAt is set", func() {
			t := entities.NewTodo()
			t.CompletedAt = time.Now()
			Expect(t.Completed()).To(BeTrue())
		})
	})
})
