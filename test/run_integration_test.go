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

// TestRun_SourceDefaultFormat 测试从源码运行（默认格式 lbc）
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

			// 执行 lin run（默认格式 lbc）
			cmd := exec.Command(linExe, "run", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "运行应该成功，输出: %s", string(output))

			// 解析输出（应该是数字）
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err, "输出应该是整数")
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToLBC 测试从源码运行（显式指定 lbc 格式）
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

			// 执行 lin run --format lbc
			cmd := exec.Command(linExe, "run", "--format", "lbc", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "运行应该成功，输出: %s", string(output))

			// 解析输出
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToJS 测试从源码运行（JavaScript 格式）
func TestRun_SourceToJS(t *testing.T) {
	// 检查 node 是否可用
	_, err := exec.LookPath("node")
	if err != nil {
		t.Skip("跳过测试：node 未安装")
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

			// 执行 lin run --format js
			cmd := exec.Command(linExe, "run", "--format", "js", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "运行应该成功，输出: %s", string(output))

			// 解析输出
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToC 测试从源码运行（C 格式）
func TestRun_SourceToC(t *testing.T) {
	// 检查 gcc 是否可用
	gccPath, err := findGCC()
	if err != nil {
		t.Skip("跳过测试：gcc 未安装")
	}
	_ = gccPath // 避免未使用变量警告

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

			// 执行 lin run --format c
			cmd := exec.Command(linExe, "run", "--format", "c", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "运行应该成功，输出: %s", string(output))

			// 解析输出
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToASM 测试从源码运行（汇编格式）
func TestRun_SourceToASM(t *testing.T) {
	// 检查汇编器和链接器是否可用
	_, err := exec.LookPath("as")
	if err != nil {
		// 在 Windows 上尝试查找 MSYS2 路径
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
				t.Skip("跳过测试：汇编器未安装")
			}
		} else {
			t.Skip("跳过测试：汇编器未安装")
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

			// 执行 lin run --format asm
			cmd := exec.Command(linExe, "run", "--format", "asm", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "运行应该成功，输出: %s", string(output))

			// 解析输出
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_SourceToExe 测试从源码运行（可执行文件格式）
func TestRun_SourceToExe(t *testing.T) {
	// 检查必要的工具是否可用
	_, err := exec.LookPath("as")
	if err != nil && runtime.GOOS != "windows" {
		t.Skip("跳过测试：汇编器未安装")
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

			// 执行 lin run --format exe
			cmd := exec.Command(linExe, "run", "--format", "exe", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "运行应该成功，输出: %s", string(output))

			// 解析输出
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestRun_ErrorCases 测试错误情况
func TestRun_ErrorCases(t *testing.T) {
	linExe := findLinExecutable(t)

	t.Run("nonexistent_file", func(t *testing.T) {
		cmd := exec.Command(linExe, "run", "nonexistent.lin")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "不存在的文件应该导致错误")
		assert.Contains(t, string(output), "Error")
	})

	t.Run("invalid_format", func(t *testing.T) {
		tmpDir := t.TempDir()
		sourceFile := filepath.Join(tmpDir, "test.lin")
		err := common.WriteUTF8File(sourceFile, []byte("42"), 0644)
		require.NoError(t, err)

		// lir 格式不能用于 run
		cmd := exec.Command(linExe, "run", "--format", "lir", sourceFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "lir 格式应该导致错误")
		assert.Contains(t, string(output), "invalid format")
	})

	t.Run("missing_file_argument", func(t *testing.T) {
		cmd := exec.Command(linExe, "run")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "缺少文件参数应该导致错误")
		assert.Contains(t, string(output), "Usage")
	})

	t.Run("invalid_syntax", func(t *testing.T) {
		tmpDir := t.TempDir()
		sourceFile := filepath.Join(tmpDir, "test.lin")
		// 写入无效语法
		err := common.WriteUTF8File(sourceFile, []byte("1 + + 2"), 0644)
		require.NoError(t, err)

		cmd := exec.Command(linExe, "run", sourceFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "无效语法应该导致错误")
		assert.Contains(t, string(output), "Error")
	})
}

// TestRun_ComplexExpressions 测试复杂表达式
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

			// 执行 lin run（默认格式）
			cmd := exec.Command(linExe, "run", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "运行应该成功，输出: %s", string(output))

			// 解析输出
			outputStr := strings.TrimSpace(string(output))
			result, err := strconv.ParseInt(outputStr, 10, 64)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// findGCC 查找 gcc 编译器（用于 C 格式测试）
func findGCC() (string, error) {
	gccPath, err := exec.LookPath("gcc")
	if err != nil {
		// 在 Windows 上尝试 MSYS2/MinGW 路径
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
		// 尝试 clang 作为后备
		clangPath, clangErr := exec.LookPath("clang")
		if clangErr == nil {
			return clangPath, nil
		}
		return "", err
	}
	return gccPath, nil
}

