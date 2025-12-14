package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mogud/lin/lib/compiler/bytecode"
	"github.com/mogud/lin/lib/compiler/core"
	"github.com/mogud/lin/lib/compiler/lir"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "build":
		runBuild()
	case "run":
		runRun()
	case "clean":
		runClean()
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command '%s'\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s <command> [options] <file>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Commands:\n")
	fmt.Fprintf(os.Stderr, "  build     - Compile source file to target format (default: exe)\n")
	fmt.Fprintf(os.Stderr, "  run       - Compile and run source file (default format: lbc)\n")
	fmt.Fprintf(os.Stderr, "  clean     - Clean all intermediate files in .lin directory\n\n")
	fmt.Fprintf(os.Stderr, "Global options:\n")
	fmt.Fprintf(os.Stderr, "  --format string\n")
	fmt.Fprintf(os.Stderr, "    	Output format: lbc, c, js, lir, asm, or exe\n")
	fmt.Fprintf(os.Stderr, "    	build default: exe, run default: lbc\n\n")
	fmt.Fprintf(os.Stderr, "Formats:\n")
	fmt.Fprintf(os.Stderr, "  lbc        - Bytecode\n")
	fmt.Fprintf(os.Stderr, "  c          - C source code\n")
	fmt.Fprintf(os.Stderr, "  js         - JavaScript source code\n")
	fmt.Fprintf(os.Stderr, "  lir        - LIR intermediate representation\n")
	fmt.Fprintf(os.Stderr, "  asm        - Assembly source code (.s file)\n")
	fmt.Fprintf(os.Stderr, "  exe        - Executable binary (Windows .exe or Linux binary)\n")
	fmt.Fprintf(os.Stderr, "\nNote: Intermediate files (lbc, c, js, lir, asm) are saved to .lin directory.\n")
}

func runBuild() {
	buildFlags := flag.NewFlagSet("build", flag.ExitOnError)
	formatFlag := buildFlags.String("format", "exe", "Output format: lbc, c, js, lir, asm, or exe")
	outputFlag := buildFlags.String("output", "", "Output file path (default: <file>.<ext> based on format)")
	buildFlags.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s build [options] <file>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		buildFlags.PrintDefaults()
	}
	buildFlags.Parse(os.Args[2:])

	if buildFlags.NArg() < 1 {
		buildFlags.Usage()
		os.Exit(1)
	}

	filePath := buildFlags.Arg(0)
	format := strings.ToLower(*formatFlag)

	// Validate format
	validFormats := map[string]bool{
		"lbc": true,
		"c":   true,
		"js":  true,
		"lir": true,
		"asm": true,
		"exe": true,
	}
	if !validFormats[format] {
		fmt.Fprintf(os.Stderr, "Error: invalid format '%s'. Valid formats: lbc, c, js, lir, asm, exe\n", format)
		os.Exit(1)
	}

	// Create compiler instance
	c, err := core.NewCompiler(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Determine output file
	var outputFile string
	if *outputFlag != "" {
		outputFile = *outputFlag
	} else {
		// Default: replace extension based on format
		ext := filepath.Ext(filePath)
		baseName := strings.TrimSuffix(filePath, ext)
		baseFileName := filepath.Base(baseName)

		// Intermediate files go to .lin directory, exe stays in current directory
		if format == "exe" {
			if runtime.GOOS == "windows" {
				outputFile = baseName + ".exe"
			} else {
				outputFile = baseName
			}
		} else {
			// Intermediate files: save to .lin directory
			linDir, err := ensureLinDir()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating .lin directory: %v\n", err)
				os.Exit(1)
			}
			switch format {
			case "lbc":
				outputFile = filepath.Join(linDir, baseFileName+".lbc")
			case "c":
				outputFile = filepath.Join(linDir, baseFileName+".c")
			case "js":
				outputFile = filepath.Join(linDir, baseFileName+".js")
			case "lir":
				outputFile = filepath.Join(linDir, baseFileName+".lir")
			case "asm":
				outputFile = filepath.Join(linDir, baseFileName+".s")
			}
		}
	}

	// Compile to LIR first (needed for all formats)
	lirRep, err := c.CompileToLIR()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
		os.Exit(1)
	}

	// Generate output based on format
	var outputContent string
	switch format {
	case "lbc":
		// LIR to Bytecode
		lirToBytecode := lir.NewLIRToBytecode()
		instructions, err := lirToBytecode.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to bytecode: %v\n", err)
			os.Exit(1)
		}

		// Save bytecode to file
		err = bytecode.SaveToFile(instructions, outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error saving bytecode: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Compiled successfully. Output saved to: %s\n", outputFile)
		return

	case "c":
		lirToC := lir.NewLIRToC()
		outputContent, err = lirToC.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to C: %v\n", err)
			os.Exit(1)
		}

	case "js":
		// Use simple JavaScript generator
		outputContent = generateJavaScript(lirRep)

	case "lir":
		outputContent = lirRep.String()

	case "asm":
		lirToASM := lir.NewLIRToASM()
		outputContent, err = lirToASM.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to assembly: %v\n", err)
			os.Exit(1)
		}

	case "exe":
		// Convert LIR to binary executable
		lirToBinary := lir.NewLIRToBinary()
		err = lirToBinary.Convert(lirRep, outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error compiling to binary: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Compiled successfully. Executable saved to: %s\n", outputFile)
		return
	}

	// Save text output to file
	// Note: os.WriteFile writes UTF-8 by default in Go, and no BOM is added.
	// All generated files (C, JavaScript, LIR, ASM) are UTF-8 encoded without BOM.
	err = os.WriteFile(outputFile, []byte(outputContent), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error saving file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Compiled successfully. Output saved to: %s\n", outputFile)
}

// generateJavaScript generates JavaScript code from LIR (temporary implementation)
func generateJavaScript(lirRep *lir.LIR) string {
	if len(lirRep.Functions) == 0 {
		return ""
	}

	var output strings.Builder
	for _, fn := range lirRep.Functions {
		output.WriteString(fmt.Sprintf("function %s(", fn.Name))
		for i, param := range fn.Params {
			if i > 0 {
				output.WriteString(", ")
			}
			output.WriteString(param.Name)
		}
		output.WriteString(") {\n")

		// Convert instructions
		for _, inst := range fn.EntryBlock.Instructions {
			if inst.Op == lir.OpReturn && len(inst.Operands) > 0 {
				val := inst.Operands[0]
				if val.IsConstant {
					output.WriteString(fmt.Sprintf("    return %d;\n", val.Constant))
				} else {
					output.WriteString(fmt.Sprintf("    return v%d;\n", val.ValueID))
				}
			} else if inst.Op == lir.OpAdd || inst.Op == lir.OpSub || inst.Op == lir.OpMul || inst.Op == lir.OpDiv {
				if len(inst.Operands) == 2 {
					left := inst.Operands[0]
					right := inst.Operands[1]
					leftStr := ""
					rightStr := ""
					if left.IsConstant {
						leftStr = fmt.Sprintf("%d", left.Constant)
					} else {
						leftStr = fmt.Sprintf("v%d", left.ValueID)
					}
					if right.IsConstant {
						rightStr = fmt.Sprintf("%d", right.Constant)
					} else {
						rightStr = fmt.Sprintf("v%d", right.ValueID)
					}
					op := ""
					switch inst.Op {
					case lir.OpAdd:
						op = "+"
					case lir.OpSub:
						op = "-"
					case lir.OpMul:
						op = "*"
					case lir.OpDiv:
						op = "/"
					}
					output.WriteString(fmt.Sprintf("    let v%d = %s %s %s;\n", inst.ID, leftStr, op, rightStr))
				}
			}
		}
		output.WriteString("}\n\n")
	}

	// Add main call
	for _, fn := range lirRep.Functions {
		if fn.Name == "main" {
			output.WriteString("const result = main();\n")
			output.WriteString("console.log(result);\n")
			break
		}
	}

	return output.String()
}

func runRun() {
	runFlags := flag.NewFlagSet("run", flag.ExitOnError)
	formatFlag := runFlags.String("format", "lbc", "Output format: lbc, c, js, asm, or exe")
	runFlags.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s run [options] <file>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		runFlags.PrintDefaults()
	}
	runFlags.Parse(os.Args[2:])

	if runFlags.NArg() < 1 {
		runFlags.Usage()
		os.Exit(1)
	}

	filePath := runFlags.Arg(0)
	format := strings.ToLower(*formatFlag)

	// Validate format (lir cannot be run)
	validFormats := map[string]bool{
		"lbc": true,
		"c":   true,
		"js":  true,
		"asm": true,
		"exe": true,
	}
	if !validFormats[format] {
		fmt.Fprintf(os.Stderr, "Error: invalid format '%s' for run. Valid formats: lbc, c, js, asm, exe\n", format)
		os.Exit(1)
	}

	// Create compiler instance
	c, err := core.NewCompiler(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Compile to LIR first
	lirRep, err := c.CompileToLIR()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
		os.Exit(1)
	}

	// Run based on format
	switch format {
	case "lbc":
		runBytecode(lirRep)
	case "js":
		runJavaScript(lirRep)
	case "c":
		runC(lirRep)
	case "asm":
		runASM(lirRep)
	case "exe":
		runExe(lirRep)
	}
}

// runBytecode compiles to bytecode and executes using VM
func runBytecode(lirRep *lir.LIR) {
	lirToBytecode := lir.NewLIRToBytecode()
	instructions, err := lirToBytecode.Convert(lirRep)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting LIR to bytecode: %v\n", err)
		os.Exit(1)
	}

	vm := bytecode.NewVM()
	result, err := vm.Execute(instructions)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}

// runJavaScript compiles to JavaScript and runs with node
func runJavaScript(lirRep *lir.LIR) {
	// Create temporary file
	tmpFile, err := os.CreateTemp("", "lin_*.js")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating temporary file: %v\n", err)
		os.Exit(1)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	// Generate JavaScript code
	jsCode := generateJavaScript(lirRep)

	// Write to temporary file
	err = os.WriteFile(tmpFile.Name(), []byte(jsCode), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing JavaScript file: %v\n", err)
		os.Exit(1)
	}

	// Run with node
	cmd := exec.Command("node", tmpFile.Name())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running JavaScript: %v\n", err)
		os.Exit(1)
	}
}

// runC compiles to C, then compiles to exe and runs
func runC(lirRep *lir.LIR) {
	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "lin_run_*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating temporary directory: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	// Generate C code
	lirToC := lir.NewLIRToC()
	cCode, err := lirToC.Convert(lirRep)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting LIR to C: %v\n", err)
		os.Exit(1)
	}

	// Write C file
	cFile := filepath.Join(tmpDir, "main.c")
	err = os.WriteFile(cFile, []byte(cCode), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing C file: %v\n", err)
		os.Exit(1)
	}

	// Compile C to executable
	var exeFile string
	if runtime.GOOS == "windows" {
		exeFile = filepath.Join(tmpDir, "main.exe")
	} else {
		exeFile = filepath.Join(tmpDir, "main")
	}

	// Find gcc
	gccPath, err := findGCC()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Compile
	cmd := exec.Command(gccPath, "-o", exeFile, cFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling C code: %v\n%s", err, string(output))
		os.Exit(1)
	}

	// Run executable
	cmd = exec.Command(exeFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running executable: %v\n", err)
		os.Exit(1)
	}
}

// runASM compiles to assembly, then compiles to exe and runs
func runASM(lirRep *lir.LIR) {
	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "lin_run_*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating temporary directory: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	// Generate assembly code
	lirToASM := lir.NewLIRToASM()
	asmCode, err := lirToASM.Convert(lirRep)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting LIR to assembly: %v\n", err)
		os.Exit(1)
	}

	// Write assembly file
	asmFile := filepath.Join(tmpDir, "main.s")
	err = os.WriteFile(asmFile, []byte(asmCode), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing assembly file: %v\n", err)
		os.Exit(1)
	}

	// Compile assembly to executable using lirToBinary
	var exeFile string
	if runtime.GOOS == "windows" {
		exeFile = filepath.Join(tmpDir, "main.exe")
	} else {
		exeFile = filepath.Join(tmpDir, "main")
	}

	lirToBinary := lir.NewLIRToBinary()
	err = lirToBinary.Convert(lirRep, exeFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling assembly to binary: %v\n", err)
		os.Exit(1)
	}

	// Run executable
	cmd := exec.Command(exeFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running executable: %v\n", err)
		os.Exit(1)
	}
}

// runExe compiles to executable and runs
func runExe(lirRep *lir.LIR) {
	// Create temporary file
	var tmpFileBase string
	var err error
	if runtime.GOOS == "windows" {
		var tmpFile *os.File
		tmpFile, err = os.CreateTemp("", "lin_*.exe")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating temporary file: %v\n", err)
			os.Exit(1)
		}
		tmpFile.Close()
		tmpFileBase = tmpFile.Name()
	} else {
		var tmpFile *os.File
		tmpFile, err = os.CreateTemp("", "lin_*")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating temporary file: %v\n", err)
			os.Exit(1)
		}
		tmpFile.Close()
		tmpFileBase = tmpFile.Name()
	}
	defer os.Remove(tmpFileBase)

	// Compile to executable
	lirToBinary := lir.NewLIRToBinary()
	err = lirToBinary.Convert(lirRep, tmpFileBase)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling to binary: %v\n", err)
		os.Exit(1)
	}

	// Run executable
	cmd := exec.Command(tmpFileBase)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running executable: %v\n", err)
		os.Exit(1)
	}
}

// ensureLinDir ensures the .lin directory exists and returns its path
func ensureLinDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current working directory: %w", err)
	}
	linDir := filepath.Join(cwd, ".lin")
	err = os.MkdirAll(linDir, 0755)
	if err != nil {
		return "", fmt.Errorf("failed to create .lin directory: %w", err)
	}
	return linDir, nil
}

// runClean removes all files in the .lin directory
func runClean() {
	linDir, err := ensureLinDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Check if directory exists
	info, err := os.Stat(linDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf(".lin directory does not exist, nothing to clean.\n")
			return
		}
		fmt.Fprintf(os.Stderr, "Error checking .lin directory: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: .lin exists but is not a directory\n")
		os.Exit(1)
	}

	// Read directory contents
	entries, err := os.ReadDir(linDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading .lin directory: %v\n", err)
		os.Exit(1)
	}

	if len(entries) == 0 {
		fmt.Printf(".lin directory is already empty.\n")
		return
	}

	// Remove all files
	removedCount := 0
	for _, entry := range entries {
		entryPath := filepath.Join(linDir, entry.Name())
		err := os.RemoveAll(entryPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove %s: %v\n", entryPath, err)
		} else {
			removedCount++
		}
	}

	fmt.Printf("Cleaned %d file(s) from .lin directory.\n", removedCount)
}

// findGCC finds gcc compiler
func findGCC() (string, error) {
	gccPath, err := exec.LookPath("gcc")
	if err != nil {
		// On Windows, try MSYS2/MinGW paths
		if runtime.GOOS == "windows" {
			msys2Paths := []string{
				"e:\\msys64\\mingw64\\bin\\gcc.exe",
				"e:\\msys64\\usr\\bin\\gcc.exe",
				"C:\\msys64\\mingw64\\bin\\gcc.exe",
				"C:\\msys64\\usr\\bin\\gcc.exe",
			}
			for _, path := range msys2Paths {
				if _, statErr := os.Stat(path); statErr == nil {
					return path, nil
				}
			}
		}
		// Try clang as fallback
		clangPath, clangErr := exec.LookPath("clang")
		if clangErr == nil {
			return clangPath, nil
		}
		return "", fmt.Errorf("c compiler not found, please install gcc or clang")
	}
	return gccPath, nil
}
