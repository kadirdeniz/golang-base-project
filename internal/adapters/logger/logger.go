package logger

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/kadirdeniz/golang-base-project/configs"
)

type Logger struct {
	sugar *zap.SugaredLogger
}

func New(cfg configs.Log) (*Logger, func(), error) {
	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(cfg.Level)
	config.Encoding = cfg.Format
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.DisableStacktrace = true

	logger, err := config.Build(zap.AddCallerSkip(1))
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
