package logger_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/kadirdeniz/golang-base-project/internal/adapters/logger"
	"github.com/kadirdeniz/golang-base-project/internal/config"
)

func written(t *testing.T, output *bytes.Buffer) []map[string]any {
	t.Helper()

	var lines []map[string]any
	scanner := bufio.NewScanner(output)
	for scanner.Scan() {
		var line map[string]any
		require.NoError(t, json.Unmarshal(scanner.Bytes(), &line))
		lines = append(lines, line)
	}
	require.NoError(t, scanner.Err())

	return lines
}

func TestLogger(t *testing.T) {
	t.Parallel()

	t.Run("writes a JSON line with its key-value pairs at its level", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			write func(*logger.Logger, context.Context)
			level string
		}{
			{
				name: "info",
				write: func(l *logger.Logger, ctx context.Context) {
					l.Info(ctx, "Todo created", "requestId", "42", "attempts", 1)
				},
				level: "info",
			},
			{
				name: "error",
				write: func(l *logger.Logger, ctx context.Context) {
					l.Error(ctx, "Todo created", "requestId", "42", "attempts", 1)
				},
				level: "error",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var output bytes.Buffer
				log, sync, err := logger.NewWithOutput(config.Log{Level: zapcore.InfoLevel, Format: "json"}, &output)
				require.NoError(t, err)

				tt.write(log, t.Context())
				sync()

				lines := written(t, &output)
				require.Len(t, lines, 1)
				require.Equal(t, tt.level, lines[0]["level"])
				require.Equal(t, "Todo created", lines[0]["msg"])
				require.Equal(t, "42", lines[0]["requestId"])
				require.InDelta(t, float64(1), lines[0]["attempts"], 0)
				require.Regexp(t, `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`, lines[0]["ts"])
				require.Regexp(t, `^logger/logger_test\.go:\d+$`, lines[0]["caller"])
			})
		}
	})

	t.Run("leaves out the levels below the configured one", func(t *testing.T) {
		t.Parallel()

		var output bytes.Buffer
		log, sync, err := logger.NewWithOutput(config.Log{Level: zapcore.ErrorLevel, Format: "json"}, &output)
		require.NoError(t, err)

		log.Info(t.Context(), "Todo created")
		log.Error(t.Context(), "Todo failed")
		sync()

		lines := written(t, &output)
		require.Len(t, lines, 1)
		require.Equal(t, "Todo failed", lines[0]["msg"])
	})

	t.Run("writes console lines", func(t *testing.T) {
		t.Parallel()

		var output bytes.Buffer
		log, sync, err := logger.NewWithOutput(config.Log{Level: zapcore.InfoLevel, Format: "console"}, &output)
		require.NoError(t, err)

		log.Info(t.Context(), "Todo created", "requestId", "42")
		sync()

		require.Regexp(t, `^\d{4}-\d{2}-\d{2}T\S+\tinfo\tlogger/logger_test\.go:\d+\tTodo created\t\{"requestId": "42"\}\n$`, output.String())
	})

	t.Run("rejects an unknown format", func(t *testing.T) {
		t.Parallel()

		var output bytes.Buffer
		_, _, err := logger.NewWithOutput(config.Log{Level: zapcore.InfoLevel, Format: "xml"}, &output)

		require.EqualError(t, err, `unknown log format "xml"`)
	})
}
