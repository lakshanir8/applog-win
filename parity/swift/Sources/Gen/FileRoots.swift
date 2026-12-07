import Foundation

// Stub so the verbatim AppLog.swift compiles outside Cadence-win. AppLog.system is never used by Gen.
struct FileRootsStub { let logs: URL }
enum FileRoots {
    static func resolve(environment: [String: String], userHome: URL) -> FileRootsStub {
        FileRootsStub(logs: userHome.appendingPathComponent("logs"))
    }
}
