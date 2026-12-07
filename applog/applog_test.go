package applog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

func TestDataFolderMatchesWindowsFileRoots(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	home := filepath.Join("C:", "Users", "u")
	if got := Roots(env(map[string]string{"LOCALAPPDATA": filepath.Join("L")}), home); got != filepath.Join("L", "CadenceWin") {
		t.Fatal(got)
	}
	if got := Roots(env(nil), home); got != filepath.Join(home, "AppData", "Local", "CadenceWin") {
		t.Fatal(got)
	}
	if got := Roots(env(map[string]string{"CADENCE_HOME": "~/x", "LOCALAPPDATA": "L"}), home); got != filepath.Join(home, "x") {
		t.Fatal(got)
	}
	if got := Roots(env(map[string]string{"CADENCE_HOME": "~"}), home); got != home {
		t.Fatal(got)
	}
	if got := Roots(env(map[string]string{"CADENCE_HOME": filepath.Join("D", "c")}), home); got != filepath.Join("D", "c") {
		t.Fatal(got)
	}
}

var lineShape = regexp.MustCompile(`^[a-z]+\.[A-Za-z]+ (ok|failed code=[a-z_]+|retry code=[a-z_]+ attempt=\d+|gave up code=[a-z_]+ attempt=\d+) \d+ms$`)

// Mirrors AppLogTests.everyOperationAndOutcomeIsShapedLikeALogLine.
func TestEveryOperationAndOutcomeIsShapedLikeALogLine(t *testing.T) {
	for _, op := range Operations {
		for _, code := range Codes {
			for _, o := range []Outcome{OK(), Failed(code), Retry(code, 2), GaveUp(code, 3)} {
				m := NewRecord(CatStore, op, o, 12).Message()
				if !lineShape.MatchString(m) {
					t.Fatalf("not shaped like a log line: %q", m)
				}
			}
		}
	}
}

// Mirrors AppLogTests.theFileSinkWritesOneShapedLinePerRecordAndKeepsNoFreeText.
func TestFileSinkOneShapedLinePerRecord(t *testing.T) {
	s := NewFileSink(filepath.Join(t.TempDir(), "logs", "app.log"))
	s.Log(NewRecord(CatWriter, OpWriteLog, OK(), 12))
	s.Log(NewRecord(CatStore, OpDayLoad, Failed(CodeBusy), 3))
	s.Log(NewRecord(CatPresence, OpPresenceSample, OK(), 1))
	b, _ := os.ReadFile(s.File)
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatal(lines)
	}
	for _, l := range lines {
		p := strings.SplitN(l, " ", 3)
		if len(p) != 3 || !lineShape.MatchString(p[2]) {
			t.Fatal(l)
		}
	}
}

// Mirrors AppLogTests.theFileRollsOverAtItsLimit (maxBytes 200, 20 records, size < 400).
func TestFileRollsOverAtItsLimit(t *testing.T) {
	s := NewFileSink(filepath.Join(t.TempDir(), "app.log"))
	s.MaxBytes = 200
	for i := 0; i < 20; i++ {
		s.Log(NewRecord(CatWriter, OpWriteLog, OK(), 5))
	}
	if _, err := os.Stat(s.File + ".1"); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(s.File); st.Size() >= 400 {
		t.Fatal(st.Size())
	}
}

func TestStoreFailureKindsMapToWords(t *testing.T) {
	want := map[StoreFailureKind]Code{KindMissing: CodeMissing, KindBusy: CodeBusy, KindNewerSchema: CodeNewerSchema,
		KindDenied: CodeDenied, KindDiskFull: CodeDiskFull, KindCorrupt: CodeCorrupt, KindInvalid: CodeInvalid, KindOther: CodeOther}
	for k, c := range want {
		if CodeFor(k) != c {
			t.Errorf("%s", k)
		}
	}
	if CodeFor("anything my secret title") != CodeOther {
		t.Fatal()
	}
}

type capture struct{ got []Record }

func (c *capture) Log(r Record) { c.got = append(c.got, r) }

func TestLogResultNeverLogsErrorText(t *testing.T) {
	c := &capture{}
	w := NewStopwatch()
	LogResult(c, CatStore, OpDayLoad, nil, w)
	LogResult(c, CatStore, OpDayLoad, StoreFailure{KindBusy}, w)
	LogResult(c, CatStore, OpDayLoad, fmt.Errorf("wrapped: %w", StoreFailure{KindDiskFull}), w)
	LogResult(c, CatStore, OpDayLoad, errors.New(`open C:\Users\me\notes-secret.txt: denied`), w)
	var m []string
	for _, r := range c.got {
		m = append(m, strings.Fields(r.Message())[1]+" "+strings.Fields(r.Message())[2])
		if strings.Contains(r.Message(), "secret") || strings.Contains(r.Message(), "C:") {
			t.Fatal(r.Message())
		}
	}
	if got := strings.Join(m, "|"); !strings.HasPrefix(got, "ok") && !strings.Contains(got, "code=disk_full") {
		t.Fatal(got)
	}
	if !strings.Contains(c.got[3].Message(), "code=other") || !strings.Contains(c.got[2].Message(), "code=disk_full") {
		t.Fatal(c.got)
	}
}

func TestDiagnosticsMissingFileIsEmpty(t *testing.T) {
	if Diagnostics(filepath.Join(t.TempDir(), "none.log"), 5) != "" {
		t.Fatal()
	}
}

// Mirrors the Mac `AppLogSink.log(_:_:_ result:since:)` run on macOS (parity/mac-extra.golden, checked by the
// swift-macos CI job): each store failure kind is logged by its word alone.
func TestLogResultMatchesMacExtraGolden(t *testing.T) {
	b, err := os.ReadFile("../parity/mac-extra.golden")
	if err != nil {
		t.Fatal(err)
	}
	c := &capture{}
	for _, k := range []StoreFailureKind{KindMissing, KindBusy, KindNewerSchema, KindDenied, KindDiskFull, KindCorrupt, KindInvalid, KindOther} {
		LogResult(c, CatStore, OpDayLoad, StoreFailure{k}, NewStopwatch())
	}
	LogResult(c, CatWriter, OpWriteLog, nil, NewStopwatch())
	var got []string
	for _, r := range c.got {
		f := strings.Fields(r.Message())
		got = append(got, "resultlog "+strings.Join(f[:len(f)-1], " "))
	}
	want := strings.Split(strings.TrimSpace(string(b)), "\n")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
