// swift-tools-version:5.9
import PackageDescription

// Builds the real Cadence-win AppLog.swift (verbatim) with two stubs, and prints what it produces.
let package = Package(
    name: "Gen",
    targets: [.executableTarget(name: "Gen", path: "Sources/Gen")]
)
