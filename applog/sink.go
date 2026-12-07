package applog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Sink is where records go: a file in the app, a capture in tests.
type Sink interface{ Log(Record) }

// DefaultMaxBytes matches the Windows reference FileLogSink (1 MB).
const DefaultMaxBytes = 1_000_000

// DataDir is the per-user data folder, the Windows twin of
// ~/Library/Application Support/Cadence: %LOCALAPPDATA%\Cadence. No admin needed.
// CADENCE_DATA_DIR overrides it.
func DataDir() (string, error) {
	if d := os.Getenv("CADENCE_DATA_DIR"); d != "" {
		return d, nil
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "Cadence"), nil
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".cadence"), nil
}

// DefaultFile is <data folder>\logs\app.log.
func DefaultFile() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "logs", "app.log"), nil
}

// FileSink appends `<ISO8601 UTC time> <category> <message>` lines. Debug records
// are dropped. Past MaxBytes the file moves to <file>.1 (one previous file kept).
// Write failures are swallowed: logging never breaks a write.
type FileSink struct {
	File     string
	MaxBytes int64
	Now      func() time.Time
	mu       sync.Mutex
}

func NewFileSink(file string) *FileSink {
	return &FileSink{File: file, MaxBytes: DefaultMaxBytes, Now: time.Now}
}

func (s *FileSink) Log(r Record) {
	if r.Level() == Debug {
		return
	}
	line := fmt.Sprintf("%s %s %s\n", s.Now().UTC().Format("2006-01-02T15:04:05Z"), r.Category, r.Message())
	s.mu.Lock()
	defer s.mu.Unlock()
	// 0700 / 0600 mirror the Mac modes; on Windows the user profile ACL is what protects the files.
	if os.MkdirAll(filepath.Dir(s.File), 0o700) != nil {
		return
	}
	if st, err := os.Stat(s.File); err == nil && st.Size() >= s.MaxBytes {
		_ = os.Remove(s.File + ".1")
		_ = os.Rename(s.File, s.File+".1")
	}
	f, err := os.OpenFile(s.File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

// Diagnostics returns the last n lines (previous file first, then current) for a
// "copy diagnostics" support flow. It holds only what Record.Message builds.
func Diagnostics(file string, n int) string {
	var lines []string
	for _, p := range []string{file + ".1", file} {
		if b, err := os.ReadFile(p); err == nil {
			lines = append(lines, strings.Split(strings.TrimRight(string(b), "\r\n"), "\n")...)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// Stopwatch is milliseconds since it was made, on a monotonic clock.
type Stopwatch struct{ start time.Time }

func NewStopwatch() Stopwatch   { return Stopwatch{time.Now()} }
func (s Stopwatch) Millis() int { return int(time.Since(s.start).Milliseconds()) }

// System is the default sink: the per-user app.log.
func System() Sink {
	f, err := DefaultFile()
	if err != nil {
		return discard{}
	}
	return NewFileSink(f)
}

type discard struct{}

func (discard) Log(Record) {}
