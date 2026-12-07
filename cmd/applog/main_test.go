package main

import (
	"testing"

)

func TestParseAcceptsOnlyFixedVocabulary(t *testing.T) {
	good := [][]string{
		{"writer", "write.log", "ok", "12"},
		{"store", "day.load", "failed", "busy", "3"},
		{"presence", "presence.deliver", "retry", "busy", "1", "0"},
		{"housekeeping", "job.agent", "gaveup", "agent_not_ready", "3", "40"},
	}
	want := []string{"write.log ok 12ms", "day.load failed code=busy 3ms",
		"presence.deliver retry code=busy attempt=1 0ms", "job.agent gave up code=agent_not_ready attempt=3 40ms"}
	for i, a := range good {
		r, ok := parse(a)
		if !ok || r.Message() != want[i] {
			t.Fatalf("%v -> %v %q", a, ok, r.Message())
		}
	}
	bad := [][]string{
		{"writer", "my private note", "ok", "1"},
		{"notes", "write.log", "ok", "1"},
		{"writer", "write.log", "ok", "x"},
		{"writer", "write.log", "failed", "C:\\secret\\file.txt", "1"},
		{"writer", "write.log", "failed", "1"},
		{"writer", "write.log", "ok", "extra", "1"},
		{"writer", "write.log", "exploded", "1"},
	}
	for _, a := range bad {
		if r, ok := parse(a); ok {
			t.Fatalf("accepted %v as %q", a, r.Message())
		}
	}
}
