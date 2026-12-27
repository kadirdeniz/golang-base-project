package todo_test

import (
	"context"
	"errors"
	"fmt"
	nethttp "net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/kadirdeniz/golang-base-project/internal/core/entities"
	coretodo "github.com/kadirdeniz/golang-base-project/internal/core/services/todo"
	todomocks "github.com/kadirdeniz/golang-base-project/test/mocks/adapters/http/todo"
)

var _ = Describe("Create", func() {
	var (
		service *todomocks.Service
		stored  entities.Todo
	)

	create := func(ctx SpecContext, body, contentType string) *nethttp.Response {
		GinkgoHelper()

		return post(ctx, service, body, contentType)
	}

	BeforeEach(func() {
		at := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
		stored = entities.Todo{
			ID:        "01940000-0000-7000-8000-000000000000",
			Title:     "Buy milk",
			CreatedAt: at,
			UpdatedAt: at,
		}
		service = &todomocks.Service{
			CreateFunc: func(context.Context, coretodo.CreateInput) (entities.Todo, error) {
				return stored, nil
			},
		}
	})

	It("creates the todo and answers 201 with it and its location", func(ctx SpecContext) {
		resp := create(ctx, `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusCreated))
		Expect(resp).To(HaveHTTPHeaderWithValue("Location", "/api/v1/todos/"+stored.ID))
		Expect(resp).To(HaveHTTPBody(MatchJSON(`{"id":"` + stored.ID + `","title":"Buy milk","completed":false,"createdAt":"2026-12-27T10:00:00Z","updatedAt":"2026-12-27T10:00:00Z"}`)))
		Expect(service.CreateCalls()).To(HaveExactElements(HaveField("Input", coretodo.CreateInput{Title: "Buy milk"})))
	})

	It("rejects a member the request does not define", func(ctx SpecContext) {
		resp := create(ctx, `{"title":"Buy milk","id":"mine"}`, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusUnprocessableEntity))
		Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/id","code":"unknown"}]}`)))
		Expect(service.CreateCalls()).To(BeEmpty())
	})

	It("accepts 200 characters counted as characters, not bytes", func(ctx SpecContext) {
		resp := create(ctx, `{"title":"`+strings.Repeat("ğ", 200)+`"}`, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusCreated))
	})

	DescribeTable("rejects an invalid title without calling the service",
		func(ctx SpecContext, body, code string) {
			resp := create(ctx, body, fiber.MIMEApplicationJSON)

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusUnprocessableEntity))
			Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"/problems/validation-error","title":"Your request is not valid.","status":422,"requestId":"test-request-id","errors":[{"pointer":"#/title","code":"` + code + `"}]}`)))
			Expect(service.CreateCalls()).To(BeEmpty())
		},
		Entry("missing", `{}`, "required"),
		Entry("blank", `{"title":"   "}`, "required"),
		Entry("too long", `{"title":"`+strings.Repeat("a", 201)+`"}`, "too_long"),
		Entry("with a NUL character", `{"title":"a\u0000b"}`, "invalid"),
		Entry("with a line break", `{"title":"Buy\nmilk"}`, "invalid"),
		Entry("not a string", `{"title":5}`, "invalid"),
	)

	It("answers 400 to malformed JSON", func(ctx SpecContext) {
		resp := create(ctx, `{"title":`, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusBadRequest))
		Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"/problems/malformed-body","title":"The request body is not valid JSON.","status":400,"requestId":"test-request-id"}`)))
		Expect(service.CreateCalls()).To(BeEmpty())
	})

	It("accepts JSON with a charset", func(ctx SpecContext) {
		resp := create(ctx, `{"title":"Buy milk"}`, "application/json; charset=utf-8")

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusCreated))
	})

	DescribeTable("answers 415 to a body that is not JSON without calling the service",
		func(ctx SpecContext, body, contentType string) {
			resp := create(ctx, body, contentType)

			Expect(resp).To(HaveHTTPStatus(nethttp.StatusUnsupportedMediaType))
			Expect(resp).To(HaveHTTPHeaderWithValue(fiber.HeaderContentType, "application/problem+json"))
			Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"about:blank","title":"Unsupported Media Type","status":415,"requestId":"test-request-id"}`)))
			Expect(service.CreateCalls()).To(BeEmpty())
		},
		Entry("text", `Buy milk`, fiber.MIMETextPlain),
		Entry("a form", `title=Buy+milk&id=mine`, fiber.MIMEApplicationForm),
		Entry("a multipart form",
			"--b\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nBuy milk\r\n--b\r\nContent-Disposition: form-data; name=\"id\"\r\n\r\nmine\r\n--b--\r\n",
			fiber.MIMEMultipartForm+"; boundary=b"),
		Entry("XML", `<CreateRequest><title>Buy milk</title><id>mine</id></CreateRequest>`, fiber.MIMEApplicationXML),
		Entry("no Content-Type", `{"title":"Buy milk"}`, ""),
	)

	It("answers 413 to a body over the limit", func(ctx SpecContext) {
		resp := create(ctx, `{"title":"`+strings.Repeat("a", 2<<20)+`"}`, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusRequestEntityTooLarge))
		Expect(service.CreateCalls()).To(BeEmpty())
	})

	It("hides an unexpected error behind 500", func(ctx SpecContext) {
		service.CreateFunc = func(context.Context, coretodo.CreateInput) (entities.Todo, error) {
			return entities.Todo{}, errors.New("secret detail")
		}

		resp := create(ctx, `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusInternalServerError))
		Expect(resp).To(HaveHTTPBody(And(
			MatchJSON(`{"type":"/problems/internal-error","title":"Something went wrong.","status":500,"requestId":"test-request-id"}`),
			Not(ContainSubstring("secret detail")),
		)))
	})

	It("answers 503 when the request deadline passed", func(ctx SpecContext) {
		service.CreateFunc = func(context.Context, coretodo.CreateInput) (entities.Todo, error) {
			return entities.Todo{}, fmt.Errorf("insert todo: %w", context.DeadlineExceeded)
		}

		resp := create(ctx, `{"title":"Buy milk"}`, fiber.MIMEApplicationJSON)

		Expect(resp).To(HaveHTTPStatus(nethttp.StatusServiceUnavailable))
		Expect(resp).To(HaveHTTPBody(MatchJSON(`{"type":"/problems/request-timeout","title":"The request took too long.","status":503,"requestId":"test-request-id"}`)))
	})
})
