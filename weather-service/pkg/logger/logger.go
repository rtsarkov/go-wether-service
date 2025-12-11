package logger

type LoggerContract interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

var Log LoggerContract

type Config struct {
	Level         string `yaml:"level" env:"LOGGER_LEVEL" env-default:"error"`
	PrettyConsole bool   `yaml:"pretty_console" env:"LOGGER_PRETTY" env-default:"false"`
}
