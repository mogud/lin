package lin.diagnostic

import std.deriving.Derive
import std.console.Console
import std.io.OutputStream

@Derive[ToString]
public enum DiagnosticRenderColor {
    Black
    | Red
    | Green
    | Yellow
    | Blue
    | Magenta
    | Cyan
    | White
    | BrightBlack
    | BrightRed
    | BrightGreen
    | BrightYellow
    | BrightBlue
    | BrightMagenta
    | BrightCyan
    | BrightWhite
}

@Derive[ToString]
public enum DiagnosticHintSymbolType {
    Primary
    | Secondary
    | CodeModify
    | CodeAdd
    | Path
    | Space
    | Ignore
    | Block
    | Cross
    | Horizontal
    | Vertical
    | UpLeft
    | UpRight
    | UpDownRight
    | UpLeftRight
    | DownRight
}

public interface DiagnosticRenderDevice {
    func writeLine(): Unit
    func write(text: String, color: DiagnosticRenderColor): Unit
    func write(text: String): Unit
    func writeHintGraph(graphType: DiagnosticHintSymbolType): Unit
    func flush(): Unit
}

public class DefaultDiagnosticRenderDevice <: DiagnosticRenderDevice {
    @When[os == "Windows"]
    static init() {
        unsafe {
            SetConsoleCP(65001)
            SetConsoleOutputCP(65001)
        }
    }

    public func writeLine(): Unit {
        Console.stdOut.writeln()
    }

    public func write(text: String, color: DiagnosticRenderColor): Unit {
        Console.stdOut.write("\u{1b}[")
        match (color) {
            case DiagnosticRenderColor.Black => Console.stdOut.write("30m")
            case DiagnosticRenderColor.Red => Console.stdOut.write("31m")
            case DiagnosticRenderColor.Green => Console.stdOut.write("32m")
            case DiagnosticRenderColor.Yellow => Console.stdOut.write("33m")
            case DiagnosticRenderColor.Blue => Console.stdOut.write("34m")
            case DiagnosticRenderColor.Magenta => Console.stdOut.write("35m")
            case DiagnosticRenderColor.Cyan => Console.stdOut.write("36m")
            case DiagnosticRenderColor.White => Console.stdOut.write("37m")
            case DiagnosticRenderColor.BrightBlack => Console.stdOut.write("90m")
            case DiagnosticRenderColor.BrightRed => Console.stdOut.write("91m")
            case DiagnosticRenderColor.BrightGreen => Console.stdOut.write("92m")
            case DiagnosticRenderColor.BrightYellow => Console.stdOut.write("93m")
            case DiagnosticRenderColor.BrightBlue => Console.stdOut.write("94m")
            case DiagnosticRenderColor.BrightMagenta => Console.stdOut.write("95m")
            case DiagnosticRenderColor.BrightCyan => Console.stdOut.write("96m")
            case DiagnosticRenderColor.BrightWhite => Console.stdOut.write("97m")
        }
        Console.stdOut.write(text)
        Console.stdOut.write("\u{1b}[0m")
    }

    public func write(text: String): Unit {
        Console.stdOut.write(text)
    }

    public func writeHintGraph(graphType: DiagnosticHintSymbolType): Unit {
        match (graphType) {
            case DiagnosticHintSymbolType.Primary => Console.stdOut.write("^")
            case DiagnosticHintSymbolType.Secondary => Console.stdOut.write("-")
            case DiagnosticHintSymbolType.CodeModify => Console.stdOut.write("~")
            case DiagnosticHintSymbolType.CodeAdd => Console.stdOut.write("+")
            case DiagnosticHintSymbolType.Path => Console.stdOut.write("==>")
            case DiagnosticHintSymbolType.Space => Console.stdOut.write(" ")
            case DiagnosticHintSymbolType.Ignore => Console.stdOut.write(".")
            case DiagnosticHintSymbolType.Block => Console.stdOut.write("")
            case DiagnosticHintSymbolType.Cross => Console.stdOut.write("x")
            case DiagnosticHintSymbolType.Horizontal => Console.stdOut.write("_")
            case DiagnosticHintSymbolType.Vertical => Console.stdOut.write("|")
            case DiagnosticHintSymbolType.UpLeft => Console.stdOut.write("|")
            case DiagnosticHintSymbolType.UpRight => Console.stdOut.write("|")
            case DiagnosticHintSymbolType.UpDownRight => Console.stdOut.write("|")
            case DiagnosticHintSymbolType.UpLeftRight => Console.stdOut.write("|")
            case DiagnosticHintSymbolType.DownRight => Console.stdOut.write("|")
        }
    }

    public func flush(): Unit {
        Console.stdOut.flush()
    }
}

foreign func SetConsoleCP(wCodePageID: UInt32): Bool

foreign func SetConsoleOutputCP(wCodePageID: UInt32): Bool
