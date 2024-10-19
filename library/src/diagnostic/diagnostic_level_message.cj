package lin.diagnostic

import std.deriving.Derive
import std.collection.ArrayList

@Derive[ToString]
public enum DiagnosticLevel {
    Error | Warning | Note | Help

    public func toTitle() : String {
        match (this) {
            case Error => return "error"
            case Warning => return "warning"
            case Note => return "note"
            case Help => return "help"
        }
    }
}

public class DiagnosticLevelMessage {
    public DiagnosticLevelMessage(public let level: ?DiagnosticLevel, public let textBlock: Array<String>) {}

    public init(messages: Array<String>) {
        this(None, messages)
    }
}
