package logger

import (
	"fmt"
	"io"
	"os"
	"time"
)

type Level int

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
)

func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

type Fields map[string]interface{}

type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	WithFields(fields Fields) Logger
	WithField(key string, value interface{}) Logger
}

type logger struct {
	level  Level
	out    io.Writer
	fields Fields
}

type Config struct {
	Level  Level
	Output io.Writer
}

func New(cfg Config) Logger {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}
	return &logger{
		level:  cfg.Level,
		out:    cfg.Output,
		fields: make(Fields),
	}
}

func NewDefault() Logger {
	return New(Config{
		Level: InfoLevel,
	})
}

func (l *logger) WithFields(fields Fields) Logger {
	newLogger := &logger{
		level:  l.level,
		out:    l.out,
		fields: make(Fields),
	}

	for k, v := range l.fields {
		newLogger.fields[k] = v
	}

	for k, v := range fields {
		newLogger.fields[k] = v
	}

	return newLogger
}

func (l *logger) WithField(key string, value interface{}) Logger {
	return l.WithFields(Fields{key: value})
}

func (l *logger) Debug(msg string, args ...interface{}) {
	l.log(DebugLevel, msg, args...)
}

func (l *logger) Info(msg string, args ...interface{}) {
	l.log(InfoLevel, msg, args...)
}

func (l *logger) Warn(msg string, args ...interface{}) {
	l.log(WarnLevel, msg, args...)
}

func (l *logger) Error(msg string, args ...interface{}) {
	l.log(ErrorLevel, msg, args...)
}

func (l *logger) log(level Level, msg string, args ...interface{}) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	logEntry := fmt.Sprintf("[%s] %s [%s] %s",
		timestamp,
		level.String(),
		l.formatFields(),
		msg)

	if len(args) > 0 {
		logEntry += " " + fmt.Sprint(args...)
	}

	fmt.Fprintln(l.out, logEntry)
}

func (l *logger) formatFields() string {
	if len(l.fields) == 0 {
		return ""
	}

	result := ""
	for k, v := range l.fields {
		result += fmt.Sprintf("%s=%v ", k, v)
	}
	return result[:len(result)-1]
}
