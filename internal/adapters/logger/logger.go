package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/kadirdeniz/golang-base-project/internal/config"
)

type Logger struct {
	sugar *zap.SugaredLogger
}

func New(cfg config.Log) (*Logger, func(), error) {
	return NewWithOutput(cfg, os.Stderr)
}

func NewWithOutput(cfg config.Log, output io.Writer) (*Logger, func(), error) {
	zapConfig := zap.NewProductionConfig()
	zapConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	var encoder zapcore.Encoder
	switch cfg.Format {
	case "json":
		encoder = zapcore.NewJSONEncoder(zapConfig.EncoderConfig)
	case "console":
		encoder = zapcore.NewConsoleEncoder(zapConfig.EncoderConfig)
	default:
		return nil, nil, fmt.Errorf("unknown log format %q", cfg.Format)
	}

	core := zapcore.NewCore(encoder, zapcore.Lock(zapcore.AddSync(output)), zap.NewAtomicLevelAt(cfg.Level))
	core = zapcore.NewSamplerWithOptions(
		core,
		time.Second,
		zapConfig.Sampling.Initial,
		zapConfig.Sampling.Thereafter,
	)

	logger := zap.New(
		core,
		zap.AddCaller(),
		zap.ErrorOutput(zapcore.Lock(os.Stderr)),
		zap.AddCallerSkip(1),
	)

	return &Logger{sugar: logger.Sugar()}, func() { _ = logger.Sync() }, nil
}

func (l *Logger) Info(_ context.Context, msg string, args ...any) {
	l.sugar.Infow(msg, args...)
}

func (l *Logger) Error(_ context.Context, msg string, args ...any) {
	l.sugar.Errorw(msg, args...)
}

func (l *Logger) Fatal(_ context.Context, msg string, args ...any) {
	l.sugar.Fatalw(msg, args...)
}
