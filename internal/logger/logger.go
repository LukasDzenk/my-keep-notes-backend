package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Level string

const (
	LevelDebug Level = "DEBUG"
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
	LevelFatal Level = "FATAL"
)

type Logger struct {
	level       Level
	development bool
}

type LogEntry struct {
	Timestamp string         `json:"timestamp"`
	Level     Level          `json:"level"`
	Message   string         `json:"message"`
	Fields    map[string]any `json:"fields,omitempty"`
}

func New() *Logger {
	env := os.Getenv("ENV")
	isDev := env == "" || env == "development" || env == "dev"
	return &Logger{
		level:       LevelInfo,
		development: isDev,
	}
}

func (l *Logger) log(level Level, msg string, fields ...any) {
	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level,
		Message:   msg,
	}

	if len(fields) > 0 {
		entry.Fields = make(map[string]any)
		for i := 0; i < len(fields); i += 2 {
			if i+1 < len(fields) {
				key := fmt.Sprintf("%v", fields[i])
				entry.Fields[key] = fields[i+1]
			}
		}
	}

	if l.development {
		l.prettyPrint(entry)
	} else {
		data, _ := json.Marshal(entry)
		fmt.Fprintln(os.Stdout, string(data))
	}
}

func (l *Logger) prettyPrint(entry LogEntry) {
	// Color codes for different log levels
	var levelColor string
	switch entry.Level {
	case LevelDebug:
		levelColor = "\033[36m" // Cyan
	case LevelInfo:
		levelColor = "\033[32m" // Green
	case LevelWarn:
		levelColor = "\033[33m" // Yellow
	case LevelError:
		levelColor = "\033[31m" // Red
	case LevelFatal:
		levelColor = "\033[35m" // Magenta
	default:
		levelColor = "\033[0m" // Reset
	}
	reset := "\033[0m"

	// Format timestamp to be more readable
	timestamp := entry.Timestamp[11:19] // Extract HH:MM:SS

	// Build the log line
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s[%s]%s ", levelColor, entry.Level, reset))
	sb.WriteString(fmt.Sprintf("%s ", timestamp))
	sb.WriteString(entry.Message)

	// Add fields if present
	if len(entry.Fields) > 0 {
		sb.WriteString(" ")
		first := true
		for k, v := range entry.Fields {
			if !first {
				sb.WriteString(" ")
			}
			sb.WriteString(fmt.Sprintf("%s=%v", k, v))
			first = false
		}
	}

	fmt.Fprintln(os.Stdout, sb.String())
}

func (l *Logger) Debug(msg string, fields ...any) {
	l.log(LevelDebug, msg, fields...)
}

func (l *Logger) Info(msg string, fields ...any) {
	l.log(LevelInfo, msg, fields...)
}

func (l *Logger) Warn(msg string, fields ...any) {
	l.log(LevelWarn, msg, fields...)
}

func (l *Logger) Error(msg string, fields ...any) {
	l.log(LevelError, msg, fields...)
}

func (l *Logger) Fatal(msg string, fields ...any) {
	l.log(LevelFatal, msg, fields...)
	os.Exit(1)
}
