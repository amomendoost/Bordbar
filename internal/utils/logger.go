package utils

import (
	"fmt"
	"log"
	"os"
	"sync"
)

type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

var (
	currentLevel LogLevel = LevelInfo
	mu           sync.RWMutex
	logger       = log.New(os.Stderr, "", log.LstdFlags)
)

func SetLogLevel(level string) {
	mu.Lock()
	defer mu.Unlock()
	switch level {
	case "debug":
		currentLevel = LevelDebug
	case "info":
		currentLevel = LevelInfo
	case "warn":
		currentLevel = LevelWarn
	case "error":
		currentLevel = LevelError
	default:
		currentLevel = LevelInfo
	}
}

func Debug(format string, args ...interface{}) {
	mu.RLock()
	lvl := currentLevel
	mu.RUnlock()
	if lvl <= LevelDebug {
		logger.Output(2, fmt.Sprintf("[DBG] "+format, args...))
	}
}

func Info(format string, args ...interface{}) {
	mu.RLock()
	lvl := currentLevel
	mu.RUnlock()
	if lvl <= LevelInfo {
		logger.Output(2, fmt.Sprintf("[INF] "+format, args...))
	}
}

func Warn(format string, args ...interface{}) {
	mu.RLock()
	lvl := currentLevel
	mu.RUnlock()
	if lvl <= LevelWarn {
		logger.Output(2, fmt.Sprintf("[WRN] "+format, args...))
	}
}

func Error(format string, args ...interface{}) {
	mu.RLock()
	lvl := currentLevel
	mu.RUnlock()
	if lvl <= LevelError {
		logger.Output(2, fmt.Sprintf("[ERR] "+format, args...))
	}
}
