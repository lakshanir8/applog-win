package applog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVocabularyIsFixed(t *testing.T) {
	if len(Categories) != 5 || len(Operations) != 22 || len(Codes) != 9 {
		t.Fatal(len(Categories), len(Operations), len(Codes))
	}
	if string(CodeNewerSchema) != "newer_schema" || string(CodeDiskFull) != "disk_full" || string(CodeAgentNotReady) != "agent_not_ready" {
		t.Fatal("code words")
	}
}

func TestMessages(t *testing.T) {
	cases := map[string]Record{
		"write.log ok 12ms":                                     NewRecord(CatWriter, OpWriteLog, OK(), 12),
		"day.load failed code=busy 3ms":                         NewRecord(CatStore, OpDayLoad, Failed(CodeBusy), 3),
		"presence.deliver retry code=busy attempt=1 0ms":        NewRecord(CatPresence, OpPresenceDeliver, Retry(CodeBusy, 1), 0),
		"job.agent gave up code=agent_not_ready attempt=3 40ms": NewRecord(CatHousekeeping, OpJobAgent, GaveUp(CodeAgentNotReady, 3), 40),
	}
	for want, r := range cases {
		if r.Message() != want {
			t.Errorf("got %q want %q", r.Message(), want)
		}
	}
}

func TestNegativeMillisClampToZero(t *testing.T) {
	if NewRecord(CatUI, OpWriteLog, OK(), -5).Millis != 0 {
		t.Fatal()
	}
}

func TestLevels(t *testing.T) {
	cases := []struct {
		r    Record
		want Level
	}{
		{NewRecord(CatStore, OpStoreOpen, Failed(CodeMissing), 1), Info},
		{NewRecord(CatStore, OpStoreOpen, Failed(CodeCorrupt), 1), Error},
		{NewRecord(CatStore, OpStoreOpen, GaveUp(CodeMissing, 2), 1), Error},
		{NewRecord(CatStore, OpStoreOpen, Retry(CodeBusy, 1), 1), Notice},
		{NewRecord(CatWriter, OpWriteLog, OK(), 249), Info},
		{NewRecord(CatWriter, OpWriteLog, OK(), 250), Notice},
		{NewRecord(CatPresence, OpPresenceSample, OK(), 1), Debug},
		{NewRecord(CatPresence, OpPresenceSample, OK(), 300), Notice},
		{NewRecord(CatPresence, OpPresenceSave, OK(), 1), Info},
	}
	for _, c := range cases {
		if got := c.r.Level(); got != c.want {
			t.Errorf("%s: got %v want %v", c.r.Message(), got, c.want)
		}
	}
}

func sink(t *testing.T) *FileSink {
	s := NewFileSink(filepath.Join(t.TempDir(), "logs", "app.log"))
	s.Now = func() time.Time { return time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC) }
	return s
}

func TestFileLineFormatAndDebugDropped(t *testing.T) {
	s := sink(t)
	s.Log(NewRecord(CatPresence, OpPresenceSample, OK(), 1))
	s.Log(NewRecord(CatWriter, OpWriteLog, OK(), 12))
	b, _ := os.ReadFile(s.File)
	if string(b) != "2026-12-08T01:02:03Z writer write.log ok 12ms\n" {
		t.Fatalf("%q", b)
	}
}

func TestRotationKeepsOnePreviousFile(t *testing.T) {
	s := sink(t)
	s.MaxBytes = 100
	for i := 0; i < 20; i++ {
		s.Log(NewRecord(CatWriter, OpWriteLog, OK(), i))
	}
	if _, err := os.Stat(s.File + ".1"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.File + ".2"); err == nil {
		t.Fatal("more than one previous file")
	}
	if st, _ := os.Stat(s.File); st.Size() > 100+60 {
		t.Fatal(st.Size())
	}
}

func TestWriteFailureIsSwallowed(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	os.WriteFile(blocker, []byte("x"), 0o600)
	s := NewFileSink(filepath.Join(blocker, "sub", "app.log")) // parent is a file: cannot create
	s.Log(NewRecord(CatWriter, OpWriteLog, Failed(CodeDenied), 1))
}

func TestDiagnosticsTailAcrossRotation(t *testing.T) {
	s := sink(t)
	s.MaxBytes = 100
	for i := 0; i < 10; i++ {
		s.Log(NewRecord(CatWriter, OpWriteLog, OK(), i))
	}
	d := Diagnostics(s.File, 3)
	if n := len(strings.Split(d, "\n")); n != 3 || !strings.HasSuffix(d, "write.log ok 9ms") {
		t.Fatalf("%q", d)
	}
}

func TestDataDirIsPerUser(t *testing.T) {
	t.Setenv("CADENCE_DATA_DIR", "")
	t.Setenv("LOCALAPPDATA", filepath.Join("C", "Users", "u", "AppData", "Local"))
	f, _ := DefaultFile()
	if f != filepath.Join("C", "Users", "u", "AppData", "Local", "Cadence", "logs", "app.log") {
		t.Fatal(f)
	}
}
