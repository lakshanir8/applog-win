package applog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// parityOutput reproduces, with the Go port, exactly what parity/swift (the verbatim
// Cadence-win AppLog.swift) prints. CI regenerates the Swift side on every run and
// fails if it differs from parity/golden.txt; this test fails if Go differs from it.
func parityOutput(t *testing.T) string {
	var b strings.Builder
	join := func(n int, f func(i int) string) string {
		var x []string
		for i := 0; i < n; i++ {
			x = append(x, f(i))
		}
		return strings.Join(x, ",")
	}
	fmt.Fprintln(&b, "categories", join(len(Categories), func(i int) string { return string(Categories[i]) }))
	fmt.Fprintln(&b, "operations", join(len(Operations), func(i int) string { return string(Operations[i]) }))
	fmt.Fprintln(&b, "codes", join(len(Codes), func(i int) string { return string(Codes[i]) }))
	fmt.Fprintln(&b, "slowMillis", SlowMillis)

	for i, op := range Operations {
		cat := Categories[i%len(Categories)]
		for _, code := range Codes {
			outs := []struct {
				name string
				o    Outcome
			}{{"ok", OK()}, {"failed", Failed(code)}, {"retry", Retry(code, 2)}, {"gaveUp", GaveUp(code, 3)}}
			for _, x := range outs {
				for _, ms := range []int{-5, 0, 12, 249, 250, 1000} {
					r := NewRecord(cat, op, x.o, ms)
					fmt.Fprintln(&b, "record", cat, op, x.name, code, ms, r.Millis, r.Level(), "|", r.Message())
				}
			}
		}
	}
	for _, cat := range Categories {
		r := NewRecord(cat, OpWriteLog, OK(), 1)
		fmt.Fprintln(&b, "category", cat, r.Level(), "|", r.Message())
	}

	dir := t.TempDir()
	fixed := func() time.Time { return time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC) }
	s := NewFileSink(filepath.Join(dir, "logs", "app.log"))
	s.Now = fixed
	s.Log(NewRecord(CatWriter, OpWriteLog, OK(), 12))
	s.Log(NewRecord(CatStore, OpDayLoad, Failed(CodeBusy), 3))
	s.Log(NewRecord(CatPresence, OpPresenceSample, OK(), 1))
	s.Log(NewRecord(CatPresence, OpPresenceSample, OK(), 300))
	s.Log(NewRecord(CatHousekeeping, OpJobAgent, GaveUp(CodeAgentNotReady, 3), 40))
	raw, _ := os.ReadFile(s.File)
	text := string(raw)
	for _, line := range strings.Split(text, "\n") {
		parts := strings.SplitN(line, " ", 2)
		if len(parts) == 2 {
			fmt.Fprintln(&b, "sinkline <T>", parts[1])
		} else {
			fmt.Fprintln(&b, "sinkline-empty", len(line))
		}
	}
	fmt.Fprintln(&b, "sinkfirstfield-len", len(strings.Fields(text)[0]))

	rs := NewFileSink(filepath.Join(dir, "roll", "app.log"))
	rs.Now = fixed
	rs.MaxBytes = 200
	var trace []string
	size := func(p string) int64 {
		if st, err := os.Stat(p); err == nil {
			return st.Size()
		}
		return -1
	}
	for i := 0; i < 20; i++ {
		rs.Log(NewRecord(CatWriter, OpWriteLog, OK(), 5))
		trace = append(trace, fmt.Sprintf("%d:%d/%d", i, size(rs.File), size(rs.File+".1")))
	}
	fmt.Fprintln(&b, "rollover", strings.Join(trace, " "))
	return b.String()
}

func TestParityWithSwiftGolden(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("..", "parity", "golden.txt"))
	if err != nil {
		t.Fatalf("parity/golden.txt missing: %v", err)
	}
	got := parityOutput(t)
	if got == string(want) {
		return
	}
	gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	for i := 0; i < len(gl) && i < len(wl); i++ {
		if gl[i] != wl[i] {
			t.Fatalf("line %d differs\n go:    %s\n swift: %s", i+1, gl[i], wl[i])
		}
	}
	t.Fatalf("length differs: go %d lines, swift %d lines", len(gl), len(wl))
}
