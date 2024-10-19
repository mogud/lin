package lin.diagnostic

import std.collection.ArrayList

public class DiagnosticMemorySource <: AbstractDiagnosticSource {
    public DiagnosticMemorySource(public let diagnosticLines: Array<DiagnosticLine>) {}

    public init(codeLines: Array<String>) {
        this(
            codeLines.iterator().fold((0, ArrayList<DiagnosticLine>())) {
            res, elem =>
            let offset = res[0]
            let unicodeLength = elem.runes().count()
            res[1].append(
                DiagnosticLine(
                    res[1].size,
                    offset,
                    0,
                    elem,
                    unicodeLength,
                    DiagnosticLineStatus.Normal,
                )
            )
            (offset + unicodeLength, res[1])
        }[1].toArray())
    }

    public func getLineInfo(offset: Int64): ?(line: Int64, offset: Int64) {
        for (diagnosticLine in diagnosticLines) {
            if (diagnosticLine.offset <= offset && offset < diagnosticLine.offset + diagnosticLine.unicodeLength) {
                return (diagnosticLine.line, diagnosticLine.offset)
            }
        }

        return None
    }

    public func diagnosticLineOf(line: Int64): ?DiagnosticLine {
        return diagnosticLines.get(line)
    }

    public func firstDiagnosticLine(location: Location): ?DiagnosticLine {
        for (i in 0..diagnosticLines.size) {
            let diagnosticLine = diagnosticLines[i]
            if (diagnosticLine.offset <= location.offset && diagnosticLine.offset + diagnosticLine.unicodeLength >=
                location.offset + location.length) {
                return diagnosticLine
            }
        }
        return None
    }

    public func lines(): Iterator<DiagnosticLine> {
        return diagnosticLines.iterator()
    }
}
