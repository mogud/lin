package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/bytecode"
	"github.com/mogud/lin/lib/compiler/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertFileExists checks if a file exists
func assertFileExists(t *testing.T, filePath string, msgAndArgs ...interface{}) {
	_, err := os.Stat(filePath)
	require.NoError(t, err, msgAndArgs...)
}

// wrapInMainFunction wraps an expression in a main function declaration
func wrapInMainFunction(expr string) string {
	return "func main(): Int { " + expr + " }"
}

// findLinExecutable finds the lin executable path
func findLinExecutable(t *testing.T) string {
	// Try to find from project root directory
	// Test directory is in test/, so need to go up one level
	testDir, err := os.Getwd()
	require.NoError(t, err)

	// Get project root directory (parent of test)
	projectRoot := filepath.Dir(testDir)

	// Determine executable name based on OS
	var exeName string
	if runtime.GOOS == "windows" {
		exeName = "lin.exe"
	} else {
		exeName = "lin"
	}

	exePath := filepath.Join(projectRoot, exeName)
	if _, err := os.Stat(exePath); err == nil {
		return exePath
	}

	// If not found, try to find in PATH
	path, err := exec.LookPath(exeName)
	if err == nil {
		return path
	}

	t.Fatalf("Cannot find lin executable, please build it first: go build -o lin.exe ./cmd/lin")
	return ""
}

// TestBuild_SourceToLBC tests building from source to bytecode format
func TestBuild_SourceToLBC(t *testing.T) {
	linExe := findLinExecutable(t)

	testCases := []struct {
		name     string
		source   string
		expected int64
	}{
		{
			name:     "simple_integer",
			source:   "42",
			expected: 42,
		},
		{
			name:     "addition",
			source:   "1 + 2",
			expected: 3,
		},
		{
			name:     "complex_expression",
			source:   "1 + 2 * 3",
			expected: 7,
		},
	}

		for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			wrappedSource := wrapInMainFunction(tc.source)
			err := common.WriteUTF8File(sourceFile, []byte(wrappedSource), 0644)
			require.NoError(t, err)

			// Execute lin build --format lbc
			cmd := exec.Command(linExe, "build", "--format", "lbc", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "build should succeed, output: %s", string(output))

			// Verify output file exists (should be in .lin directory)
			linDir := filepath.Join(tmpDir, ".lin")
			bytecodeFile := filepath.Join(linDir, "test.lbc")
			assertFileExists(t, bytecodeFile, "bytecode file should exist")

			// Verify bytecode can be loaded and executed
			instructions, err := bytecode.LoadFromFile(bytecodeFile)
			require.NoError(t, err)
			require.NotEmpty(t, instructions)

			// Execute bytecode to verify result
			vm := bytecode.NewVM()
			result, err := vm.Execute(instructions)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestBuild_SourceToC tests building from source to C code format
func TestBuild_SourceToC(t *testing.T) {
	linExe := findLinExecutable(t)

	testCases := []struct {
		name         string
		source       string
		verifyOutput func(t *testing.T, cCode string)
	}{
		{
			name:   "simple_integer",
			source: "42",
			verifyOutput: func(t *testing.T, cCode string) {
				assert.Contains(t, cCode, "#include <stdio.h>")
				assert.Contains(t, cCode, "long expr_main()")
				assert.Contains(t, cCode, "42")
			},
		},
		{
			name:   "addition",
			source: "1 + 2",
			verifyOutput: func(t *testing.T, cCode string) {
				assert.Contains(t, cCode, "#include <stdio.h>")
				assert.Contains(t, cCode, "long expr_main()")
			},
		},
	}

		for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			wrappedSource := wrapInMainFunction(tc.source)
			err := common.WriteUTF8File(sourceFile, []byte(wrappedSource), 0644)
			require.NoError(t, err)

			// Execute lin build --format c
			cmd := exec.Command(linExe, "build", "--format", "c", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "build should succeed, output: %s", string(output))

			// Verify output file exists
			linDir := filepath.Join(tmpDir, ".lin")
			cFile := filepath.Join(linDir, "test.c")
			assertFileExists(t, cFile, "C code file should exist")

			// Read and verify C code content
			cCode, err := os.ReadFile(cFile)
			require.NoError(t, err)
			require.NotEmpty(t, cCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(cCode))
			}
		})
	}
}

// TestBuild_SourceToJS tests building from source to JavaScript format
func TestBuild_SourceToJS(t *testing.T) {
	linExe := findLinExecutable(t)

	testCases := []struct {
		name         string
		source       string
		verifyOutput func(t *testing.T, jsCode string)
	}{
		{
			name:   "simple_integer",
			source: "42",
			verifyOutput: func(t *testing.T, jsCode string) {
				assert.Contains(t, jsCode, "function main()")
				assert.Contains(t, jsCode, "42")
			},
		},
		{
			name:   "addition",
			source: "1 + 2",
			verifyOutput: func(t *testing.T, jsCode string) {
				assert.Contains(t, jsCode, "function main()")
			},
		},
	}

		for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			wrappedSource := wrapInMainFunction(tc.source)
			err := common.WriteUTF8File(sourceFile, []byte(wrappedSource), 0644)
			require.NoError(t, err)

			// Execute lin build --format js
			cmd := exec.Command(linExe, "build", "--format", "js", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "build should succeed, output: %s", string(output))

			// Verify output file exists
			linDir := filepath.Join(tmpDir, ".lin")
			jsFile := filepath.Join(linDir, "test.js")
			assertFileExists(t, jsFile, "JavaScript file should exist")

			// Read and verify JavaScript code content
			jsCode, err := os.ReadFile(jsFile)
			require.NoError(t, err)
			require.NotEmpty(t, jsCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(jsCode))
			}
		})
	}
}

// TestBuild_SourceToLIR tests building from source to LIR format
func TestBuild_SourceToLIR(t *testing.T) {
	linExe := findLinExecutable(t)

	testCases := []struct {
		name         string
		source       string
		verifyOutput func(t *testing.T, lirCode string)
	}{
		{
			name:   "simple_integer",
			source: "42",
			verifyOutput: func(t *testing.T, lirCode string) {
				assert.Contains(t, lirCode, "main")
				assert.Contains(t, lirCode, "42")
			},
		},
		{
			name:   "addition",
			source: "1 + 2",
			verifyOutput: func(t *testing.T, lirCode string) {
				assert.Contains(t, lirCode, "main")
			},
		},
	}

		for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			wrappedSource := wrapInMainFunction(tc.source)
			err := common.WriteUTF8File(sourceFile, []byte(wrappedSource), 0644)
			require.NoError(t, err)

			// Execute lin build --format lir
			cmd := exec.Command(linExe, "build", "--format", "lir", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "build should succeed, output: %s", string(output))

			// Verify output file exists
			linDir := filepath.Join(tmpDir, ".lin")
			lirFile := filepath.Join(linDir, "test.lir")
			assertFileExists(t, lirFile, "LIR file should exist")

			// Read and verify LIR code content
			lirCode, err := os.ReadFile(lirFile)
			require.NoError(t, err)
			require.NotEmpty(t, lirCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(lirCode))
			}
		})
	}
}

// TestBuild_SourceToASM tests building from source to assembly format
func TestBuild_SourceToASM(t *testing.T) {
	linExe := findLinExecutable(t)

	testCases := []struct {
		name         string
		source       string
		verifyOutput func(t *testing.T, asmCode string)
	}{
		{
			name:   "simple_integer",
			source: "42",
			verifyOutput: func(t *testing.T, asmCode string) {
				// Assembly code should contain some basic instructions
				assert.NotEmpty(t, asmCode)
			},
		},
		{
			name:   "addition",
			source: "1 + 2",
			verifyOutput: func(t *testing.T, asmCode string) {
				assert.NotEmpty(t, asmCode)
			},
		},
	}

		for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			wrappedSource := wrapInMainFunction(tc.source)
			err := common.WriteUTF8File(sourceFile, []byte(wrappedSource), 0644)
			require.NoError(t, err)

			// Execute lin build --format asm
			cmd := exec.Command(linExe, "build", "--format", "asm", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "build should succeed, output: %s", string(output))

			// Verify output file exists
			linDir := filepath.Join(tmpDir, ".lin")
			asmFile := filepath.Join(linDir, "test.s")
			assertFileExists(t, asmFile, "assembly file should exist")

			// Read and verify assembly code content
			asmCode, err := os.ReadFile(asmFile)
			require.NoError(t, err)
			require.NotEmpty(t, asmCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(asmCode))
			}
		})
	}
}

// TestBuild_SourceToExe tests building from source to executable format
func TestBuild_SourceToExe(t *testing.T) {
	linExe := findLinExecutable(t)

	testCases := []struct {
		name     string
		source   string
		expected int64
	}{
		{
			name:     "simple_integer",
			source:   "42",
			expected: 42,
		},
		{
			name:     "addition",
			source:   "1 + 2",
			expected: 3,
		},
		{
			name:     "complex_expression",
			source:   "1 + 2 * 3",
			expected: 7,
		},
	}

		for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			wrappedSource := wrapInMainFunction(tc.source)
			err := common.WriteUTF8File(sourceFile, []byte(wrappedSource), 0644)
			require.NoError(t, err)

			// Execute lin build --format exe (or default is exe)
			cmd := exec.Command(linExe, "build", "--format", "exe", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "build should succeed, output: %s", string(output))

			// Verify output file exists (should be in current directory, not .lin directory)
			var exeFile string
			if runtime.GOOS == "windows" {
				exeFile = filepath.Join(tmpDir, "test.exe")
			} else {
				exeFile = filepath.Join(tmpDir, "test")
			}
			assertFileExists(t, exeFile, "executable file should exist")

			// Execute executable and verify output
			runCmd := exec.Command(exeFile)
			runCmd.Dir = tmpDir
			runOutput, err := runCmd.CombinedOutput()
			require.NoError(t, err, "execution should succeed")

			// Parse output (should be a number)
			outputStr := strings.TrimSpace(string(runOutput))
			outputStr = strings.TrimSuffix(outputStr, "\n")
			outputStr = strings.TrimSuffix(outputStr, "\r\n")
			// Simple verification that output is not empty
			assert.NotEmpty(t, outputStr, "executable should have output")
		})
	}
}

// TestBuild_DefaultFormat tests default format (should be exe)
func TestBuild_DefaultFormat(t *testing.T) {
	linExe := findLinExecutable(t)

	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err := common.WriteUTF8File(sourceFile, []byte(wrapInMainFunction("42")), 0644)
	require.NoError(t, err)

	// Execute lin build (without format, should default to exe)
	cmd := exec.Command(linExe, "build", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build should succeed, output: %s", string(output))

	// Verify output file exists (should be exe)
	var exeFile string
	if runtime.GOOS == "windows" {
		exeFile = filepath.Join(tmpDir, "test.exe")
	} else {
		exeFile = filepath.Join(tmpDir, "test")
	}
	assertFileExists(t, exeFile, "default format should generate executable")
}

// TestBuild_CustomOutput tests custom output path
func TestBuild_CustomOutput(t *testing.T) {
	linExe := findLinExecutable(t)

	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	customOutput := filepath.Join(tmpDir, "custom.lbc")
	err := common.WriteUTF8File(sourceFile, []byte(wrapInMainFunction("42")), 0644)
	require.NoError(t, err)

	// Execute lin build --format lbc --output custom.lbc
	cmd := exec.Command(linExe, "build", "--format", "lbc", "--output", customOutput, sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build should succeed, output: %s", string(output))

	// Verify output file is at specified location
	assertFileExists(t, customOutput, "output file should be at specified location")

	// Verify bytecode can be loaded
	instructions, err := bytecode.LoadFromFile(customOutput)
	require.NoError(t, err)
	require.NotEmpty(t, instructions)
}

// TestBuild_ErrorCases tests error cases
func TestBuild_ErrorCases(t *testing.T) {
	linExe := findLinExecutable(t)

	t.Run("nonexistent_file", func(t *testing.T) {
		cmd := exec.Command(linExe, "build", "nonexistent.lin")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "nonexistent file should cause error")
		assert.Contains(t, string(output), "Error")
	})

	t.Run("invalid_format", func(t *testing.T) {
		tmpDir := t.TempDir()
		sourceFile := filepath.Join(tmpDir, "test.lin")
		err := common.WriteUTF8File(sourceFile, []byte(wrapInMainFunction("42")), 0644)
		require.NoError(t, err)

		cmd := exec.Command(linExe, "build", "--format", "invalid", sourceFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "invalid format should cause error")
		assert.Contains(t, string(output), "invalid format")
	})

	t.Run("missing_file_argument", func(t *testing.T) {
		cmd := exec.Command(linExe, "build")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "missing file argument should cause error")
		assert.Contains(t, string(output), "Usage")
	})
}

// TestBuild_FromCFile tests building from .c intermediate files
func TestBuild_FromCFile(t *testing.T) {
	linExe := findLinExecutable(t)

	// First, create a .c file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err := common.WriteUTF8File(sourceFile, []byte(wrapInMainFunction("42")), 0644)
	require.NoError(t, err)

	// Build to C first
	cmd := exec.Command(linExe, "build", "--format", "c", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build to C should succeed, output: %s", string(output))

	linDir := filepath.Join(tmpDir, ".lin")
	cFile := filepath.Join(linDir, "test.c")
	assertFileExists(t, cFile, "C file should exist")

	t.Run("c_to_exe", func(t *testing.T) {
		// Check if gcc is available
		_, err := findGCC()
		if err != nil {
			t.Skip("Skipping test: gcc not installed")
		}

		// Build from .c to exe
		cmd := exec.Command(linExe, "build", "--format", "exe", cFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from C to exe should succeed, output: %s", string(output))

		// Verify executable exists
		var exeFile string
		if runtime.GOOS == "windows" {
			exeFile = filepath.Join(tmpDir, "test.exe")
		} else {
			exeFile = filepath.Join(tmpDir, "test")
		}
		assertFileExists(t, exeFile, "executable should exist")

		// Run executable and verify output
		runCmd := exec.Command(exeFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "execution should succeed")
		outputStr := strings.TrimSpace(string(runOutput))
		assert.Equal(t, "42", outputStr)
	})

	t.Run("c_to_asm", func(t *testing.T) {
		// Check if gcc is available
		_, err := findGCC()
		if err != nil {
			t.Skip("Skipping test: gcc not installed")
		}

		// Build from .c to asm
		cmd := exec.Command(linExe, "build", "--format", "asm", cFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from C to asm should succeed, output: %s", string(output))

		// Verify assembly file exists
		asmFile := filepath.Join(linDir, "test.s")
		assertFileExists(t, asmFile, "assembly file should exist")

		// Verify assembly file is not empty
		asmCode, err := os.ReadFile(asmFile)
		require.NoError(t, err)
		assert.NotEmpty(t, asmCode, "assembly file should not be empty")
	})

	t.Run("c_invalid_format", func(t *testing.T) {
		// Try to build .c file with invalid format
		cmd := exec.Command(linExe, "build", "--format", "lbc", cFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "invalid format should cause error")
		assert.Contains(t, string(output), "Error")
		assert.Contains(t, string(output), "can only be 'asm' or 'exe'")
	})
}

// TestBuild_FromASMFile tests building from .s (assembly) intermediate files
func TestBuild_FromASMFile(t *testing.T) {
	linExe := findLinExecutable(t)

	// First, create a .s file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err := common.WriteUTF8File(sourceFile, []byte(wrapInMainFunction("42")), 0644)
	require.NoError(t, err)

	// Build to ASM first
	cmd := exec.Command(linExe, "build", "--format", "asm", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build to ASM should succeed, output: %s", string(output))

	linDir := filepath.Join(tmpDir, ".lin")
	asmFile := filepath.Join(linDir, "test.s")
	assertFileExists(t, asmFile, "assembly file should exist")

	t.Run("asm_to_exe", func(t *testing.T) {
		// Check if assembler is available
		_, err := exec.LookPath("as")
		if err != nil && runtime.GOOS != "windows" {
			t.Skip("Skipping test: assembler not installed")
		}

		// Build from .s to exe
		cmd := exec.Command(linExe, "build", "--format", "exe", asmFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from ASM to exe should succeed, output: %s", string(output))

		// Verify executable exists
		var exeFile string
		if runtime.GOOS == "windows" {
			exeFile = filepath.Join(tmpDir, "test.exe")
		} else {
			exeFile = filepath.Join(tmpDir, "test")
		}
		assertFileExists(t, exeFile, "executable should exist")

		// Run executable and verify output
		runCmd := exec.Command(exeFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "execution should succeed")
		outputStr := strings.TrimSpace(string(runOutput))
		assert.Equal(t, "42", outputStr)
	})

	t.Run("asm_invalid_format", func(t *testing.T) {
		// Try to build .s file with invalid format
		cmd := exec.Command(linExe, "build", "--format", "c", asmFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "invalid format should cause error")
		assert.Contains(t, string(output), "Error")
		assert.Contains(t, string(output), "can only be 'exe'")
	})
}

// TestBuild_FromLIRFile tests building from .lir intermediate files
func TestBuild_FromLIRFile(t *testing.T) {
	linExe := findLinExecutable(t)

	// First, create a .lir file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err := common.WriteUTF8File(sourceFile, []byte(wrapInMainFunction("42")), 0644)
	require.NoError(t, err)

	// Build to LIR first
	cmd := exec.Command(linExe, "build", "--format", "lir", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build to LIR should succeed, output: %s", string(output))

	linDir := filepath.Join(tmpDir, ".lin")
	lirFile := filepath.Join(linDir, "test.lir")
	assertFileExists(t, lirFile, "LIR file should exist")

	t.Run("lir_to_lbc", func(t *testing.T) {
		// Build from .lir to lbc
		cmd := exec.Command(linExe, "build", "--format", "lbc", lirFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from LIR to lbc should succeed, output: %s", string(output))

		// Verify bytecode file exists
		bytecodeFile := filepath.Join(linDir, "test.lbc")
		assertFileExists(t, bytecodeFile, "bytecode file should exist")

		// Verify bytecode can be loaded and executed
		instructions, err := bytecode.LoadFromFile(bytecodeFile)
		require.NoError(t, err)
		require.NotEmpty(t, instructions)

		vm := bytecode.NewVM()
		result, err := vm.Execute(instructions)
		require.NoError(t, err)
		assert.Equal(t, int64(42), result)
	})

	t.Run("lir_to_c", func(t *testing.T) {
		// Build from .lir to c
		cmd := exec.Command(linExe, "build", "--format", "c", lirFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from LIR to C should succeed, output: %s", string(output))

		// Verify C file exists
		cFile := filepath.Join(linDir, "test.c")
		assertFileExists(t, cFile, "C file should exist")

		// Verify C code content
		cCode, err := os.ReadFile(cFile)
		require.NoError(t, err)
		assert.Contains(t, string(cCode), "#include <stdio.h>")
		assert.Contains(t, string(cCode), "long expr_main()")
	})

	t.Run("lir_to_js", func(t *testing.T) {
		// Build from .lir to js
		cmd := exec.Command(linExe, "build", "--format", "js", lirFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from LIR to JS should succeed, output: %s", string(output))

		// Verify JS file exists
		jsFile := filepath.Join(linDir, "test.js")
		assertFileExists(t, jsFile, "JavaScript file should exist")

		// Verify JS code content
		jsCode, err := os.ReadFile(jsFile)
		require.NoError(t, err)
		assert.Contains(t, string(jsCode), "function main()")
	})

	t.Run("lir_to_asm", func(t *testing.T) {
		// Build from .lir to asm
		cmd := exec.Command(linExe, "build", "--format", "asm", lirFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from LIR to ASM should succeed, output: %s", string(output))

		// Verify assembly file exists
		asmFile := filepath.Join(linDir, "test.s")
		assertFileExists(t, asmFile, "assembly file should exist")

		// Verify assembly file is not empty
		asmCode, err := os.ReadFile(asmFile)
		require.NoError(t, err)
		assert.NotEmpty(t, asmCode, "assembly file should not be empty")
	})

	t.Run("lir_to_exe", func(t *testing.T) {
		// Check if assembler is available
		_, err := exec.LookPath("as")
		if err != nil && runtime.GOOS != "windows" {
			t.Skip("Skipping test: assembler not installed")
		}

		// Build from .lir to exe
		cmd := exec.Command(linExe, "build", "--format", "exe", lirFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from LIR to exe should succeed, output: %s", string(output))

		// Verify executable exists
		var exeFile string
		if runtime.GOOS == "windows" {
			exeFile = filepath.Join(tmpDir, "test.exe")
		} else {
			exeFile = filepath.Join(tmpDir, "test")
		}
		assertFileExists(t, exeFile, "executable should exist")

		// Run executable and verify output
		runCmd := exec.Command(exeFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "execution should succeed")
		outputStr := strings.TrimSpace(string(runOutput))
		assert.Equal(t, "42", outputStr)
	})

	t.Run("lir_to_lir_error", func(t *testing.T) {
		// Try to build .lir file to lir (should fail)
		cmd := exec.Command(linExe, "build", "--format", "lir", lirFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "building LIR to LIR should cause error")
		assert.Contains(t, string(output), "Error")
		assert.Contains(t, string(output), "cannot be 'lir'")
	})

	t.Run("lir_default_format", func(t *testing.T) {
		// Check if assembler is available
		_, err := exec.LookPath("as")
		if err != nil && runtime.GOOS != "windows" {
			t.Skip("Skipping test: assembler not installed")
		}

		// Build from .lir without format (should default to exe)
		cmd := exec.Command(linExe, "build", lirFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "build from LIR with default format should succeed, output: %s", string(output))

		// Verify executable exists
		var exeFile string
		if runtime.GOOS == "windows" {
			exeFile = filepath.Join(tmpDir, "test.exe")
		} else {
			exeFile = filepath.Join(tmpDir, "test")
		}
		assertFileExists(t, exeFile, "executable should exist")
	})
}
