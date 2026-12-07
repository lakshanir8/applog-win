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

// DataFolderName is AppIdentity.dataFolderName in the Cadence-win source (ws/win-app).
const DataFolderName = "CadenceWin"

// Roots resolves the home folder like FileRoots.resolve on Windows (SPEC 7.4):
// CADENCE_HOME when set (a leading ~ means the user's home), otherwise
// %LOCALAPPDATA%\CadenceWin, falling back to <home>\AppData\Local when LOCALAPPDATA
// is empty. Pure: pass the environment and the user's home.
func Roots(env func(string) string, userHome string) string {
	if e := env("CADENCE_HOME"); e != "" {
		switch {
		case e == "~":
			return filepath.Clean(userHome)
		case strings.HasPrefix(e, "~/") || strings.HasPrefix(e, `~\`):
			return filepath.Join(userHome, e[2:])
		}
		return filepath.Clean(e)
	}
	local := env("LOCALAPPDATA")
	if local == "" {
		local = filepath.Join(userHome, "AppData", "Local")
	}
	return filepath.Join(local, DataFolderName)
}

// DataDir is the per-user data folder. No admin needed.
func DataDir() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return Roots(os.Getenv, h), nil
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

// System is the default sink, the counterpart of AppLog.system: the per-user app.log and the Windows
// Application event log (the Mac OSLogSink counterpart).
func System() Sink {
	f, err := DefaultFile()
	if err != nil {
		return NewEventLogSink()
	}
	return Multi{NewFileSink(f), NewEventLogSink()}
}

type discard struct{}

func (discard) Log(Record) {}

func asStoreFailure(err error, out *StoreFailure) bool {
	for err != nil {
		if sf, ok := err.(StoreFailure); ok {
			*out = sf
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
