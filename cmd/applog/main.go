// applog: tiny CLI around the logger. Commands: log <category> <op> <failure> <ms> <code>, show.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Lakinstinct/cadence-applog-win/applog"
)

func main() {
	p, err := applog.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "no log location")
		os.Exit(1)
	}
	l := applog.New(p)
	if len(os.Args) > 1 && os.Args[1] == "show" {
		b, _ := os.ReadFile(p)
		fmt.Print(string(b))
		return
	}
	if len(os.Args) == 7 && os.Args[1] == "log" {
		ms, _ := strconv.Atoi(os.Args[5])
		code, _ := strconv.Atoi(os.Args[6])
		l.Log(applog.ParseCategory(os.Args[2]), applog.ParseOperation(os.Args[3]),
			applog.ParseFailure(os.Args[4]), time.Duration(ms)*time.Millisecond, code)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: applog show | applog log <category> <op> <failure> <ms> <code>")
	os.Exit(2)
}
