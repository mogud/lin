package pkgload

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"lin/internal/ast"
	"lin/internal/diag"
	"lin/internal/parser"
	"lin/internal/source"
)

// LoadedPackage represents one parsed package and its direct imports.
type LoadedPackage struct {
	Name    string
	Dir     string
	Files   []*ast.File
	Imports map[string]*LoadedPackage // alias -> dependency package
}

// LoadEntry loads a .lin file or directory and recursively loads local imports.
// When loading a directory, *_test.lin files are excluded by default.
func LoadEntry(entryPath string) (*LoadedPackage, diag.List, error) {
	return LoadEntryWithTests(entryPath, false)
}

// LoadEntryWithTests loads a .lin file or directory, optionally including *_test.lin files in the entry directory.
func LoadEntryWithTests(entryPath string, includeTests bool) (*LoadedPackage, diag.List, error) {
	info, err := os.Stat(entryPath)
	if err != nil {
		return nil, nil, err
	}
	var rootDir string
	var rootFiles []string
	if info.IsDir() {
		rootDir = entryPath
		rootFiles, err = listLinFiles(rootDir, includeTests)
		if err != nil {
			return nil, nil, err
		}
	} else {
		rootDir = filepath.Dir(entryPath)
		rootFiles = []string{entryPath}
	}

	defaultModName := "main"
	if info.IsDir() {
		base := filepath.Base(filepath.Clean(rootDir))
		if isValidModuleName(base) {
			defaultModName = base
		}
	}

	loader := &pkgLoader{
		rootDir: rootDir,
		cache:   map[string]*LoadedPackage{},
	}
	pkg, err := loader.loadFiles(defaultModName, rootDir, rootFiles)
	return pkg, loader.diags, err
}

type pkgLoader struct {
	rootDir string
	cache   map[string]*LoadedPackage
	diags   diag.List
}

func (l *pkgLoader) loadFiles(defaultName, dir string, paths []string) (*LoadedPackage, error) {
	pkg := &LoadedPackage{
		Name:    defaultName,
		Dir:     dir,
		Imports: map[string]*LoadedPackage{},
	}
	for _, p := range paths {
		sf, err := source.ReadFile(p)
		if err != nil {
			return nil, err
		}
		f, diags := parser.ParseFile(sf)
		l.diags = append(l.diags, diags...)
		pkg.Files = append(pkg.Files, f)
	}

	for _, f := range pkg.Files {
		for _, d := range f.Decls {
			imp, ok := d.(*ast.ImportDecl)
			if !ok {
				continue
			}
			alias := imp.Alias
			if alias == "" {
				alias = imp.Path[len(imp.Path)-1]
			}
			dep, err := l.loadImport(imp)
			if err != nil {
				l.diags.Errorf(imp.Span(), "PKG001", "无法加载导入包 %q: %v", strings.Join(imp.Path, "."), err)
				continue
			}
			pkg.Imports[alias] = dep
		}
	}
	return pkg, nil
}

func (l *pkgLoader) loadImport(imp *ast.ImportDecl) (*LoadedPackage, error) {
	rel := filepath.Join(imp.Path...)
	if cached, ok := l.cache[rel]; ok {
		return cached, nil
	}

	modName := imp.Path[len(imp.Path)-1]
	if !isValidModuleName(modName) {
		return nil, fmt.Errorf("无效模块名 %q（目录名须为合法标识符）", modName)
	}
	// Try directory `<rootDir>/<path>` first, then `<rootDir>/<path>.lin`, then workspace/LIN_STD_DIR `<path>` for `std.*`.
	roots := []string{l.rootDir}
	if len(imp.Path) > 0 && imp.Path[0] == "std" {
		if envStd := os.Getenv("LIN_STD_DIR"); envStd != "" {
			roots = append(roots, filepath.Dir(filepath.Clean(envStd)))
		}
		if wd, err := os.Getwd(); err == nil {
			roots = append(roots, wd)
		}
	}
	for _, base := range roots {
		dirCand := filepath.Join(base, rel)
		if st, err := os.Stat(dirCand); err == nil && st.IsDir() {
			files, err := listLinFiles(dirCand, false)
			if err != nil {
				return nil, err
			}
			if len(files) == 0 {
				return nil, fmt.Errorf("目录 %s 中没有 .lin 文件", dirCand)
			}
			pkg, err := l.loadFiles(modName, dirCand, files)
			if err == nil {
				l.cache[rel] = pkg
			}
			return pkg, err
		}

		fileCand := filepath.Join(base, rel+".lin")
		if st, err := os.Stat(fileCand); err == nil && !st.IsDir() {
			pkg, err := l.loadFiles(modName, filepath.Dir(fileCand), []string{fileCand})
			if err == nil {
				l.cache[rel] = pkg
			}
			return pkg, err
		}
	}

	return nil, fmt.Errorf("未找到本地包 %s", rel)
}

func listLinFiles(dir string, includeTests bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasSuffix(name, ".lin") {
			if !includeTests && strings.HasSuffix(name, "_test.lin") {
				continue
			}
			out = append(out, filepath.Join(dir, name))
		}
	}
	sort.Strings(out)
	return out, nil
}

func isValidModuleName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isLetter {
				return false
			}
		} else if !isLetter && !isDigit {
			return false
		}
	}
	return true
}
