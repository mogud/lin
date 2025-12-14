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

// assertFileExists 检查文件是否存在
func assertFileExists(t *testing.T, filePath string, msgAndArgs ...interface{}) {
	_, err := os.Stat(filePath)
	require.NoError(t, err, msgAndArgs...)
}

// findLinExecutable 查找 lin 可执行文件路径
func findLinExecutable(t *testing.T) string {
	// 尝试从项目根目录查找
	// 测试目录在 test/，所以需要回到上一级
	testDir, err := os.Getwd()
	require.NoError(t, err)

	// 获取项目根目录（test 的父目录）
	projectRoot := filepath.Dir(testDir)

	// 根据操作系统确定可执行文件名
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

	// 如果找不到，尝试在 PATH 中查找
	path, err := exec.LookPath(exeName)
	if err == nil {
		return path
	}

	t.Fatalf("无法找到 lin 可执行文件，请先构建: go build -o lin.exe ./cmd/lin")
	return ""
}

// TestBuild_SourceToLBC 测试从源码构建到字节码格式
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
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// 执行 lin build --format lbc
			cmd := exec.Command(linExe, "build", "--format", "lbc", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "构建应该成功，输出: %s", string(output))

			// 验证输出文件存在（应该在 .lin 目录中）
			linDir := filepath.Join(tmpDir, ".lin")
			bytecodeFile := filepath.Join(linDir, "test.lbc")
			assertFileExists(t, bytecodeFile, "字节码文件应该存在")

			// 验证字节码可以加载和执行
			instructions, err := bytecode.LoadFromFile(bytecodeFile)
			require.NoError(t, err)
			require.NotEmpty(t, instructions)

			// 执行字节码验证结果
			vm := bytecode.NewVM()
			result, err := vm.Execute(instructions)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestBuild_SourceToC 测试从源码构建到 C 代码格式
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
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// 执行 lin build --format c
			cmd := exec.Command(linExe, "build", "--format", "c", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "构建应该成功，输出: %s", string(output))

			// 验证输出文件存在
			linDir := filepath.Join(tmpDir, ".lin")
			cFile := filepath.Join(linDir, "test.c")
			assertFileExists(t, cFile, "C 代码文件应该存在")

			// 读取并验证 C 代码内容
			cCode, err := os.ReadFile(cFile)
			require.NoError(t, err)
			require.NotEmpty(t, cCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(cCode))
			}
		})
	}
}

// TestBuild_SourceToJS 测试从源码构建到 JavaScript 格式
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
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// 执行 lin build --format js
			cmd := exec.Command(linExe, "build", "--format", "js", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "构建应该成功，输出: %s", string(output))

			// 验证输出文件存在
			linDir := filepath.Join(tmpDir, ".lin")
			jsFile := filepath.Join(linDir, "test.js")
			assertFileExists(t, jsFile, "JavaScript 文件应该存在")

			// 读取并验证 JavaScript 代码内容
			jsCode, err := os.ReadFile(jsFile)
			require.NoError(t, err)
			require.NotEmpty(t, jsCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(jsCode))
			}
		})
	}
}

// TestBuild_SourceToLIR 测试从源码构建到 LIR 格式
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
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// 执行 lin build --format lir
			cmd := exec.Command(linExe, "build", "--format", "lir", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "构建应该成功，输出: %s", string(output))

			// 验证输出文件存在
			linDir := filepath.Join(tmpDir, ".lin")
			lirFile := filepath.Join(linDir, "test.lir")
			assertFileExists(t, lirFile, "LIR 文件应该存在")

			// 读取并验证 LIR 代码内容
			lirCode, err := os.ReadFile(lirFile)
			require.NoError(t, err)
			require.NotEmpty(t, lirCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(lirCode))
			}
		})
	}
}

// TestBuild_SourceToASM 测试从源码构建到汇编格式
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
				// 汇编代码应该包含一些基本指令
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
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// 执行 lin build --format asm
			cmd := exec.Command(linExe, "build", "--format", "asm", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "构建应该成功，输出: %s", string(output))

			// 验证输出文件存在
			linDir := filepath.Join(tmpDir, ".lin")
			asmFile := filepath.Join(linDir, "test.s")
			assertFileExists(t, asmFile, "汇编文件应该存在")

			// 读取并验证汇编代码内容
			asmCode, err := os.ReadFile(asmFile)
			require.NoError(t, err)
			require.NotEmpty(t, asmCode)

			if tc.verifyOutput != nil {
				tc.verifyOutput(t, string(asmCode))
			}
		})
	}
}

// TestBuild_SourceToExe 测试从源码构建到可执行文件格式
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
			err := common.WriteUTF8File(sourceFile, []byte(tc.source), 0644)
			require.NoError(t, err)

			// 执行 lin build --format exe（或默认就是 exe）
			cmd := exec.Command(linExe, "build", "--format", "exe", sourceFile)
			cmd.Dir = tmpDir
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "构建应该成功，输出: %s", string(output))

			// 验证输出文件存在（应该在当前目录，不在 .lin 目录）
			var exeFile string
			if runtime.GOOS == "windows" {
				exeFile = filepath.Join(tmpDir, "test.exe")
			} else {
				exeFile = filepath.Join(tmpDir, "test")
			}
			assertFileExists(t, exeFile, "可执行文件应该存在")

			// 执行可执行文件并验证输出
			runCmd := exec.Command(exeFile)
			runCmd.Dir = tmpDir
			runOutput, err := runCmd.CombinedOutput()
			require.NoError(t, err, "执行应该成功")

			// 解析输出（应该是数字）
			outputStr := strings.TrimSpace(string(runOutput))
			outputStr = strings.TrimSuffix(outputStr, "\n")
			outputStr = strings.TrimSuffix(outputStr, "\r\n")
			// 简单验证输出不为空
			assert.NotEmpty(t, outputStr, "可执行文件应该有输出")
		})
	}
}

// TestBuild_DefaultFormat 测试默认格式（应该是 exe）
func TestBuild_DefaultFormat(t *testing.T) {
	linExe := findLinExecutable(t)

	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	err := common.WriteUTF8File(sourceFile, []byte("42"), 0644)
	require.NoError(t, err)

	// 执行 lin build（不指定格式，应该默认是 exe）
	cmd := exec.Command(linExe, "build", sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "构建应该成功，输出: %s", string(output))

	// 验证输出文件存在（应该是 exe）
	var exeFile string
	if runtime.GOOS == "windows" {
		exeFile = filepath.Join(tmpDir, "test.exe")
	} else {
		exeFile = filepath.Join(tmpDir, "test")
	}
	assertFileExists(t, exeFile, "默认格式应该生成可执行文件")
}

// TestBuild_CustomOutput 测试自定义输出路径
func TestBuild_CustomOutput(t *testing.T) {
	linExe := findLinExecutable(t)

	tmpDir := t.TempDir()
	sourceFile := filepath.Join(tmpDir, "test.lin")
	customOutput := filepath.Join(tmpDir, "custom.lbc")
	err := common.WriteUTF8File(sourceFile, []byte("42"), 0644)
	require.NoError(t, err)

	// 执行 lin build --format lbc --output custom.lbc
	cmd := exec.Command(linExe, "build", "--format", "lbc", "--output", customOutput, sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "构建应该成功，输出: %s", string(output))

	// 验证输出文件在指定位置
	assertFileExists(t, customOutput, "输出文件应该在指定位置")

	// 验证字节码可以加载
	instructions, err := bytecode.LoadFromFile(customOutput)
	require.NoError(t, err)
	require.NotEmpty(t, instructions)
}

// TestBuild_ErrorCases 测试错误情况
func TestBuild_ErrorCases(t *testing.T) {
	linExe := findLinExecutable(t)

	t.Run("nonexistent_file", func(t *testing.T) {
		cmd := exec.Command(linExe, "build", "nonexistent.lin")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "不存在的文件应该导致错误")
		assert.Contains(t, string(output), "Error")
	})

	t.Run("invalid_format", func(t *testing.T) {
		tmpDir := t.TempDir()
		sourceFile := filepath.Join(tmpDir, "test.lin")
		err := common.WriteUTF8File(sourceFile, []byte("42"), 0644)
		require.NoError(t, err)

		cmd := exec.Command(linExe, "build", "--format", "invalid", sourceFile)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "无效格式应该导致错误")
		assert.Contains(t, string(output), "invalid format")
	})

	t.Run("missing_file_argument", func(t *testing.T) {
		cmd := exec.Command(linExe, "build")
		output, err := cmd.CombinedOutput()
		require.Error(t, err, "缺少文件参数应该导致错误")
		assert.Contains(t, string(output), "Usage")
	})
}
