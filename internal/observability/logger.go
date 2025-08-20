package observability

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Minimal structured logger using stdlib, good enough for containers.
type Logger struct {
	l *log.Logger
}

func NewLogger() *Logger {
	return &Logger{l: log.New(os.Stdout, "", 0)}
}

func (lg *Logger) log(level, msg string) {
	ts := time.Now().Format(time.RFC3339)
	lg.l.Printf(`{"ts":"%s","level":"%s","msg":%q}`, ts, level, msg)
}

func (lg *Logger) Infof(format string, args ...any)  { lg.log("info", fmt.Sprintf(format, args...)) }
func (lg *Logger) Errorf(format string, args ...any) { lg.log("error", fmt.Sprintf(format, args...)) }
func (lg *Logger) Warnf(format string, args ...any)  { lg.log("warn", fmt.Sprintf(format, args...)) }
func (lg *Logger) Fatalf(format string, args ...any) { lg.log("fatal", fmt.Sprintf(format, args...)); os.Exit(1) }
func (lg *Logger) Info(msg string)                   { lg.log("info", msg) }
