import CadenceCore
import Foundation

// Runs the Mac AppLog.swift on macOS. Prints the same vocabulary/record lines as parity/swift (compared with
// golden.txt), the result-logging lines, then sends a sample through the real os.Logger sink.

func outcomes(_ code: LogCode) -> [(String, LogRecord.Outcome)] {
    [("ok", .ok), ("failed", .failed(code)), ("retry", .retry(code, attempt: 2)), ("gaveUp", .gaveUp(code, attempt: 3))]
}

print("categories", LogCategory.allCases.map(\.rawValue).joined(separator: ","))
print("operations", LogOperation.allCases.map(\.rawValue).joined(separator: ","))
print("codes", LogCode.allCases.map(\.rawValue).joined(separator: ","))
print("slowMillis", LogRecord.slowMillis)

let cats = LogCategory.allCases
for (i, op) in LogOperation.allCases.enumerated() {
    let category = cats[i % cats.count]
    for code in LogCode.allCases {
        for (name, outcome) in outcomes(code) {
            for ms in [-5, 0, 12, 249, 250, 1000] {
                let r = LogRecord(category, op, outcome, millis: ms)
                print("record", category.rawValue, op.rawValue, name, code.rawValue, ms, r.millis, r.level, "|", r.message)
            }
        }
    }
}
for category in cats {
    let r = LogRecord(category, .writeLog, .ok, millis: 1)
    print("category", category.rawValue, r.level, "|", r.message)
}

// The Mac-only mapping StoreFailure.Kind -> LogCode, through AppLogSink.log(_:_:_:since:).
final class Capture: AppLogSink, @unchecked Sendable {
    var records: [LogRecord] = []
    func log(_ record: LogRecord) { records.append(record) }
}
let cap = Capture()
for kind in StoreFailure.Kind.allCases {
    cap.log(.store, .dayLoad, Result<Int, StoreFailure>.failure(StoreFailure(kind: kind)), since: Stopwatch())
}
cap.log(.writer, .writeLog, Result<Int, StoreFailure>.success(1), since: Stopwatch())
for r in cap.records {
    let m = r.message.split(separator: " ").dropLast().joined(separator: " ")
    print("resultlog", m)
}

// The real os.Logger sink: a sample of records under a unique subsystem, read back by CI with `log show`.
if let subsystem = ProcessInfo.processInfo.environment["APPLOG_SUBSYSTEM"] {
    let sink = OSLogSink(subsystem: subsystem)
    var n = 0
    for (i, op) in LogOperation.allCases.enumerated() {
        let category = cats[i % cats.count]
        for (name, outcome) in [("ok", LogRecord.Outcome.ok), ("failed", .failed(.busy)), ("retry", .retry(.denied, attempt: 1)), ("gaveUp", .gaveUp(.diskFull, attempt: 3))] {
            _ = name
            let r = LogRecord(category, op, outcome, millis: 7 + i)
            sink.log(r)
            if r.level != .debug {
                FileHandle.standardError.write(Data("oslog \(category.rawValue) \(r.level) | \(r.message)\n".utf8))
                n += 1
            }
        }
    }
    FileHandle.standardError.write(Data("oslog-count \(n)\n".utf8))
}
