package lin.diagnostic

public class DiagnosticBlock {
    public DiagnosticBlock(
        public let source: ?DiagnosticSource,
        public let message: DiagnosticLevelMessage,
        public let hints: Array<DiagnosticHint>
    ) {}

    public init(message: DiagnosticLevelMessage, hints: Array<DiagnosticHint>) {
        this(None, message, hints)
    }
}
