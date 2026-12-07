// Stub of Cadence's StoreFailure: only the kinds AppLog.swift maps (docs/SPEC.md section 4.6 sorting).
public struct StoreFailure: Error, Sendable {
    public enum Kind: Sendable, CaseIterable { case missing, busy, newerSchema, denied, diskFull, corrupt, invalid, other }
    public var kind: Kind
    public init(kind: Kind) { self.kind = kind }
}
