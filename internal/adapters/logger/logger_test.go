package logger_test

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/zap/zapcore"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/logger"
	"github.com/kadirdeniz/golang-base-project/internal/config"
)

var _ = Describe("Logger", func() {
	var output *os.File

	BeforeEach(func() {
		var err error
		output, err = os.Create(filepath.Join(GinkgoT().TempDir(), "stderr"))
		Expect(err).NotTo(HaveOccurred())

		stderr := os.Stderr
		os.Stderr = output
		DeferCleanup(func() { os.Stderr = stderr })
	})

	written := func() []map[string]any {
		GinkgoHelper()

		_, err := output.Seek(0, 0)
		Expect(err).NotTo(HaveOccurred())

		var lines []map[string]any
		scanner := bufio.NewScanner(output)
		for scanner.Scan() {
			var line map[string]any
			Expect(json.Unmarshal(scanner.Bytes(), &line)).To(Succeed())
			lines = append(lines, line)
		}
		Expect(scanner.Err()).NotTo(HaveOccurred())

		return lines
	}

	DescribeTable("writes a JSON line with its key-value pairs at its level",
		func(ctx SpecContext, write func(*logger.Logger, context.Context), level string) {
			log, sync, err := logger.New(config.Log{Level: zapcore.InfoLevel, Format: "json"})
			Expect(err).NotTo(HaveOccurred())

			write(log, ctx)
			sync()

			Expect(written()).To(HaveExactElements(SatisfyAll(
				HaveKeyWithValue("level", level),
				HaveKeyWithValue("msg", "Todo created"),
				HaveKeyWithValue("requestId", "42"),
				HaveKeyWithValue("attempts", float64(1)),
				HaveKeyWithValue("ts", MatchRegexp(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`)),
				HaveKeyWithValue("caller", MatchRegexp(`^logger/logger_test\.go:\d+$`)),
			)))
		},
		Entry("info", func(l *logger.Logger, ctx context.Context) {
			l.Info(ctx, "Todo created", "requestId", "42", "attempts", 1)
		}, "info"),
		Entry("error", func(l *logger.Logger, ctx context.Context) {
			l.Error(ctx, "Todo created", "requestId", "42", "attempts", 1)
		}, "error"),
	)

	It("leaves out the levels below the configured one", func(ctx SpecContext) {
		log, sync, err := logger.New(config.Log{Level: zapcore.ErrorLevel, Format: "json"})
		Expect(err).NotTo(HaveOccurred())

		log.Info(ctx, "Todo created")
		log.Error(ctx, "Todo failed")
		sync()

		Expect(written()).To(HaveExactElements(HaveKeyWithValue("msg", "Todo failed")))
	})

	It("writes console lines", func(ctx SpecContext) {
		log, sync, err := logger.New(config.Log{Level: zapcore.InfoLevel, Format: "console"})
		Expect(err).NotTo(HaveOccurred())

		log.Info(ctx, "Todo created", "requestId", "42")
		sync()

		content, err := os.ReadFile(output.Name())
		Expect(err).NotTo(HaveOccurred())
		Expect(string(content)).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}T\S+\tinfo\tlogger/logger_test\.go:\d+\tTodo created\t\{"requestId": "42"\}\n$`))
	})

	It("rejects an unknown format", func() {
		_, _, err := logger.New(config.Log{Level: zapcore.InfoLevel, Format: "xml"})

		Expect(err).To(MatchError(ContainSubstring(`"xml"`)))
	})
})
