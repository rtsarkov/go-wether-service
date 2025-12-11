package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ZapLogger struct {
	l *zap.Logger
}

func InitZapLogger(c Config, env string) {
	if env == "dev" {
		logger, err := zap.NewDevelopment()
		defer logger.Sync()

		logger = logger.WithOptions(zap.Hooks(func(entry zapcore.Entry) error {
			return nil
		}))
		if err != nil {
			panic(err)
		}
		Log = &ZapLogger{
			l: logger,
		}
	} else {
		logger, err := zap.NewProduction()
		if err != nil {
			panic(err)
		}
		Log = &ZapLogger{
			l: logger,
		}
	}
}

func (l *ZapLogger) Debug(msg string, args ...any) {
	fields := []zap.Field{}
	for _, arg := range args {
		if arg == nil {
			fields = append(fields, zap.String("service", "weather-service"))
			break
		}
		fields = append(fields, zap.Any("arg", arg))
	}
	l.l.Debug(msg, fields...)
}

func (l *ZapLogger) Info(msg string, args ...any) {
	fields := []zap.Field{}
	for _, arg := range args {
		if arg == nil {
			fields = append(fields, zap.String("service", "weather-service"))
			break
		}
		fields = append(fields, zap.Any("arg", arg))
	}
	l.l.Info(msg, fields...)
}

func (l *ZapLogger) Warn(msg string, args ...any) {
	fields := []zap.Field{}
	for _, arg := range args {
		if arg == nil {
			fields = append(fields, zap.String("service", "weather-service"))
			break
		}
		fields = append(fields, zap.Any("arg", arg))
	}
	l.l.Warn(msg, fields...)
}

func (l *ZapLogger) Error(msg string, args ...any) {
	fields := []zap.Field{}
	for _, arg := range args {
		if arg == nil {
			fields = append(fields, zap.String("service", "weather-service"))
			break
		}
		fields = append(fields, zap.Any("arg", arg))
	}
	l.l.Error(msg, fields...)
}
