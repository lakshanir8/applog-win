package applog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	maxEntries  = 500
	maxFileSize = 256 * 1024
)

// Logger keeps a bounded in-memory ring and an optional per-user log file.
type Logger struct {
	mu      sync.Mutex
	entries []string
	path    string
	now     func() time.Time
}

// New returns a logger writing to path ("" = memory only).
func New(path string) *Logger { return &Logger{path: path, now: time.Now} }

// DefaultPath is %LOCALAPPDATA%\Cadence\Logs\diagnostics.log: per-user, no admin needed.
func DefaultPath() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		d, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		base = d
	}
	return filepath.Join(base, "Cadence", "Logs", "diagnostics.log"), nil
}

// Log records one event. Only enums and numbers are accepted.
func (l *Logger) Log(c Category, op Operation, f Failure, d time.Duration, code int) {
	line := fmt.Sprintf("%s %s %s %s %dms code=%d",
		l.now().UTC().Format("2006-01-02T15:04:05Z"), c, op, f, d.Milliseconds(), code)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, line)
	if len(l.entries) > maxEntries {
		l.entries = l.entries[len(l.entries)-maxEntries:]
	}
	l.appendFile(line)
}

func (l *Logger) appendFile(line string) {
	if l.path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
		return
	}
	if st, err := os.Stat(l.path); err == nil && st.Size() > maxFileSize {
		_ = os.Rename(l.path, l.path+".1")
	}
	fh, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return // logging must never break the app
	}
	defer fh.Close()
	_, _ = fh.WriteString(line + "\r\n")
}

// Diagnostics returns the text for a "copy diagnostics" support flow.
func (l *Logger) Diagnostics() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.entries, "\r\n")
}
