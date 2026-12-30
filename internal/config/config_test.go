package config_test

import (
	"maps"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/kadirdeniz/golang-base-project/internal/config"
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

func environmentWith(overrides map[string]string) map[string]string {
	environment := maps.Clone(validEnv)
	maps.Copy(environment, overrides)
	return environment
}

func TestParse(t *testing.T) {
	t.Parallel()

	t.Run("reads every variable", func(t *testing.T) {
		t.Parallel()

		got, err := config.Parse(environmentWith(nil))

		require.NoError(t, err)
		require.Equal(t, config.Config{
			API: config.API{
				Port:           8080,
				SwaggerEnabled: true,
				ReadTimeout:    10 * time.Second,
				WriteTimeout:   15 * time.Second,
				IdleTimeout:    2 * time.Minute,
				RequestTimeout: 5 * time.Second,
			},
			DB: config.DB{
				Host:             "localhost",
				Port:             5432,
				User:             "app",
				Password:         "app-password",
				Name:             "app-db",
				SSLMode:          "disable",
				MaxConns:         10,
				StatementTimeout: 15 * time.Second,
			},
			Log: config.Log{Level: zapcore.DebugLevel, Format: "json"},
		}, got)
	})

	t.Run("rejects an unknown log level", func(t *testing.T) {
		t.Parallel()

		_, err := config.Parse(environmentWith(map[string]string{"LOG_LEVEL": "loud"}))

		require.ErrorContains(t, err, strconv.Quote("loud"))
	})

	t.Run("names a variable that is not set", func(t *testing.T) {
		t.Parallel()

		for _, key := range slices.Sorted(maps.Keys(validEnv)) {
			t.Run(key, func(t *testing.T) {
				t.Parallel()

				environment := maps.Clone(validEnv)
				delete(environment, key)

				_, err := config.Parse(environment)

				require.ErrorContains(t, err, key)
			})
		}
	})

	t.Run("names a variable that is empty", func(t *testing.T) {
		t.Parallel()

		for _, key := range slices.Sorted(maps.Keys(validEnv)) {
			t.Run(key, func(t *testing.T) {
				t.Parallel()

				_, err := config.Parse(environmentWith(map[string]string{key: ""}))

				require.ErrorContains(t, err, key)
			})
		}
	})

	t.Run("rejects an invalid port", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct{ key, value string }{
			{"API_PORT", "http"},
			{"API_PORT", "-1"},
			{"API_PORT", "65536"},
			{"DB_PORT", "http"},
			{"DB_PORT", "-1"},
			{"DB_PORT", "65536"},
		} {
			t.Run(tc.key+" "+tc.value, func(t *testing.T) {
				t.Parallel()

				_, err := config.Parse(environmentWith(map[string]string{tc.key: tc.value}))

				require.ErrorContains(t, err, strconv.Quote(tc.value))
			})
		}
	})

	t.Run("rejects an invalid timeout", func(t *testing.T) {
		t.Parallel()

		for _, key := range []string{
			"API_READ_TIMEOUT",
			"API_WRITE_TIMEOUT",
			"API_IDLE_TIMEOUT",
			"API_REQUEST_TIMEOUT",
			"DB_STATEMENT_TIMEOUT",
		} {
			t.Run(key, func(t *testing.T) {
				t.Parallel()

				_, err := config.Parse(environmentWith(map[string]string{key: "soon"}))

				require.ErrorContains(t, err, strconv.Quote("soon"))
			})
		}
	})

	t.Run("names a timeout that cannot be applied", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct{ key, value, want string }{
			{"API_REQUEST_TIMEOUT", "0s", "invalid API_REQUEST_TIMEOUT 0s: must be positive"},
			{"API_REQUEST_TIMEOUT", "-1s", "invalid API_REQUEST_TIMEOUT -1s: must be positive"},
			{"DB_STATEMENT_TIMEOUT", "0s", "invalid DB_STATEMENT_TIMEOUT 0s: must be at least 1ms"},
			{"DB_STATEMENT_TIMEOUT", "999us", "invalid DB_STATEMENT_TIMEOUT 999µs: must be at least 1ms"},
		} {
			t.Run(tc.key+" "+tc.value, func(t *testing.T) {
				t.Parallel()

				_, err := config.Parse(environmentWith(map[string]string{tc.key: tc.value}))

				require.EqualError(t, err, tc.want)
			})
		}
	})

	t.Run("accepts a statement timeout of 1ms", func(t *testing.T) {
		t.Parallel()

		got, err := config.Parse(environmentWith(map[string]string{"DB_STATEMENT_TIMEOUT": "1ms"}))

		require.NoError(t, err)
		require.Equal(t, time.Millisecond, got.DB.StatementTimeout)
	})

	t.Run("rejects a connection limit that is not a number", func(t *testing.T) {
		t.Parallel()

		_, err := config.Parse(environmentWith(map[string]string{"DB_MAX_CONNS": "many"}))

		require.ErrorContains(t, err, strconv.Quote("many"))
	})
}
