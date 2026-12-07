package applog

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLineHasOnlyFixedFields(t *testing.T) {
	l := New("")
	l.now = func() time.Time { return time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC) }
	l.Log(CatStorage, OpSave, FailIO, 42*time.Millisecond, 5)
	want := "2026-12-08T01:02:03Z storage save io 42ms code=5"
	if got := l.Diagnostics(); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestOutOfRangeEnumsAreSafe(t *testing.T) {
	l := New("")
	l.Log(Category(99), Operation(99), Failure(99), 0, 0)
	if !strings.Contains(l.Diagnostics(), "unknown unknown unknown") {
		t.Fatal(l.Diagnostics())
	}
}

func TestRingBounded(t *testing.T) {
	l := New("")
	for i := 0; i < maxEntries+50; i++ {
		l.Log(CatApp, OpLaunch, FailNone, 0, i)
	}
	if n := len(strings.Split(l.Diagnostics(), "\r\n")); n != maxEntries {
		t.Fatal(n)
	}
}

func TestFileWrittenUnderUserDir(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x", "d.log")
	l := New(p)
	l.Log(CatApp, OpLaunch, FailNone, 0, 0)
	l2 := New(p)
	_ = l2
	if _, err := filepathStat(p); err != nil {
		t.Fatal(err)
	}
}
