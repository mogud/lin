package compiler

import std.reflect.TypeInfo
import std.reflect.InfoNotFoundException
import std.console.Console

import lin.diagnostic.*

extend TypeInfo {
    public func printStaticProperties() {
        for (property in staticProperties) {
            Console.stdOut.write("public static ")

            for (property in property.modifiers) {
                Console.stdOut.write(property)
                Console.stdOut.write(' ')
            }

            Console.stdOut.write(property.name)
            Console.stdOut.write(": ")
            try {
                Console.stdOut.write(property.typeInfo)
            } catch (e: InfoNotFoundException) {
                Console.stdOut.write("UNKNOWN")
            }
            Console.stdOut.writeln("")
        }
    }

    public func printStaticFunctions() {
        for (fn in staticFunctions) {
            Console.stdOut.write("public static ")
            Console.stdOut.write(fn.name)
            Console.stdOut.write("(")

            for (i in 0..fn.parameters.size) {
                let param = fn.parameters[i]
                Console.stdOut.write(param.name)
                Console.stdOut.write(": ")
                try {
                    Console.stdOut.write(param.typeInfo)
                } catch (e: InfoNotFoundException) {
                    Console.stdOut.write("UNKNOWN")
                }

                if (i != fn.parameters.size - 1) {
                    Console.stdOut.write(", ")
                }
            }

            Console.stdOut.write("): ")
            try {
                Console.stdOut.write(fn.returnType)
            } catch (e: InfoNotFoundException) {
                Console.stdOut.write("UNKNOWN")
            }
            Console.stdOut.writeln("")
        }
    }

    public func printInstanceProperties() {
        for (property in instanceProperties) {
            Console.stdOut.write("public ")

            for (property in property.modifiers) {
                Console.stdOut.write(property)
                Console.stdOut.write(' ')
            }

            Console.stdOut.write(property.name)
            Console.stdOut.write(": ")
            try {
                Console.stdOut.write(property.typeInfo)
            } catch (e: InfoNotFoundException) {
                Console.stdOut.write("UNKNOWN")
            }
            Console.stdOut.writeln("")
        }
    }

    public func printInstanceFunctions() {
        for (fn in instanceFunctions) {
            Console.stdOut.write("public ")

            if (fn.isAbstract()) {
                Console.stdOut.write("abstract ")
            }

            Console.stdOut.write(fn.name)
            Console.stdOut.write("(")

            for (i in 0..fn.parameters.size) {
                let param = fn.parameters[i]
                Console.stdOut.write(param.name)
                Console.stdOut.write(": ")
                try {
                    Console.stdOut.write(param.typeInfo)
                } catch (e: InfoNotFoundException) {
                    Console.stdOut.write("UNKNOWN")
                }

                if (i != fn.parameters.size - 1) {
                    Console.stdOut.write(", ")
                }
            }

            Console.stdOut.write("): ")
            try {
                Console.stdOut.write(fn.returnType)
            } catch (e: InfoNotFoundException) {
                Console.stdOut.write("UNKNOWN")
            }
            Console.stdOut.writeln("")
        }
    }

    public func printAll() {
        Console.stdOut.writeln("------------------ STATIC PROPERTIES ------------------")
        printStaticProperties()
        Console.stdOut.writeln("")
        Console.stdOut.writeln("------------------ INSTANCE PROPERTIES ------------------")
        printInstanceProperties()
        Console.stdOut.writeln("")
        Console.stdOut.writeln("------------------ STATIC FUNCTIONS ------------------")
        printStaticFunctions()
        Console.stdOut.writeln("")
        Console.stdOut.writeln("------------------ INSTANCE FUNCTIONS ------------------")
        printInstanceFunctions()
    }
}

main(): Int64 {
    // let strTypeInfo = TypeInfo.of<String>()
    // strTypeInfo.printAll()

    println("\u{1b}[95mhello，小天才！\u{1b}[0m")
    
    let device = DefaultDiagnosticRenderDevice()
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.Black)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.Red)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.Green)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.Blue)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.Yellow)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.Magenta)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.Cyan)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.White)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightBlack)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightRed)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightGreen)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightBlue)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightYellow)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightMagenta)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightCyan)
    device.write("Hello world! 你好, 0123456789\n", DiagnosticRenderColor.BrightWhite)

    let msg = DiagnosticLevelMessage(DiagnosticLevel.Error, "Hello world!")

    if (let Some(level) <- msg.level) {
        println(level)
    }

    return 0
}
