package applog

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The vocabulary and the message/level logic are compared with the Mac AppLog.swift itself
// (parity/mac/AppLog.swift, verbatim from the Cadence repo), not with a copy of the lists.

func swiftEnum(t *testing.T, src, name string) []string {
	m := regexp.MustCompile(`(?s)enum ` + name + `:[^{]*\{(.*?)\n\}`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("enum %s not found", name)
	}
	body := m[1]
	if i := strings.Index(body, "public init"); i >= 0 {
		body = body[:i]
	}
	var out []string
	for _, l := range strings.Split(body, "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "case ") {
			continue
		}
		l = strings.TrimPrefix(l, "case ")
		if i := strings.Index(l, " = \""); i >= 0 {
			out = append(out, strings.Trim(l[i+3:], `"`))
			continue
		}
		for _, w := range strings.Split(l, ",") {
			out = append(out, strings.TrimSpace(w))
		}
	}
	return out
}

func TestVocabularyEqualsMacSource(t *testing.T) {
	b, err := os.ReadFile("../parity/mac/AppLog.swift")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	cmp := func(name string, got []string, want []string) {
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s\n go:  %v\n mac: %v", name, got, want)
		}
	}
	var cats, ops, codes []string
	for _, c := range Categories {
		cats = append(cats, string(c))
	}
	for _, o := range Operations {
		ops = append(ops, string(o))
	}
	for _, c := range Codes {
		codes = append(codes, string(c))
	}
	cmp("LogCategory", cats, swiftEnum(t, src, "LogCategory"))
	cmp("LogOperation", ops, swiftEnum(t, src, "LogOperation"))
	cmp("LogCode", codes, swiftEnum(t, src, "LogCode"))
	if !strings.Contains(src, "slowMillis = 250") {
		t.Error("slowMillis changed on the Mac")
	}
}

// The Mac file and the Windows reference differ only in the store-failure mapping and the file sink.
func TestMacAndWindowsReferenceShareTheRecordLogic(t *testing.T) {
	mac, _ := os.ReadFile("../parity/mac/AppLog.swift")
	win, _ := os.ReadFile("../parity/swift/Sources/Gen/AppLog.swift")
	block := func(s string) string {
		a := strings.Index(s, "public struct LogRecord")
		b := strings.Index(s, "/// Where records go")
		if a < 0 || b < a {
			t.Fatal("LogRecord block not found")
		}
		return s[a:b]
	}
	if block(string(mac)) != block(string(win)) {
		t.Fatal("LogRecord (level and message logic) differs between the Mac file and the Windows reference")
	}
	enums := func(s string) string {
		a := strings.Index(s, "public enum LogCategory")
		b := strings.Index(s, "public enum LogLevel")
		// drop the store-failure mapping, the only intended difference
		e := s[a:b]
		if i := strings.Index(e, "    public init(_ kind"); i >= 0 {
			e = e[:i]
		}
		if i := strings.Index(e, "    // `init(_ kind"); i >= 0 {
			e = e[:i]
		}
		return strings.TrimSpace(e)
	}
	if enums(string(mac)) != enums(string(win)) {
		t.Fatal("category, operation or code lists differ between the Mac file and the Windows reference")
	}
}
