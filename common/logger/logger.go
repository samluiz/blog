package logger

import (
	"fmt"
	"io"
	"sync"
)

type Level int

const (
	DebugLevel Level = iota
	InfoLevel
	WarningLevel
	ErrorLevel
	FatalLevel
)

type Logger struct {
	mu     sync.Mutex
	writer io.Writer
	level  Level
	prefix string
}

func New(writer io.Writer, level Level, prefix string) *Logger {
	return &Logger{
		writer: writer,
		level:  level,
		prefix: prefix,
	}
}

func (l *Logger) logf(levelName, f string, a ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintf(l.writer, "%s [%s] %s\n", l.prefix, levelName, fmt.Sprintf(f, a...))
}

func (l *Logger) Debug(f string, a ...interface{}) {
	if l.level <= DebugLevel {
		l.logf("DEBUG", f, a...)
	}
}

func (l *Logger) Info(f string, a ...interface{}) {
	if l.level <= InfoLevel {
		l.logf("INFO", f, a...)
	}
}

func (l *Logger) Warning(f string, a ...interface{}) {
	if l.level <= WarningLevel {
		l.logf("WARNING", f, a...)
	}
}

func (l *Logger) Error(f string, a ...interface{}) {
	if l.level <= ErrorLevel {
		l.logf("ERROR", f, a...)
	}
}

func (l *Logger) Fatal(f string, a ...interface{}) {
	if l.level <= FatalLevel {
		l.logf("FATAL", f, a...)
	}
}
