package applog

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEventPayloadMapsLevelsAndText(t *testing.T) {
	cases := []struct {
		r     Record
		typ   uint16
		id    uint32
		cat   uint16
		text  string
		write bool
	}{
		{NewRecord(CatWriter, OpWriteLog, OK(), 12), EventInformation, 101, 2, "writer write.log ok 12ms", true},
		{NewRecord(CatStore, OpDayLoad, Failed(CodeBusy), 3), EventError, 100, 1, "store day.load failed code=busy 3ms", true},
		{NewRecord(CatStore, OpStoreOpen, Failed(CodeMissing), 3), EventInformation, 100, 1, "store store.open failed code=missing 3ms", true},
		{NewRecord(CatPresence, OpPresenceDeliver, Retry(CodeBusy, 1), 0), EventWarning, 102, 3, "presence presence.deliver retry code=busy attempt=1 0ms", true},
		{NewRecord(CatUI, OpWriteLog, OK(), 300), EventWarning, 104, 5, "ui write.log ok 300ms", true},
		{NewRecord(CatHousekeeping, OpJobAgent, GaveUp(CodeAgentNotReady, 3), 40), EventError, 103, 4, "housekeeping job.agent gave up code=agent_not_ready attempt=3 40ms", true},
		{NewRecord(CatPresence, OpPresenceSample, OK(), 1), 0, 0, 0, "", false},
	}
	for _, c := range cases {
		typ, id, cat, text, ok := EventPayload(c.r)
		if ok != c.write || typ != c.typ || id != c.id || cat != c.cat || text != c.text {
			t.Errorf("%s: got %d %d %d %q %v", c.r.Message(), typ, id, cat, text, ok)
		}
	}
}

// Ties the Event Log payload to the Swift original: for every record line in golden.txt (produced by the real
// AppLog.swift), the Event Log text is `<category> <Swift message>`, and it is written exactly when the Swift level
// is not debug, with the type chosen by the Swift level.
func TestEventPayloadMatchesSwiftGolden(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "parity", "golden.txt"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "record ") {
			continue
		}
		head, msg, _ := strings.Cut(line, " | ")
		f := strings.Fields(head) // record cat op name code ms clamped level
		cat, op, name, code, ms, level := f[1], f[2], f[3], f[4], f[5], f[7]
		msNum, _ := strconv.Atoi(ms)
		var o Outcome
		switch name {
		case "ok":
			o = OK()
		case "failed":
			o = Failed(Code(code))
		case "retry":
			o = Retry(Code(code), 2)
		default:
			o = GaveUp(Code(code), 3)
		}
		typ, _, _, text, ok := EventPayload(NewRecord(Category(cat), Operation(op), o, msNum))
		if ok != (level != "debug") {
			t.Fatalf("%s: written=%v for Swift level %s", line, ok, level)
		}
		if !ok {
			continue
		}
		want := map[string]uint16{"info": EventInformation, "notice": EventWarning, "error": EventError}[level]
		if typ != want || text != cat+" "+msg {
			t.Fatalf("%s: got type %d %q", line, typ, text)
		}
		n++
	}
	if n < 3000 {
		t.Fatalf("only %d golden records checked", n)
	}
}
