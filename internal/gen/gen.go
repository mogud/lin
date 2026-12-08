package gen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"

	"lin/internal/sem"
)

// GeneratedFile is one synthetic .lin source file produced by a Source Generator.
type GeneratedFile struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

// Generator consumes a read-only SemanticModel and emits pure .lin source files.
type Generator interface {
	Name() string
	Generate(model *sem.SemanticModel) ([]GeneratedFile, error)
}

// DefaultGenerators returns the built-in Source Generators shipped with Lin.
func DefaultGenerators() []Generator {
	return []Generator{
		SerializeGenerator{},
	}
}

// Run executes all provided generators against model and collects generated files.
func Run(model *sem.SemanticModel, generators []Generator) ([]GeneratedFile, error) {
	var out []GeneratedFile
	for _, g := range generators {
		files, err := g.Generate(model)
		if err != nil {
			return nil, fmt.Errorf("generator %s 失败: %w", g.Name(), err)
		}
		out = append(out, files...)
	}
	return out, nil
}

// ExecGenerator invokes an external executable plugin using JSON over stdin/stdout.
type ExecGenerator struct {
	Command string
	Args    []string
}

func (e ExecGenerator) Name() string { return e.Command }

func (e ExecGenerator) Generate(model *sem.SemanticModel) ([]GeneratedFile, error) {
	input, err := json.Marshal(model)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(e.Command, e.Args...)
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("外部插件 %s 执行失败: %w\n%s", e.Command, err, stderr.String())
	}
	var files []GeneratedFile
	if err := json.Unmarshal(stdout.Bytes(), &files); err != nil {
		return nil, fmt.Errorf("解析外部插件 %s 输出失败: %w", e.Command, err)
	}
	return files, nil
}
