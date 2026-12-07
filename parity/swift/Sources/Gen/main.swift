import Foundation

// Emits, from the real AppLog.swift, everything the Go port must reproduce byte for byte.

func outcomes(_ code: LogCode) -> [(String, LogRecord.Outcome)] {
    [("ok", .ok), ("failed", .failed(code)), ("retry", .retry(code, attempt: 2)), ("gaveUp", .gaveUp(code, attempt: 3))]
}

print("categories", LogCategory.allCases.map(\.rawValue).joined(separator: ","))
print("operations", LogOperation.allCases.map(\.rawValue).joined(separator: ","))
print("codes", LogCode.allCases.map(\.rawValue).joined(separator: ","))
print("slowMillis", LogRecord.slowMillis)

// A category never changes level or message, so every category is shown once and the rest cycle through them.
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

// File sink: same fixed sequence as the Go test, timestamps blanked.
let dir = FileManager.default.temporaryDirectory.appendingPathComponent("gen-\(UUID().uuidString)")
defer { try? FileManager.default.removeItem(at: dir) }
let file = dir.appendingPathComponent("logs").appendingPathComponent("app.log")
let sink = FileLogSink(file: file)
sink.log(LogRecord(.writer, .writeLog, .ok, millis: 12))
sink.log(LogRecord(.store, .dayLoad, .failed(.busy), millis: 3))
sink.log(LogRecord(.presence, .presenceSample, .ok, millis: 1))
sink.log(LogRecord(.presence, .presenceSample, .ok, millis: 300))
sink.log(LogRecord(.housekeeping, .jobAgent, .gaveUp(.agentNotReady, attempt: 3), millis: 40))
let text = try String(contentsOf: file, encoding: .utf8)
for line in text.split(separator: "\n", omittingEmptySubsequences: false) {
    let parts = line.split(separator: " ", maxSplits: 1).map(String.init)
    if parts.count == 2 { print("sinkline <T>", parts[1]) } else { print("sinkline-empty", line.count) }
}
print("sinkfirstfield-len", text.split(separator: " ").first.map { $0.count } ?? -1)

let roll = dir.appendingPathComponent("roll").appendingPathComponent("app.log")
let rs = FileLogSink(file: roll, maxBytes: 200)
var trace: [String] = []
for i in 0..<20 {
    rs.log(LogRecord(.writer, .writeLog, .ok, millis: 5))
    let size = (try? FileManager.default.attributesOfItem(atPath: roll.path))?[.size] as? Int ?? -1
    let oldSize = (try? FileManager.default.attributesOfItem(atPath: roll.appendingPathExtension("1").path))?[.size] as? Int ?? -1
    trace.append("\(i):\(size)/\(oldSize)")
}
print("rollover", trace.joined(separator: " "))
