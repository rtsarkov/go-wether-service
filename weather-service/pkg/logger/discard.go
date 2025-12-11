package logger

import (
	"fmt"
	"io"
	l "log"
)

type DiscardLogger struct {
	log *l.Logger
}

func InitDiscardLogger() {
	Log = &DiscardLogger{
		log: l.New(io.Discard, "", 0),
	}
}

func (l *DiscardLogger) Debug(msg string, args ...any) {
	fmt.Printf("DEBUG: %s\n", fmt.Sprintf(msg, args...))
}

func (l *DiscardLogger) Info(msg string, args ...any) {
	fmt.Printf("INFO: %s\n", fmt.Sprintf(msg, args...))
}

func (l *DiscardLogger) Error(msg string, args ...any) {
	fmt.Printf("ERROR: %s\n", fmt.Sprintf(msg, args...))
}

func (l *DiscardLogger) Warn(msg string, args ...any) {
	fmt.Printf("WARN: %s\n", fmt.Sprintf(msg, args...))
}
