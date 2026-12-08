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
func LoadEntry(entryPath string) (*LoadedPackage, diag.List, error) {
	info, err := os.Stat(entryPath)
	if err != nil {
		return nil, nil, err
	}
	var rootDir string
	var rootFiles []string
	if info.IsDir() {
		rootDir = entryPath
		rootFiles, err = listLinFiles(rootDir)
		if err != nil {
			return nil, nil, err
		}
	} else {
		rootDir = filepath.Dir(entryPath)
		rootFiles = []string{entryPath}
	}

	loader := &pkgLoader{
		rootDir: rootDir,
		cache:   map[string]*LoadedPackage{},
	}
	pkg, err := loader.loadFiles("main", rootDir, rootFiles)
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
		if f.Package != "" {
			pkg.Name = f.Package
		}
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

	// Try directory `<rootDir>/<path>` first, then single file `<rootDir>/<path>.lin`.
	dirCand := filepath.Join(l.rootDir, rel)
	if st, err := os.Stat(dirCand); err == nil && st.IsDir() {
		files, err := listLinFiles(dirCand)
		if err != nil {
			return nil, err
		}
		if len(files) == 0 {
			return nil, fmt.Errorf("目录 %s 中没有 .lin 文件", dirCand)
		}
		pkg, err := l.loadFiles(imp.Path[len(imp.Path)-1], dirCand, files)
		if err == nil {
			l.cache[rel] = pkg
		}
		return pkg, err
	}

	fileCand := filepath.Join(l.rootDir, rel+".lin")
	if st, err := os.Stat(fileCand); err == nil && !st.IsDir() {
		pkg, err := l.loadFiles(imp.Path[len(imp.Path)-1], filepath.Dir(fileCand), []string{fileCand})
		if err == nil {
			l.cache[rel] = pkg
		}
		return pkg, err
	}

	return nil, fmt.Errorf("未找到本地包 %s", rel)
}

func listLinFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".lin") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out, nil
}
