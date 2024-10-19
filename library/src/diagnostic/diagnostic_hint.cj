package lin.diagnostic

import std.collection.ArrayList

public class DiagnosticHint {
    public DiagnosticHint(
        public let level: ?DiagnosticLevel,
        public let start: Location,
        public let end: ?Location,
        public let messages: Array<DiagnosticLevelMessage>
    ) {}

    public init(level: ?DiagnosticLevel, start: Location, messages: Array<DiagnosticLevelMessage>) {
        this(level, start, None, messages)
    }
}
