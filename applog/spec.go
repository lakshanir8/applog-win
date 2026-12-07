// Package applog is a privacy-by-construction diagnostic logger.
//
// Only closed vocabularies are accepted: Category, Operation and Failure are
// fixed enums, so a caller cannot pass free text (titles, notes, paths).
// A record holds a timestamp, those three words, a duration and an error code.
//
// PLACEHOLDER VOCABULARY: the values below are scaffolding until the Mac
// AppLog.swift and SPEC export arrive; they must be replaced 1:1 from it.
package applog

type Category uint8

const (
	CatUnknown Category = iota
	CatApp
	CatStorage
	CatSync
)

var categoryNames = [...]string{"unknown", "app", "storage", "sync"}

type Operation uint8

const (
	OpUnknown Operation = iota
	OpLaunch
	OpLoad
	OpSave
)

var operationNames = [...]string{"unknown", "launch", "load", "save"}

type Failure uint8

const (
	FailNone Failure = iota
	FailUnknown
	FailIO
	FailDenied
	FailInvalid
)

var failureNames = [...]string{"ok", "unknown", "io", "denied", "invalid"}

func (c Category) String() string  { return pick(categoryNames[:], int(c), "unknown") }
func (o Operation) String() string { return pick(operationNames[:], int(o), "unknown") }
func (f Failure) String() string   { return pick(failureNames[:], int(f), "unknown") }

func pick(n []string, i int, def string) string {
	if i < 0 || i >= len(n) {
		return def
	}
	return n[i]
}

// Parse* map arbitrary input onto the closed vocabulary; anything else becomes "unknown".
func ParseCategory(s string) Category {
	for i, n := range categoryNames {
		if n == s {
			return Category(i)
		}
	}
	return CatUnknown
}
func ParseOperation(s string) Operation {
	for i, n := range operationNames {
		if n == s {
			return Operation(i)
		}
	}
	return OpUnknown
}
func ParseFailure(s string) Failure {
	for i, n := range failureNames {
		if n == s {
			return Failure(i)
		}
	}
	return FailUnknown
}
