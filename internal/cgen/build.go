package cgen

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"lin/internal/ir"
	"lin/internal/runtime"
)

// Build emits C17 code and compiles it with the system C compiler to outputPath.
func Build(prog *ir.Program, outputPath string) error {
	cc, extraArgs, err := findCCompiler()
	if err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "lin-build-*")
	if err != nil {
		return fmt.Errorf("创建临时构建目录失败: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := os.WriteFile(filepath.Join(tmpDir, "lin_runtime.h"), []byte(runtime.HeaderC), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "lin_runtime.c"), []byte(runtime.SourceC), 0o644); err != nil {
		return err
	}
	mainC := Emit(prog)
	if err := os.WriteFile(filepath.Join(tmpDir, "main.c"), []byte(mainC), 0o644); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}

	args := append([]string{}, extraArgs...)
	args = append(args,
		"-std=c17",
		"-O1",
		filepath.Join(tmpDir, "main.c"),
		filepath.Join(tmpDir, "lin_runtime.c"),
		"-I", tmpDir,
		"-o", outputPath,
	)
	if goruntime.GOOS != "windows" {
		args = append(args, "-pthread")
	}

	cmd := exec.Command(cc, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("C 编译器执行失败 (%s): %w\n%s\n--- 生成的 C 代码 ---\n%s", cc, err, out.String(), mainC)
	}
	return nil
}

// Run compiles prog to a temporary executable, runs it, and returns stdout + exit code.
func Run(prog *ir.Program) (string, int, error) {
	tmpDir, err := os.MkdirTemp("", "lin-run-*")
	if err != nil {
		return "", -1, err
	}
	defer os.RemoveAll(tmpDir)

	exe := filepath.Join(tmpDir, "prog")
	if goruntime.GOOS == "windows" {
		exe += ".exe"
	}
	if err := Build(prog, exe); err != nil {
		return "", -1, err
	}

	cmd := exec.Command(exe)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	outStr := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return outStr, exitErr.ExitCode(), nil
		}
		return outStr, -1, fmt.Errorf("运行生成程序失败: %w\n%s", err, stderr.String())
	}
	return outStr, 0, nil
}

func findCCompiler() (string, []string, error) {
	if env := os.Getenv("LIN_CC"); env != "" {
		return env, nil, nil
	}
	for _, name := range []string{"gcc", "clang", "cc"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil, nil
		}
	}
	if p, err := exec.LookPath("zig"); err == nil {
		return p, []string{"cc"}, nil
	}
	return "", nil, fmt.Errorf("未找到可用的 C17 编译器（尝试了 gcc / clang / cc / zig cc，可设置 LIN_CC）")
}
