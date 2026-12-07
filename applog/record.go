// Package applog ports Cadence's AppLog.swift (Mac commit b720f22, Windows reference 80e41b8).
//
// A log line names a fixed category, a fixed operation, a fixed outcome word, an
// optional fixed failure code, an attempt number and milliseconds. No type here
// can hold free text, so a title, note, label or path cannot reach the log
// (SPEC 13).
package applog

import "strconv"

// Category is where a line comes from.
type Category string

const (
	CatStore        Category = "store"
	CatWriter       Category = "writer"
	CatPresence     Category = "presence"
	CatHousekeeping Category = "housekeeping"
	CatUI           Category = "ui"
)

// Categories lists every category, in the Mac declaration order.
var Categories = []Category{CatStore, CatWriter, CatPresence, CatHousekeeping, CatUI}

// Operation is what was done: a fixed list.
type Operation string

const (
	OpStoreOpen       Operation = "store.open"
	OpDayLoad         Operation = "day.load"
	OpWriteLog        Operation = "write.log"
	OpWritePlanAdd    Operation = "write.planAdd"
	OpWritePlanCommit Operation = "write.planCommit"
	OpWriteResolve    Operation = "write.resolve"
	OpWriteSeal       Operation = "write.seal"
	OpWriteReopen     Operation = "write.reopen"
	OpWriteDeclare    Operation = "write.declare"
	OpWriteSetStatus  Operation = "write.setStatus"
	OpWriteStandup    Operation = "write.standup"
	OpWriteSpoolDrain Operation = "write.spoolDrain"
	OpWriteBackup     Operation = "write.backup"
	OpWriteCollectors Operation = "write.collectors"
	OpPresenceSample  Operation = "presence.sample"
	OpPresenceEvent   Operation = "presence.event"
	OpPresenceSave    Operation = "presence.save"
	OpPresenceDeliver Operation = "presence.deliver"
	OpJobSpoolDrain   Operation = "job.spoolDrain"
	OpJobBackup       Operation = "job.backup"
	OpJobAgent        Operation = "job.agent"
	OpJobCollectors   Operation = "job.collectors"
)

// Operations lists every operation, in the Mac declaration order.
var Operations = []Operation{
	OpStoreOpen, OpDayLoad, OpWriteLog, OpWritePlanAdd, OpWritePlanCommit, OpWriteResolve,
	OpWriteSeal, OpWriteReopen, OpWriteDeclare, OpWriteSetStatus, OpWriteStandup,
	OpWriteSpoolDrain, OpWriteBackup, OpWriteCollectors, OpPresenceSample, OpPresenceEvent,
	OpPresenceSave, OpPresenceDeliver, OpJobSpoolDrain, OpJobBackup, OpJobAgent, OpJobCollectors,
}

// Code is why something failed, as a fixed word (SPEC 4.6), never the failure's own text.
type Code string

const (
	CodeMissing       Code = "missing"
	CodeBusy          Code = "busy"
	CodeNewerSchema   Code = "newer_schema"
	CodeDenied        Code = "denied"
	CodeDiskFull      Code = "disk_full"
	CodeCorrupt       Code = "corrupt"
	CodeInvalid       Code = "invalid"
	CodeOther         Code = "other"
	CodeAgentNotReady Code = "agent_not_ready"
)

// Codes lists every code, in the Mac declaration order.
var Codes = []Code{CodeMissing, CodeBusy, CodeNewerSchema, CodeDenied, CodeDiskFull, CodeCorrupt, CodeInvalid, CodeOther, CodeAgentNotReady}

type Level int

const (
	Debug Level = iota
	Info
	Notice
	Error
)

func (l Level) String() string { return [...]string{"debug", "info", "notice", "error"}[l] }

type outcomeKind int

const (
	kindOK outcomeKind = iota
	kindFailed
	kindRetry
	kindGaveUp
)

// Outcome is how an operation went.
type Outcome struct {
	kind    outcomeKind
	code    Code
	attempt int
}

func OK() Outcome                        { return Outcome{kind: kindOK} }
func Failed(c Code) Outcome              { return Outcome{kindFailed, c, 0} }
func Retry(c Code, attempt int) Outcome  { return Outcome{kindRetry, c, attempt} }
func GaveUp(c Code, attempt int) Outcome { return Outcome{kindGaveUp, c, attempt} }

// SlowMillis: a success at or above this is a notice, not info.
const SlowMillis = 250

// Record is one log line: an operation, how it went and how long it took.
type Record struct {
	Category  Category
	Operation Operation
	Outcome   Outcome
	Millis    int
}

// NewRecord clamps negative milliseconds to 0, like the Mac init.
func NewRecord(c Category, op Operation, o Outcome, millis int) Record {
	if millis < 0 {
		millis = 0
	}
	return Record{c, op, o, millis}
}

// Level: failures are errors, a retry or a slow success is a notice, a presence
// sample is debug, and a store that does not exist yet is a first run (info).
func (r Record) Level() Level {
	switch r.Outcome.kind {
	case kindFailed:
		if r.Outcome.code == CodeMissing {
			return Info
		}
		return Error
	case kindGaveUp:
		return Error
	case kindRetry:
		return Notice
	}
	if r.Millis >= SlowMillis {
		return Notice
	}
	if r.Operation == OpPresenceSample {
		return Debug
	}
	return Info
}

// Message: `write.log ok 12ms`, `day.load failed code=busy 3ms`,
// `presence.deliver retry code=busy attempt=1 0ms`.
func (r Record) Message() string {
	var how string
	switch r.Outcome.kind {
	case kindOK:
		how = "ok"
	case kindFailed:
		how = "failed code=" + string(r.Outcome.code)
	case kindRetry:
		how = "retry code=" + string(r.Outcome.code) + " attempt=" + strconv.Itoa(r.Outcome.attempt)
	case kindGaveUp:
		how = "gave up code=" + string(r.Outcome.code) + " attempt=" + strconv.Itoa(r.Outcome.attempt)
	}
	return string(r.Operation) + " " + how + " " + strconv.Itoa(r.Millis) + "ms"
}

// StoreFailureKind mirrors StoreFailure.Kind in the Cadence store port.
type StoreFailureKind string

const (
	KindMissing     StoreFailureKind = "missing"
	KindBusy        StoreFailureKind = "busy"
	KindNewerSchema StoreFailureKind = "newerSchema"
	KindDenied      StoreFailureKind = "denied"
	KindDiskFull    StoreFailureKind = "diskFull"
	KindCorrupt     StoreFailureKind = "corrupt"
	KindInvalid     StoreFailureKind = "invalid"
	KindOther       StoreFailureKind = "other"
)

// CodeFor maps a store failure kind onto its log word (Mac LogCode.init(_ kind:)).
// An unknown kind becomes "other", never its own text.
func CodeFor(k StoreFailureKind) Code {
	switch k {
	case KindMissing:
		return CodeMissing
	case KindBusy:
		return CodeBusy
	case KindNewerSchema:
		return CodeNewerSchema
	case KindDenied:
		return CodeDenied
	case KindDiskFull:
		return CodeDiskFull
	case KindCorrupt:
		return CodeCorrupt
	case KindInvalid:
		return CodeInvalid
	}
	return CodeOther
}

// StoreFailure is an error that carries only a kind; its text is never logged.
type StoreFailure struct{ Kind StoreFailureKind }

func (f StoreFailure) Error() string { return "store failure: " + string(f.Kind) }

// LogResult logs a result's outcome with the time since watch (Mac AppLogSink.log(_:_:_:since:)).
// A nil err is ok. A StoreFailure is logged by its kind alone. Any other error is
// logged as "other": its text can quote a title or a path, so it never reaches the log.
func LogResult(s Sink, c Category, op Operation, err error, watch Stopwatch) {
	o := OK()
	if err != nil {
		k := KindOther
		var sf StoreFailure
		if asStoreFailure(err, &sf) {
			k = sf.Kind
		}
		o = Failed(CodeFor(k))
	}
	s.Log(NewRecord(c, op, o, watch.Millis()))
}
