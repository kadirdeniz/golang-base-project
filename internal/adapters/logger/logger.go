package logger

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/kadirdeniz/golang-base-project/internal/config"
)

type Logger struct {
	sugar *zap.SugaredLogger
}

func New(cfg config.Log) (*Logger, func(), error) {
	zapConfig := zap.NewProductionConfig()
	zapConfig.Level = zap.NewAtomicLevelAt(cfg.Level)
	zapConfig.Encoding = cfg.Format
	zapConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	zapConfig.DisableStacktrace = true

	logger, err := zapConfig.Build(zap.AddCallerSkip(1))
	if err != nil {
		return nil, nil, err
	}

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
