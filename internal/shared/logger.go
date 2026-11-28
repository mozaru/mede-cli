package shared

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// LogLevel controls verbosity of operational logs written to stderr.
type LogLevel int

const (
	LogError LogLevel = iota
	LogWarn
	LogInfo
	LogDebug
)

var (
	loggerMu     sync.RWMutex
	loggerWriter io.Writer = os.Stderr
)

// SetLoggerWriter overrides the log destination (used in tests). Logs must
// never go to stdout so --json and MCP stdio transport stay uncorrupted.
func SetLoggerWriter(w io.Writer) {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	if w == nil {
		loggerWriter = os.Stderr
		return
	}
	loggerWriter = w
}

func currentLogLevel() LogLevel {
	if strings.EqualFold(os.Getenv("MEDE_DEBUG"), "true") || os.Getenv("MEDE_DEBUG") == "1" {
		return LogDebug
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MEDE_LOG_LEVEL"))) {
	case "error":
		return LogError
	case "info":
		return LogInfo
	case "debug":
		return LogDebug
	default:
		return LogWarn
	}
}

func logMsg(level LogLevel, label, format string, args ...any) {
	if level > currentLogLevel() {
		return
	}
	loggerMu.RLock()
	w := loggerWriter
	loggerMu.RUnlock()

	msg := fmt.Sprintf(format, args...)
	ts := time.Now().UTC().Format(time.RFC3339)
	_, _ = fmt.Fprintf(w, "[%s] %s: %s\n", ts, label, msg)
}

func LogErr(format string, args ...any)         { logMsg(LogError, "ERROR", format, args...) }
func LogWarning(format string, args ...any)     { logMsg(LogWarn, "WARN", format, args...) }
func LogInformation(format string, args ...any) { logMsg(LogInfo, "INFO", format, args...) }
func LogDbg(format string, args ...any)         { logMsg(LogDebug, "DEBUG", format, args...) }
