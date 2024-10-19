package lin.diagnostic

// public func writeLevelTitle(level: DiagnosticLevel): Unit {
//     match (level) {
//         case DiagnosticLevel.Error => write("error", DiagnosticRenderColor.Red)
//         case DiagnosticLevel.Warning => write("warning", DiagnosticRenderColor.Yellow)
//         case DiagnosticLevel.Note => write("note", DiagnosticRenderColor.Blue)
//         case DiagnosticLevel.Help => write("help", DiagnosticRenderColor.White)
//     }
// }

public class Diagnostic {
    public Diagnostic(
        public let source: AbstractDiagnosticSource,
        public let code: Int64,
        public let message: String,
        // public let level: DiagnosticLevel, // 可以考虑第一个 hint 的等级就是整个
        // public let location: Location, // 可以考虑第一个 hint 的位置就是 diagnostic 的位置
        public let hints: Array<DiagnosticHint>,
        public let blocks: Array<DiagnosticBlock>,
        public let next: ?Diagnostic
    ) { }
}

// changjie 的错误必然有一个 hint