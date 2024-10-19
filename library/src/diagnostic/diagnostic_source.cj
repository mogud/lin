package lin.diagnostic

public struct Location {
    public Location(let offset: Int64, let length: Int64) {}
}

public enum DiagnosticLineStatus {
    Normal | CodeModify | CodeAdd
}

public class DiagnosticLine {
    public DiagnosticLine(
        public let line: Int64,
        public let offset: Int64,
        public let leadingSpaceCount: Int64,
        public let text: String,
        public let unicodeLength: Int64,
        public let lineStatus: DiagnosticLineStatus
    ) {}
}

public interface DiagnosticSource {
    prop path: String

    func getLineInfo(offset: Int64): ?(line: Int64, offset: Int64)
    func locationOf(line: Int64, column: Int64, length: Int64): ?Location
    func diagnosticLineOf(line: Int64): ?DiagnosticLine
    func firstDiagnosticLine(location: Location): ?DiagnosticLine
    func lines(): Iterator<DiagnosticLine>
}

public abstract class AbstractDiagnosticSource <: DiagnosticSource {
    public open prop path: String {
        get() {
            "???"
        }
    }

    public open func locationOf(line: Int64, column: Int64, length: Int64): ?Location {
        let diagnosticLine = diagnosticLineOf(line)

        return match (diagnosticLine) {
            case Some(diagnosticLine) => Location(diagnosticLine.offset + column - 1, length)
            case None => None
        }
    }
}