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

// getFileExtension returns the file extension without the dot
func getFileExtension(filePath string) string {
	ext := filepath.Ext(filePath)
	if len(ext) > 0 {
		return ext[1:] // Remove the dot
	}
	return ""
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
	fileExt := strings.ToLower(getFileExtension(filePath))

	// Handle intermediate files
	switch fileExt {
	case "lbc", "js":
		fmt.Fprintf(os.Stderr, "Error: %s is already a final target file, cannot be used as input\n", filePath)
		os.Exit(1)
	case "c":
		// .c files: default to exe, --format can be asm or exe
		if format == "" {
			format = "exe"
		}
		if format != "asm" && format != "exe" {
			fmt.Fprintf(os.Stderr, "Error: when input is .c file, --format can only be 'asm' or 'exe'\n")
			os.Exit(1)
		}
		buildFromC(filePath, format, *outputFlag)
		return
	case "s":
		// .s files: can only compile to exe
		if format != "" && format != "exe" {
			fmt.Fprintf(os.Stderr, "Error: when input is .s file, --format can only be 'exe'\n")
			os.Exit(1)
		}
		format = "exe"
		buildFromASM(filePath, *outputFlag)
		return
	case "lir":
		// .lir files: --format can be any except lir
		if format == "lir" {
			fmt.Fprintf(os.Stderr, "Error: when input is .lir file, --format cannot be 'lir'\n")
			os.Exit(1)
		}
		if format == "" {
			format = "exe"
		}
		buildFromLIR(filePath, format, *outputFlag)
		return
	}

	// Validate format for source files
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

	// Create compiler instance for source file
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
		// Use LIR to JavaScript converter
		lirToJS := lir.NewLIRToJS()
		outputContent, err = lirToJS.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to JavaScript: %v\n", err)
			os.Exit(1)
		}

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

// buildFromC compiles a .c file to asm or exe
func buildFromC(cFilePath string, format string, outputPath string) {
	cCode, err := os.ReadFile(cFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading C file: %v\n", err)
		os.Exit(1)
	}

	switch format {
	case "asm":
		// Compile C to assembly using gcc -S
		gccPath, err := findGCC()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		// Determine output file
		var outputFile string
		if outputPath != "" {
			outputFile = outputPath
		} else {
			ext := filepath.Ext(cFilePath)
			baseName := strings.TrimSuffix(cFilePath, ext)
			baseFileName := filepath.Base(baseName)
			linDir, err := ensureLinDir()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error creating .lin directory: %v\n", err)
				os.Exit(1)
			}
			outputFile = filepath.Join(linDir, baseFileName+".s")
		}

		// Create temporary directory for compilation
		tmpDir, err := os.MkdirTemp("", "lin_compile_*")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating temporary directory: %v\n", err)
			os.Exit(1)
		}
		defer os.RemoveAll(tmpDir)

		// Write C file to temp directory
		tmpCFile := filepath.Join(tmpDir, "main.c")
		err = os.WriteFile(tmpCFile, cCode, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing C file: %v\n", err)
			os.Exit(1)
		}

		// Compile to assembly
		cmd := exec.Command(gccPath, "-S", "-o", outputFile, tmpCFile)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error compiling C to assembly: %v\n%s", err, string(output))
			os.Exit(1)
		}

		fmt.Printf("Compiled successfully. Output saved to: %s\n", outputFile)

	case "exe":
		// Compile C to executable
		gccPath, err := findGCC()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		// Determine output file
		var outputFile string
		if outputPath != "" {
			outputFile = outputPath
		} else {
			ext := filepath.Ext(cFilePath)
			baseName := strings.TrimSuffix(cFilePath, ext)
			// If input file is in .lin directory, put output in parent directory
			dir := filepath.Dir(baseName)
			base := filepath.Base(baseName)
			if filepath.Base(dir) == ".lin" {
				parentDir := filepath.Dir(dir)
				baseName = filepath.Join(parentDir, base)
			}
			if runtime.GOOS == "windows" {
				outputFile = baseName + ".exe"
			} else {
				outputFile = baseName
			}
		}

		// Convert to absolute path to ensure correct location
		absOutputFile, err := filepath.Abs(outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting absolute path: %v\n", err)
			os.Exit(1)
		}
		outputFile = absOutputFile

		// Create temporary directory for compilation
		tmpDir, err := os.MkdirTemp("", "lin_compile_*")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating temporary directory: %v\n", err)
			os.Exit(1)
		}
		defer os.RemoveAll(tmpDir)

		// Write C file to temp directory
		tmpCFile := filepath.Join(tmpDir, "main.c")
		err = os.WriteFile(tmpCFile, cCode, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing C file: %v\n", err)
			os.Exit(1)
		}

		// Compile to executable
		cmd := exec.Command(gccPath, "-o", outputFile, tmpCFile)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error compiling C to executable: %v\n%s", err, string(output))
			os.Exit(1)
		}

		fmt.Printf("Compiled successfully. Executable saved to: %s\n", outputFile)
	}
}

// buildFromASM compiles a .s file to exe
func buildFromASM(asmFilePath string, outputPath string) {
	asmCode, err := os.ReadFile(asmFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading assembly file: %v\n", err)
		os.Exit(1)
	}

	// Determine output file
	var outputFile string
	if outputPath != "" {
		outputFile = outputPath
	} else {
		ext := filepath.Ext(asmFilePath)
		baseName := strings.TrimSuffix(asmFilePath, ext)
		// If input file is in .lin directory, put output in parent directory
		dir := filepath.Dir(baseName)
		base := filepath.Base(baseName)
		if filepath.Base(dir) == ".lin" {
			parentDir := filepath.Dir(dir)
			baseName = filepath.Join(parentDir, base)
		}
		if runtime.GOOS == "windows" {
			outputFile = baseName + ".exe"
		} else {
			outputFile = baseName
		}
	}

	// Create temporary directory for compilation
	tmpDir, err := os.MkdirTemp("", "lin_compile_*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating temporary directory: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	// Write assembly file to temp directory
	tmpAsmFile := filepath.Join(tmpDir, "main.s")
	err = os.WriteFile(tmpAsmFile, asmCode, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing assembly file: %v\n", err)
		os.Exit(1)
	}

	// Use lirToBinary to compile assembly (it handles as + ld/gcc)
	// We need to create a dummy LIR, but actually we should compile the assembly directly
	// For now, let's use the existing assembly compilation logic from lir_to_binary.go
	// Actually, we can't easily reuse that code, so let's implement it here

	// Determine assembler, linker based on platform
	var assembler string
	var linker string
	var asmArgs []string
	var linkArgs []string
	var objFile string

	absOutputPath, err := filepath.Abs(outputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting absolute path: %v\n", err)
		os.Exit(1)
	}

	switch runtime.GOOS {
	case "windows":
		if filepath.Ext(absOutputPath) != ".exe" {
			absOutputPath = absOutputPath + ".exe"
		}
		objFile = filepath.Join(tmpDir, "main.o")
		assembler = "as"
		linker = "gcc"
		asmArgs = []string{"-msyntax=intel", "-mnaked-reg", "-o", objFile, tmpAsmFile}
		// Link with C runtime library (gcc should link it automatically)
		linkArgs = []string{"-o", absOutputPath, objFile}
	case "linux":
		objFile = filepath.Join(tmpDir, "main.o")
		assembler = "as"
		linker = "ld"
		asmArgs = []string{"--64", "-msyntax=intel", "-mnaked-reg", "-o", objFile, tmpAsmFile}
		linkArgs = []string{"-o", absOutputPath, objFile, "-lc", "-dynamic-linker", "/lib64/ld-linux-x86-64.so.2"}
	default:
		fmt.Fprintf(os.Stderr, "Error: unsupported platform: %s\n", runtime.GOOS)
		os.Exit(1)
	}

	// Find assembler
	var assemblerPath string
	if assembler == "as" {
		assemblerPath, err = findASM()
	} else {
		assemblerPath, err = exec.LookPath(assembler)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: assembler not found, please install binutils (as): %v\n", err)
		os.Exit(1)
	}

	// Assemble
	cmd := exec.Command(assemblerPath, asmArgs...)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error assembling: %v\n%s", err, string(output))
		os.Exit(1)
	}

	// Find linker
	var linkerPath string
	if linker == "gcc" {
		linkerPath, err = findGCC()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: linker not found, please install binutils (ld) or gcc: %v\n", err)
			os.Exit(1)
		}
	} else {
		linkerPath, err = exec.LookPath(linker)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: linker not found, please install binutils (ld) or gcc: %v\n", err)
			os.Exit(1)
		}
	}

	// Link
	cmd = exec.Command(linkerPath, linkArgs...)
	cmd.Dir = tmpDir
	output, err = cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error linking: %v\n%s", err, string(output))
		os.Exit(1)
	}

	// Verify output exists
	if _, err := os.Stat(absOutputPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: compilation succeeded but output file not found: %s\n", absOutputPath)
		os.Exit(1)
	}

	fmt.Printf("Compiled successfully. Executable saved to: %s\n", absOutputPath)
}

// buildFromLIR loads a .lir file and compiles to target format
func buildFromLIR(lirFilePath string, format string, outputPath string) {
	// Load LIR from file
	lirRep, err := lir.ParseLIRFromFile(lirFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading LIR file: %v\n", err)
		os.Exit(1)
	}

	// Determine output file
	var outputFile string
	if outputPath != "" {
		outputFile = outputPath
	} else {
		ext := filepath.Ext(lirFilePath)
		baseName := strings.TrimSuffix(lirFilePath, ext)
		baseFileName := filepath.Base(baseName)

		if format == "exe" {
			// If input file is in .lin directory, put output in parent directory
			dir := filepath.Dir(baseName)
			base := filepath.Base(baseName)
			if filepath.Base(dir) == ".lin" {
				parentDir := filepath.Dir(dir)
				baseName = filepath.Join(parentDir, base)
			}
			if runtime.GOOS == "windows" {
				outputFile = baseName + ".exe"
			} else {
				outputFile = baseName
			}
		} else {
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
			case "asm":
				outputFile = filepath.Join(linDir, baseFileName+".s")
			}
		}
	}

	// Generate output based on format
	var outputContent string
	switch format {
	case "lbc":
		lirToBytecode := lir.NewLIRToBytecode()
		instructions, err := lirToBytecode.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to bytecode: %v\n", err)
			os.Exit(1)
		}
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
		// Use LIR to JavaScript converter
		lirToJS := lir.NewLIRToJS()
		outputContent, err = lirToJS.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to JavaScript: %v\n", err)
			os.Exit(1)
		}

	case "asm":
		lirToASM := lir.NewLIRToASM()
		outputContent, err = lirToASM.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to assembly: %v\n", err)
			os.Exit(1)
		}

	case "exe":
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
	fileExt := strings.ToLower(getFileExtension(filePath))

	// Handle intermediate files
	switch fileExt {
	case "lbc":
		// .lbc files: use VM to run, --format not supported
		// Check if format was explicitly set (not default)
		// Since we can't easily detect this, we'll just ignore format for these files
		runFromBytecode(filePath)
		return
	case "js":
		// .js files: use node to run, --format not supported
		runFromJavaScript(filePath)
		return
	case "c":
		// .c files: compile to exe and run, --format not supported
		runFromC(filePath)
		return
	case "s":
		// .s files: compile to exe and run, --format not supported
		runFromASM(filePath)
		return
	case "lir":
		// .lir files: can use --format to select target, but not lir
		if format == "lir" {
			fmt.Fprintf(os.Stderr, "Error: when input is .lir file, --format cannot be 'lir'\n")
			os.Exit(1)
		}
		if format == "lbc" {
			format = "exe" // Default to exe for lir files
		}
		runFromLIR(filePath, format)
		return
	}

	// For source files, use original logic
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

// runFromBytecode loads bytecode from file and executes using VM
func runFromBytecode(filePath string) {
	instructions, err := bytecode.LoadFromFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading bytecode: %v\n", err)
		os.Exit(1)
	}

	vm := bytecode.NewVM()
	result, err := vm.Execute(instructions)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution error: %v\n", err)
		os.Exit(1)
	}

	// Return main's return value as exit code
	os.Exit(int(result))
}

// runFromJavaScript runs a JavaScript file with node
func runFromJavaScript(filePath string) {
	cmd := exec.Command("node", filePath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			os.Exit(exitError.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Error running JavaScript: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// runFromC compiles a .c file to exe and runs it
func runFromC(filePath string) {
	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "lin_run_*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating temporary directory: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	// Compile C to executable
	var exeFile string
	if runtime.GOOS == "windows" {
		exeFile = filepath.Join(tmpDir, "main.exe")
	} else {
		exeFile = filepath.Join(tmpDir, "main")
	}

	gccPath, err := findGCC()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Compile
	cmd := exec.Command(gccPath, "-o", exeFile, filePath)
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
		if exitError, ok := err.(*exec.ExitError); ok {
			os.Exit(exitError.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Error running executable: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// runFromASM compiles a .s file to exe and runs it
func runFromASM(filePath string) {
	// Convert to absolute path
	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting path to absolute: %v\n", err)
		os.Exit(1)
	}

	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "lin_run_*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating temporary directory: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	// Compile assembly to executable
	var exeFile string
	if runtime.GOOS == "windows" {
		exeFile = filepath.Join(tmpDir, "main.exe")
	} else {
		exeFile = filepath.Join(tmpDir, "main")
	}

	// Use the same logic as buildFromASM
	var assembler string
	var linker string
	var asmArgs []string
	var linkArgs []string
	var objFile string

	switch runtime.GOOS {
	case "windows":
		objFile = filepath.Join(tmpDir, "main.o")
		assembler = "as"
		linker = "gcc"
		asmArgs = []string{"-msyntax=intel", "-mnaked-reg", "-o", objFile, absFilePath}
		// Link with C runtime library (gcc should link it automatically)
		linkArgs = []string{"-o", exeFile, objFile}
	case "linux":
		objFile = filepath.Join(tmpDir, "main.o")
		assembler = "as"
		linker = "ld"
		asmArgs = []string{"--64", "-msyntax=intel", "-mnaked-reg", "-o", objFile, absFilePath}
		linkArgs = []string{"-o", exeFile, objFile, "-lc", "-dynamic-linker", "/lib64/ld-linux-x86-64.so.2"}
	default:
		fmt.Fprintf(os.Stderr, "Error: unsupported platform: %s\n", runtime.GOOS)
		os.Exit(1)
	}

	// Find assembler
	var assemblerPath string
	if assembler == "as" {
		assemblerPath, err = findASM()
	} else {
		assemblerPath, err = exec.LookPath(assembler)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: assembler not found, please install binutils (as): %v\n", err)
		os.Exit(1)
	}

	// Assemble
	cmd := exec.Command(assemblerPath, asmArgs...)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error assembling: %v\n%s", err, string(output))
		os.Exit(1)
	}

	// Find linker
	var linkerPath string
	if linker == "gcc" {
		linkerPath, err = findGCC()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: linker not found, please install binutils (ld) or gcc: %v\n", err)
			os.Exit(1)
		}
	} else {
		linkerPath, err = exec.LookPath(linker)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: linker not found, please install binutils (ld) or gcc: %v\n", err)
			os.Exit(1)
		}
	}

	// Link
	cmd = exec.Command(linkerPath, linkArgs...)
	cmd.Dir = tmpDir
	output, err = cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error linking: %v\n%s", err, string(output))
		os.Exit(1)
	}

	// Run executable
	cmd = exec.Command(exeFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			os.Exit(exitError.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Error running executable: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// runFromLIR loads a .lir file and runs it in the specified format
func runFromLIR(lirFilePath string, format string) {
	// Load LIR from file
	lirRep, err := lir.ParseLIRFromFile(lirFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading LIR file: %v\n", err)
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
	default:
		fmt.Fprintf(os.Stderr, "Error: invalid format '%s' for run. Valid formats: lbc, c, js, asm, exe\n", format)
		os.Exit(1)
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

	// Return main's return value as exit code
	os.Exit(int(result))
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
	lirToJS := lir.NewLIRToJS()
	jsCode, err := lirToJS.Convert(lirRep)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting LIR to JavaScript: %v\n", err)
		os.Exit(1)
	}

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
		if exitError, ok := err.(*exec.ExitError); ok {
			os.Exit(exitError.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Error running JavaScript: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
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
		if exitError, ok := err.(*exec.ExitError); ok {
			os.Exit(exitError.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Error running executable: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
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

// getMSYS2Paths returns possible MSYS2/MinGW paths for a tool
func getMSYS2Paths(toolName string) []string {
	paths := []string{}
	// Try multiple drive letters and environments
	drives := []string{"E:", "C:", "D:"}
	envs := []string{"ucrt64", "mingw64", "clang64", "msys"}

	// Try Windows-style paths (E:\msys64\ucrt64\bin\gcc.exe)
	for _, drive := range drives {
		for _, env := range envs {
			paths = append(paths, fmt.Sprintf("%s\\msys64\\%s\\bin\\%s.exe", drive, env, toolName))
		}
		// Also try usr/bin (not environment-specific)
		paths = append(paths, fmt.Sprintf("%s\\msys64\\usr\\bin\\%s.exe", drive, toolName))
	}

	// Try Unix-style paths (/e/msys64/ucrt64/bin/gcc.exe)
	unixDrives := []string{"/e", "/c", "/d"}
	for _, drive := range unixDrives {
		for _, env := range envs {
			paths = append(paths, fmt.Sprintf("%s/msys64/%s/bin/%s.exe", drive, env, toolName))
		}
		// Also try usr/bin (not environment-specific)
		paths = append(paths, fmt.Sprintf("%s/msys64/usr/bin/%s.exe", drive, toolName))
	}

	return paths
}

// findToolInPaths finds a tool in multiple possible paths, trying in order
func findToolInPaths(toolName string, possiblePaths []string) (string, error) {
	// First try PATH
	path, err := exec.LookPath(toolName)
	if err == nil {
		return path, nil
	}

	// Then try provided paths
	for _, possiblePath := range possiblePaths {
		if _, statErr := os.Stat(possiblePath); statErr == nil {
			return possiblePath, nil
		}
	}

	return "", fmt.Errorf("%s not found", toolName)
}

// findGCC finds gcc compiler
func findGCC() (string, error) {
	if runtime.GOOS == "windows" {
		paths := getMSYS2Paths("gcc")
		path, err := findToolInPaths("gcc", paths)
		if err == nil {
			return path, nil
		}
		// Try clang as fallback
		clangPaths := getMSYS2Paths("clang")
		clangPath, clangErr := findToolInPaths("clang", clangPaths)
		if clangErr == nil {
			return clangPath, nil
		}
		return "", fmt.Errorf("c compiler not found, please install gcc or clang")
	}

	// On non-Windows, just use PATH
	path, err := exec.LookPath("gcc")
	if err != nil {
		// Try clang as fallback
		clangPath, clangErr := exec.LookPath("clang")
		if clangErr == nil {
			return clangPath, nil
		}
		return "", fmt.Errorf("c compiler not found, please install gcc or clang")
	}
	return path, nil
}

// findASM finds assembler (as)
func findASM() (string, error) {
	if runtime.GOOS == "windows" {
		paths := getMSYS2Paths("as")
		return findToolInPaths("as", paths)
	}
	return exec.LookPath("as")
}
