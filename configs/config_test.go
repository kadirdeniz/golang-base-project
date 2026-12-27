package configs_test

import (
	"maps"
	"os"
	"slices"
	"strconv"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/zap/zapcore"

	"github.com/kadirdeniz/golang-base-project/configs"
)

var validEnv = map[string]string{
	"API_PORT":             "8080",
	"API_SWAGGER_ENABLED":  "true",
	"API_READ_TIMEOUT":     "10s",
	"API_WRITE_TIMEOUT":    "15s",
	"API_IDLE_TIMEOUT":     "2m",
	"API_REQUEST_TIMEOUT":  "5s",
	"DB_HOST":              "localhost",
	"DB_PORT":              "5432",
	"DB_USER":              "app",
	"DB_PASSWORD":          "app-password",
	"DB_NAME":              "app-db",
	"DB_SSL_MODE":          "disable",
	"DB_MAX_CONNS":         "10",
	"DB_STATEMENT_TIMEOUT": "15s",
	"LOG_LEVEL":            "debug",
	"LOG_FORMAT":           "json",
}

func setValidEnv() {
	GinkgoHelper()

	for key, value := range validEnv {
		GinkgoT().Setenv(key, value)
	}
}

func variableEntries() []TableEntry {
	var entries []TableEntry
	for _, key := range slices.Sorted(maps.Keys(validEnv)) {
		entries = append(entries, Entry(nil, key))
	}
	return entries
}

var _ = Describe("Load", func() {
	BeforeEach(setValidEnv)

	It("reads every variable", func() {
		Expect(configs.Load()).To(Equal(configs.Config{
			API: configs.API{
				Port:           8080,
				SwaggerEnabled: true,
				ReadTimeout:    10 * time.Second,
				WriteTimeout:   15 * time.Second,
				IdleTimeout:    2 * time.Minute,
				RequestTimeout: 5 * time.Second,
			},
			DB: configs.DB{
				Host:             "localhost",
				Port:             5432,
				User:             "app",
				Password:         "app-password",
				Name:             "app-db",
				SSLMode:          "disable",
				MaxConns:         10,
				StatementTimeout: 15 * time.Second,
			},
			Log: configs.Log{Level: zapcore.DebugLevel, Format: "json"},
		}))
	})

	It("rejects an unknown log level", func() {
		GinkgoT().Setenv("LOG_LEVEL", "loud")

		_, err := configs.Load()
		Expect(err).To(MatchError(ContainSubstring(strconv.Quote("loud"))))
	})

	DescribeTable("names a variable that is not set",
		func(key string) {
			Expect(os.Unsetenv(key)).To(Succeed())

			_, err := configs.Load()
			Expect(err).To(MatchError(ContainSubstring(key)))
		},
		variableEntries(),
	)

	DescribeTable("names a variable that is empty",
		func(key string) {
			GinkgoT().Setenv(key, "")

			_, err := configs.Load()
			Expect(err).To(MatchError(ContainSubstring(key)))
		},
		variableEntries(),
	)

	DescribeTable("rejects an invalid port",
		func(key, value string) {
			GinkgoT().Setenv(key, value)

			_, err := configs.Load()
			Expect(err).To(MatchError(ContainSubstring(strconv.Quote(value))))
		},
		Entry(nil, "API_PORT", "http"),
		Entry(nil, "API_PORT", "-1"),
		Entry(nil, "API_PORT", "65536"),
		Entry(nil, "DB_PORT", "http"),
		Entry(nil, "DB_PORT", "-1"),
		Entry(nil, "DB_PORT", "65536"),
	)

	DescribeTable("rejects an invalid timeout",
		func(key string) {
			GinkgoT().Setenv(key, "soon")

			_, err := configs.Load()
			Expect(err).To(MatchError(ContainSubstring(strconv.Quote("soon"))))
		},
		Entry(nil, "API_READ_TIMEOUT"),
		Entry(nil, "API_WRITE_TIMEOUT"),
		Entry(nil, "API_IDLE_TIMEOUT"),
		Entry(nil, "API_REQUEST_TIMEOUT"),
		Entry(nil, "DB_STATEMENT_TIMEOUT"),
	)

	DescribeTable("names a timeout that cannot be applied",
		func(key, value string) {
			GinkgoT().Setenv(key, value)

			_, err := configs.Load()
			Expect(err).To(MatchError(ContainSubstring(key)))
		},
		Entry(nil, "API_REQUEST_TIMEOUT", "0s"),
		Entry(nil, "API_REQUEST_TIMEOUT", "-1s"),
		Entry(nil, "DB_STATEMENT_TIMEOUT", "0s"),
		Entry(nil, "DB_STATEMENT_TIMEOUT", "999us"),
	)

	It("accepts a statement timeout of 1ms", func() {
		GinkgoT().Setenv("DB_STATEMENT_TIMEOUT", "1ms")

		Expect(configs.Load()).To(HaveField("DB.StatementTimeout", time.Millisecond))
	})

	It("rejects a connection limit that is not a number", func() {
		GinkgoT().Setenv("DB_MAX_CONNS", "many")

		_, err := configs.Load()
		Expect(err).To(MatchError(ContainSubstring(strconv.Quote("many"))))
	})
})
