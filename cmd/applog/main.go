// applog: log <category> <operation> ok|failed|retry|gaveup [code] [attempt] <ms> | diagnostics [n] | path
// Arguments outside the fixed vocabulary are rejected, never logged.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/lakshanir8/applog-win/applog"
)

func die(m string) { fmt.Fprintln(os.Stderr, m); os.Exit(2) }

func main() {
	f, err := applog.DefaultFile()
	if err != nil {
		die("no per-user data folder")
	}
	a := os.Args[1:]
	if len(a) == 0 {
		die("usage: applog log <category> <operation> ok|failed|retry|gaveup [code] [attempt] <ms> | diagnostics [n] | path")
	}
	switch a[0] {
	case "path":
		fmt.Println(f)
	case "diagnostics":
		n := 200
		if len(a) > 1 {
			n, _ = strconv.Atoi(a[1])
		}
		fmt.Println(applog.Diagnostics(f, n))
	case "log":
		r, ok := parse(a[1:])
		if !ok {
			die("invalid record: category, operation, outcome and code must be from the fixed lists")
		}
		applog.System().Log(r) // app.log and the Application event log
	default:
		die("unknown command")
	}
}

func parse(a []string) (applog.Record, bool) {
	var z applog.Record
	if len(a) < 4 {
		return z, false
	}
	cat, op := applog.Category(a[0]), applog.Operation(a[1])
	if !has(applog.Categories, cat) || !has(applog.Operations, op) {
		return z, false
	}
	ms, err := strconv.Atoi(a[len(a)-1])
	if err != nil {
		return z, false
	}
	var o applog.Outcome
	switch a[2] {
	case "ok":
		if len(a) != 4 {
			return z, false
		}
		o = applog.OK()
	case "failed":
		if len(a) != 5 || !has(applog.Codes, applog.Code(a[3])) {
			return z, false
		}
		o = applog.Failed(applog.Code(a[3]))
	case "retry", "gaveup":
		n, e := strconv.Atoi(a[4])
		if len(a) != 6 || e != nil || !has(applog.Codes, applog.Code(a[3])) {
			return z, false
		}
		if a[2] == "retry" {
			o = applog.Retry(applog.Code(a[3]), n)
		} else {
			o = applog.GaveUp(applog.Code(a[3]), n)
		}
	default:
		return z, false
	}
	return applog.NewRecord(cat, op, o, ms), true
}

func has[T comparable](l []T, v T) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}
