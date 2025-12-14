package lir

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// LIRToBinary converts LIR to a binary executable.
// It generates assembly code first, then assembles and links it using platform-specific tools.
type LIRToBinary struct {
	lirToASM *LIRToASM
}

// NewLIRToBinary creates a new LIR to binary converter.
func NewLIRToBinary() *LIRToBinary {
	return &LIRToBinary{
		lirToASM: NewLIRToASM(),
	}
}

// Convert compiles LIR to a binary executable file.
// The output file path should be provided without extension on Windows (.exe will be added automatically).
func (c *LIRToBinary) Convert(lir *LIR, outputPath string) error {
	// Generate assembly code
	asmCode, err := c.lirToASM.Convert(lir)
	if err != nil {
		return fmt.Errorf("failed to convert LIR to assembly: %w", err)
	}

	// Create temporary directory for compilation
	tmpDir, err := os.MkdirTemp("", "lin_compile_*")
	if err != nil {
		return fmt.Errorf("failed to create temporary directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Write assembly code to temporary file
	asmFile := filepath.Join(tmpDir, "main.s")
	err = os.WriteFile(asmFile, []byte(asmCode), 0644)
	if err != nil {
		return fmt.Errorf("failed to write assembly file: %w", err)
	}

	// Determine assembler, linker, and output file extension based on platform
	var assembler string
	var linker string
	var asmArgs []string
	var linkArgs []string
	var objFile string

	// Convert output path to absolute path to ensure it's created in the correct location
	absOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path for output: %w", err)
	}

	switch runtime.GOOS {
	case "windows":
		// Windows: use gas (GNU assembler) and gcc (as linker wrapper)
		// If outputPath doesn't have .exe extension, add it
		if filepath.Ext(absOutputPath) != ".exe" {
			absOutputPath = absOutputPath + ".exe"
		}
		objFile = filepath.Join(tmpDir, "main.o")
		assembler = "as"
		linker = "gcc"
		// Use Intel syntax (default is AT&T)
		asmArgs = []string{"-msyntax=intel", "-mnaked-reg", "-o", objFile, asmFile}
		linkArgs = []string{"-o", absOutputPath, objFile}
	case "linux":
		// Linux: use gas and ld
		objFile = filepath.Join(tmpDir, "main.o")
		assembler = "as"
		linker = "ld"
		// Use Intel syntax (default is AT&T)
		asmArgs = []string{"--64", "-msyntax=intel", "-mnaked-reg", "-o", objFile, asmFile}
		linkArgs = []string{"-o", absOutputPath, objFile, "-lc", "-dynamic-linker", "/lib64/ld-linux-x86-64.so.2"}
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	// Check if assembler is available
	assemblerPath, err := exec.LookPath(assembler)
	if err != nil {
		// On Windows, try MSYS2/MinGW paths
		if runtime.GOOS == "windows" {
			msys2Paths := []string{
				"e:\\msys64\\mingw64\\bin\\as.exe",
				"e:\\msys64\\usr\\bin\\as.exe",
				"C:\\msys64\\mingw64\\bin\\as.exe",
				"C:\\msys64\\usr\\bin\\as.exe",
			}
			for _, path := range msys2Paths {
				if _, statErr := os.Stat(path); statErr == nil {
					assemblerPath = path
					err = nil
					break
				}
			}
		}
		if err != nil {
			return fmt.Errorf("assembler not found, please install binutils (as): %w", err)
		}
	}

	// Assemble assembly code to object file
	cmd := exec.Command(assemblerPath, asmArgs...)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("assembly failed: %w\nAssembler output:\n%s", err, string(output))
	}

	// Check if linker is available
	linkerPath, err := exec.LookPath(linker)
	if err != nil {
		// On Windows, try MSYS2/MinGW paths for gcc
		if runtime.GOOS == "windows" && linker == "gcc" {
			msys2Paths := []string{
				"e:\\msys64\\mingw64\\bin\\gcc.exe",
				"e:\\msys64\\usr\\bin\\gcc.exe",
				"C:\\msys64\\mingw64\\bin\\gcc.exe",
				"C:\\msys64\\usr\\bin\\gcc.exe",
			}
			for _, path := range msys2Paths {
				if _, statErr := os.Stat(path); statErr == nil {
					linkerPath = path
					err = nil
					break
				}
			}
		}
		if err != nil {
			return fmt.Errorf("linker not found, please install binutils (ld) or gcc: %w", err)
		}
	}

	// Link object file to executable
	cmd = exec.Command(linkerPath, linkArgs...)
	cmd.Dir = tmpDir
	output, err = cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("linking failed: %w\nLinker output:\n%s", err, string(output))
	}

	// Verify output file exists (use absolute path)
	if _, err := os.Stat(absOutputPath); os.IsNotExist(err) {
		return fmt.Errorf("compilation succeeded but output file not found: %s", absOutputPath)
	}

	return nil
}

// ConvertToBinary is a convenience function that converts LIR to binary with automatic output path.
func ConvertToBinary(lir *LIR, outputPath string) error {
	converter := NewLIRToBinary()
	return converter.Convert(lir, outputPath)
}
