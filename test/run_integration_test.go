package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRun_SourceDefaultFormat tests running from source (default format lbc)
func TestRun_SourceDefaultFormat(t *testing.T) {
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
			name:     "multiplication",
			source:   "5 * 4",
			expected: 20,
		},
		{
			name:     "complex_expression",
			source:   "1 + 2 * 3",
			expected: 7,
		},
		{
			name:     "nested_expression",
			source:   "(10 + 5) * 2",
			expected: 30,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Execute lin run (default format lbc)
			cmd := exec.Command(linExe, "run", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "run should succeed, output: %s", string(output))

			// Parse output (should be a number)
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err, "output should be an integer")
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToLBC tests running from source (explicitly specify lbc format)
func TestRun_SourceToLBC(t *testing.T) {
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
			name:     "division",
			source:   "20 / 4",
			expected: 5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Execute lin run --format lbc
			cmd := exec.Command(linExe, "run", "--format", "lbc", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "run should succeed, output: %s", string(output))

			// Parse output
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToJS tests running from source (JavaScript format)
func TestRun_SourceToJS(t *testing.T) {
	// Check if node is available
	_, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Skipping test: node not installed")
	}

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
			name:     "multiplication",
			source:   "3 * 4",
			expected: 12,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Execute lin run --format js
			cmd := exec.Command(linExe, "run", "--format", "js", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "run should succeed, output: %s", string(output))

			// Parse output
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToC tests running from source (C format)
func TestRun_SourceToC(t *testing.T) {
	// Check if gcc is available
	gccPath, err := findGCC()
	if err != nil {
		t.Skip("Skipping test: gcc not installed")
	}
	_ = gccPath // Avoid unused variable warning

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
			name:     "multiplication",
			source:   "5 * 4",
			expected: 20,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Execute lin run --format c
			cmd := exec.Command(linExe, "run", "--format", "c", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "run should succeed, output: %s", string(output))

			// Parse output
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToASM tests running from source (assembly format)
func TestRun_SourceToASM(t *testing.T) {
	// Check if assembler and linker are available
	_, err := exec.LookPath("as")
	if err != nil {
		// On Windows, try to find MSYS2 paths
		if runtime.GOOS == "windows" {
			msys2Paths := []string{
				"e:\\msys64\\mingw64\\bin\\as.exe",
				"C:\\msys64\\mingw64\\bin\\as.exe",
			}
			found := false
			for _, path := range msys2Paths {
				if _, statErr := os.Stat(path); statErr == nil {
					found = true
					break
				}
			}
			if !found {
				t.Skip("Skipping test: assembler not installed")
			}
		} else {
			t.Skip("Skipping test: assembler not installed")
		}
	}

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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Execute lin run --format asm
			cmd := exec.Command(linExe, "run", "--format", "asm", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "run should succeed, output: %s", string(output))

			// Parse output
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToExe tests running from source (executable format)
func TestRun_SourceToExe(t *testing.T) {
	// Check if necessary tools are available
	_, err := exec.LookPath("as")
	if err != nil && runtime.GOOS != "windows" {
		t.Skip("Skipping test: assembler not installed")
	}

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
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Execute lin run --format exe
			cmd := exec.Command(linExe, "run", "--format", "exe", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "run should succeed, output: %s", string(output))

			// Parse output
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_ErrorCases tests error cases
func TestRun_ErrorCases(t *testing.T) {
	linExe := findLinExecutable(t)

	t.Run("nonexistent_file", func(t *testing.T) {
		cmd := exec.Command(linExe, "run", "nonexistent.lin")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "nonexistent file should cause error")
		assert.Contains(t, string(output), "Error")
	})

	t.Run("invalid_format", func(t *testing.T) {
		tmpDir := t.TempDir()
		sourceFile := filepath.Join(tmpDir, "test.lin")
		err := common.WriteUTF8File(sourceFile, []byte("42"), 0644)
		require.NoError(t, err)

		// lir format cannot be used for run
		cmd := exec.Command(linExe, "run", "--format", "lir", sourceFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "lir format should cause error")
		assert.Contains(t, string(output), "invalid format")
	})

	t.Run("missing_file_argument", func(t *testing.T) {
		cmd := exec.Command(linExe, "run")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "missing file argument should cause error")
		assert.Contains(t, string(output), "Usage")
	})

	t.Run("invalid_syntax", func(t *testing.T) {
		tmpDir := t.TempDir()
		sourceFile := filepath.Join(tmpDir, "test.lin")
		// Write invalid syntax
		err := common.WriteUTF8File(sourceFile, []byte("1 + + 2"), 0644)
		require.NoError(t, err)

		cmd := exec.Command(linExe, "run", sourceFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "invalid syntax should cause error")
		assert.Contains(t, string(output), "Error")
	})
}

// TestRun_ComplexExpressions tests complex expressions
func TestRun_ComplexExpressions(t *testing.T) {
	linExe := findLinExecutable(t)

	testCases := []struct {
		name     string
		source   string
		expected int64
	}{
		{
			name:     "chained_addition",
			source:   "1 + 2 + 3 + 4",
			expected: 10,
		},
		{
			name:     "division_chain",
			source:   "100 / 2 / 5",
			expected: 10,
		},
		{
			name:     "multiplication_chain",
			source:   "2 * 3 * 4",
			expected: 24,
		},
		{
			name:     "mixed_operations",
			source:   "1 + 2 * 3 - 4 / 2",
			expected: 5, // 1 + (2 * 3) - (4 / 2) = 1 + 6 - 2 = 5
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			sourceFile := filepath.Join(tmpDir, "test.lin")
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Execute lin run (default format)
			cmd := exec.Command(linExe, "run", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "run should succeed, output: %s", string(output))

			// Parse output
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_FromBytecodeFile tests running from .lbc intermediate files
func TestRun_FromBytecodeFile(t *testing.T) {
	linExe := findLinExecutable(t)

	// First, create a .lbc file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err := common.WriteUTF8File(sourceFile, []byte("42"), 0644)
	require.NoError(t, err)

	// Build to bytecode first
	cmd := exec.Command(linExe, "build", "--format", "lbc", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build to bytecode should succeed, output: %s", string(output))

	linDir := filepath.Join(tmpDir, ".lin")
	bytecodeFile := filepath.Join(linDir, "test.lbc")
	assertFileExists(t, bytecodeFile, "bytecode file should exist")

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
			name:     "multiplication",
			source:   "5 * 4",
			expected: 20,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create new bytecode file for this test case
			testSourceFile := filepath.Join(tmpDir, tc.name+".lin")
			err := common.WriteUTF8File(testSourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Build to bytecode
			buildCmd := exec.Command(linExe, "build", "--format", "lbc", testSourceFile)
			buildCmd.Dir = tmpDir
			_, err = buildCmd.CombinedOutput()
			require.NoError(t, err)

			testBytecodeFile := filepath.Join(linDir, tc.name+".lbc")
			assertFileExists(t, testBytecodeFile, "bytecode file should exist")

			// Run from bytecode file
			runCmd := exec.Command(linExe, "run", testBytecodeFile)
			runCmd.Dir = tmpDir
			runOutput, err := runCmd.CombinedOutput()
			require.NoError(t, err, "run from bytecode should succeed, output: %s", string(runOutput))

			// Parse output
			outputStr := strings.TrimSpace(string(runOutput))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_FromJSFile tests running from .js intermediate files
func TestRun_FromJSFile(t *testing.T) {
	// Check if node is available
	_, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Skipping test: node not installed")
	}

	linExe := findLinExecutable(t)

	// First, create a .js file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err = common.WriteUTF8File(sourceFile, []byte("42"), 0644)
	require.NoError(t, err)

	// Build to JavaScript first
	cmd := exec.Command(linExe, "build", "--format", "js", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build to JavaScript should succeed, output: %s", string(output))

	linDir := filepath.Join(tmpDir, ".lin")
	jsFile := filepath.Join(linDir, "test.js")
	assertFileExists(t, jsFile, "JavaScript file should exist")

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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create new JS file for this test case
			testSourceFile := filepath.Join(tmpDir, tc.name+".lin")
			err := common.WriteUTF8File(testSourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Build to JavaScript
			buildCmd := exec.Command(linExe, "build", "--format", "js", testSourceFile)
			buildCmd.Dir = tmpDir
			_, err = buildCmd.CombinedOutput()
			require.NoError(t, err)

			testJSFile := filepath.Join(linDir, tc.name+".js")
			assertFileExists(t, testJSFile, "JavaScript file should exist")

			// Run from JavaScript file
			runCmd := exec.Command(linExe, "run", testJSFile)
			runCmd.Dir = tmpDir
			runOutput, err := runCmd.CombinedOutput()
			require.NoError(t, err, "run from JavaScript should succeed, output: %s", string(runOutput))

			// Parse output
			outputStr := strings.TrimSpace(string(runOutput))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_FromCFile tests running from .c intermediate files
func TestRun_FromCFile(t *testing.T) {
	// Check if gcc is available
	_, err := findGCC()
	if err != nil {
		t.Skip("Skipping test: gcc not installed")
	}

	linExe := findLinExecutable(t)

	// First, create a .c file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err = common.WriteUTF8File(sourceFile, []byte("42"), 0644)
	require.NoError(t, err)

	// Build to C first
	cmd := exec.Command(linExe, "build", "--format", "c", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build to C should succeed, output: %s", string(output))

	linDir := filepath.Join(tmpDir, ".lin")
	cFile := filepath.Join(linDir, "test.c")
	assertFileExists(t, cFile, "C file should exist")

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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create new C file for this test case
			testSourceFile := filepath.Join(tmpDir, tc.name+".lin")
			err := common.WriteUTF8File(testSourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Build to C
			buildCmd := exec.Command(linExe, "build", "--format", "c", testSourceFile)
			buildCmd.Dir = tmpDir
			_, err = buildCmd.CombinedOutput()
			require.NoError(t, err)

			testCFile := filepath.Join(linDir, tc.name+".c")
			assertFileExists(t, testCFile, "C file should exist")

			// Run from C file
			runCmd := exec.Command(linExe, "run", testCFile)
			runCmd.Dir = tmpDir
			runOutput, err := runCmd.CombinedOutput()
			require.NoError(t, err, "run from C should succeed, output: %s", string(runOutput))

			// Parse output
			outputStr := strings.TrimSpace(string(runOutput))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_FromASMFile tests running from .s (assembly) intermediate files
func TestRun_FromASMFile(t *testing.T) {
	// Check if assembler is available
	_, err := exec.LookPath("as")
	if err != nil {
		if runtime.GOOS == "windows" {
			msys2Paths := []string{
				"e:\\msys64\\mingw64\\bin\\as.exe",
				"C:\\msys64\\mingw64\\bin\\as.exe",
			}
			found := false
			for _, path := range msys2Paths {
				if _, statErr := os.Stat(path); statErr == nil {
					found = true
					break
				}
			}
			if !found {
				t.Skip("Skipping test: assembler not installed")
			}
		} else {
			t.Skip("Skipping test: assembler not installed")
		}
	}

	linExe := findLinExecutable(t)

	// First, create a .s file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err = common.WriteUTF8File(sourceFile, []byte("42"), 0644)
	require.NoError(t, err)

	// Build to assembly first
	cmd := exec.Command(linExe, "build", "--format", "asm", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build to assembly should succeed, output: %s", string(output))

	linDir := filepath.Join(tmpDir, ".lin")
	asmFile := filepath.Join(linDir, "test.s")
	assertFileExists(t, asmFile, "assembly file should exist")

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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create new assembly file for this test case
			testSourceFile := filepath.Join(tmpDir, tc.name+".lin")
			err := common.WriteUTF8File(testSourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// Build to assembly
			buildCmd := exec.Command(linExe, "build", "--format", "asm", testSourceFile)
			buildCmd.Dir = tmpDir
			_, err = buildCmd.CombinedOutput()
			require.NoError(t, err)

			testAsmFile := filepath.Join(linDir, tc.name+".s")
			assertFileExists(t, testAsmFile, "assembly file should exist")

			// Run from assembly file
			runCmd := exec.Command(linExe, "run", testAsmFile)
			runCmd.Dir = tmpDir
			runOutput, err := runCmd.CombinedOutput()
			require.NoError(t, err, "run from assembly should succeed, output: %s", string(runOutput))

			// Parse output
			outputStr := strings.TrimSpace(string(runOutput))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_FromLIRFile tests running from .lir intermediate files
func TestRun_FromLIRFile(t *testing.T) {
	linExe := findLinExecutable(t)

	// First, create a .lir file by building from source
	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err := common.WriteUTF8File(sourceFile, []byte("42"), 0644)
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
		// Check if assembler is available
		// Note: When input is .lir file and format is lbc, it defaults to exe
		_, err := exec.LookPath("as")
		if err != nil {
			// On Windows, try MSYS2 paths
			if runtime.GOOS == "windows" {
				msys2Paths := []string{
					"e:\\msys64\\mingw64\\bin\\as.exe",
					"C:\\msys64\\mingw64\\bin\\as.exe",
				}
				found := false
				for _, path := range msys2Paths {
					if _, statErr := os.Stat(path); statErr == nil {
						found = true
						break
					}
				}
				if !found {
					t.Skip("Skipping test: assembler not installed (lbc format defaults to exe for .lir files)")
				}
			} else {
				t.Skip("Skipping test: assembler not installed (lbc format defaults to exe for .lir files)")
			}
		}

		// Run from .lir file with lbc format (will default to exe)
		runCmd := exec.Command(linExe, "run", "--format", "lbc", lirFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "run from LIR with lbc format should succeed, output: %s", string(runOutput))

		// Parse output
		outputStr := strings.TrimSpace(string(runOutput))
		result, err := strconv.ParseInt(outputStr, 10, 64)
		require.NoError(t, err)
		assert.Equal(t, int64(42), result)
	})

	t.Run("lir_to_js", func(t *testing.T) {
		// Check if node is available
		_, err := exec.LookPath("node")
		if err != nil {
			t.Skip("Skipping test: node not installed")
		}

		// Run from .lir file with js format
		runCmd := exec.Command(linExe, "run", "--format", "js", lirFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "run from LIR with js format should succeed, output: %s", string(runOutput))

		// Parse output
		outputStr := strings.TrimSpace(string(runOutput))
		result, err := strconv.ParseInt(outputStr, 10, 64)
		require.NoError(t, err)
		assert.Equal(t, int64(42), result)
	})

	t.Run("lir_to_c", func(t *testing.T) {
		// Check if gcc is available
		_, err := findGCC()
		if err != nil {
			t.Skip("Skipping test: gcc not installed")
		}

		// Run from .lir file with c format
		runCmd := exec.Command(linExe, "run", "--format", "c", lirFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "run from LIR with c format should succeed, output: %s", string(runOutput))

		// Parse output
		outputStr := strings.TrimSpace(string(runOutput))
		result, err := strconv.ParseInt(outputStr, 10, 64)
		require.NoError(t, err)
		assert.Equal(t, int64(42), result)
	})

	t.Run("lir_to_exe", func(t *testing.T) {
		// Check if assembler is available
		_, err := exec.LookPath("as")
		if err != nil {
			// On Windows, try MSYS2 paths
			if runtime.GOOS == "windows" {
				msys2Paths := []string{
					"e:\\msys64\\mingw64\\bin\\as.exe",
					"C:\\msys64\\mingw64\\bin\\as.exe",
				}
				found := false
				for _, path := range msys2Paths {
					if _, statErr := os.Stat(path); statErr == nil {
						found = true
						break
					}
				}
				if !found {
					t.Skip("Skipping test: assembler not installed")
				}
			} else {
				t.Skip("Skipping test: assembler not installed")
			}
		}

		// Run from .lir file with exe format
		runCmd := exec.Command(linExe, "run", "--format", "exe", lirFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "run from LIR with exe format should succeed, output: %s", string(runOutput))

		// Parse output
		outputStr := strings.TrimSpace(string(runOutput))
		result, err := strconv.ParseInt(outputStr, 10, 64)
		require.NoError(t, err)
		assert.Equal(t, int64(42), result)
	})

	t.Run("lir_to_lir_error", func(t *testing.T) {
		// Try to run .lir file with lir format (should fail)
		runCmd := exec.Command(linExe, "run", "--format", "lir", lirFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.Error(t, err, "running LIR with lir format should cause error")
		assert.Contains(t, string(runOutput), "Error")
		assert.Contains(t, string(runOutput), "cannot be 'lir'")
	})

	t.Run("lir_default_format", func(t *testing.T) {
		// Check if assembler is available
		_, err := exec.LookPath("as")
		if err != nil {
			// On Windows, try MSYS2 paths
			if runtime.GOOS == "windows" {
				msys2Paths := []string{
					"e:\\msys64\\mingw64\\bin\\as.exe",
					"C:\\msys64\\mingw64\\bin\\as.exe",
				}
				found := false
				for _, path := range msys2Paths {
					if _, statErr := os.Stat(path); statErr == nil {
						found = true
						break
					}
				}
				if !found {
					t.Skip("Skipping test: assembler not installed")
				}
			} else {
				t.Skip("Skipping test: assembler not installed")
			}
		}

		// Run from .lir file without format (should default to exe)
		runCmd := exec.Command(linExe, "run", lirFile)
		runCmd.Dir = tmpDir
		runOutput, err := runCmd.CombinedOutput()
		require.NoError(t, err, "run from LIR with default format should succeed, output: %s", string(runOutput))

		// Parse output
		outputStr := strings.TrimSpace(string(runOutput))
		result, err := strconv.ParseInt(outputStr, 10, 64)
		require.NoError(t, err)
		assert.Equal(t, int64(42), result)
	})
}

// findGCC finds gcc compiler (for C format tests)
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
		return "", err
	}
	return gccPath, nil
}
