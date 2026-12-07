// swift-tools-version:5.9
import PackageDescription

// Builds the MAC AppLog.swift (verbatim, copied in by CI from parity/mac/AppLog.swift) on macOS, with a stub of the
// one thing it imports from Cadence: CadenceCore.StoreFailure.
let package = Package(
    name: "GenMac",
    targets: [
        .target(name: "CadenceCore", path: "Sources/CadenceCore"),
        .executableTarget(name: "GenMac", dependencies: ["CadenceCore"], path: "Sources/GenMac"),
    ]
)
