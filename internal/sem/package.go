package sem

import (
	"fmt"

	"lin/internal/ast"
	"lin/internal/diag"
	"lin/internal/pkgload"
)

// CheckPackage typechecks a multi-file package along with all its imported local packages,
// enforcing `pub` visibility across package boundaries and flattening into a single checked Program.
func CheckPackage(root *pkgload.LoadedPackage) (*Program, diag.List) {
	var allDiags diag.List
	merged := &ast.File{Package: root.Name}

	// 1. Collect all imported packages in deterministic order and verify `pub` access.
	// For M2, we check each imported package's declarations and expose its `pub` symbols
	// under `alias.<Name>` by rewriting/binding qualified references during Check.
	exports := map[string]*pkgExports{}
	visited := map[*pkgload.LoadedPackage]bool{}

	var collectDep func(alias string, p *pkgload.LoadedPackage)
	collectDep = func(alias string, p *pkgload.LoadedPackage) {
		if visited[p] {
			return
		}
		visited[p] = true
		exp := &pkgExports{
			Name:    p.Name,
			PubFunc: map[string]bool{},
			PubType: map[string]bool{},
			PubVar:  map[string]bool{},
			AllDecl: map[string]bool{},
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				switch decl := d.(type) {
				case *ast.ImportDecl:
					continue
				case *ast.FuncDecl:
					exp.AllDecl[decl.Name] = true
					if decl.Pub {
						exp.PubFunc[decl.Name] = true
					}
					clone := *decl
					clone.Name = qualName(alias, decl.Name)
					merged.Decls = append(merged.Decls, &clone)
				case *ast.ConstDecl:
					exp.AllDecl[decl.Name] = true
					if decl.Pub {
						exp.PubVar[decl.Name] = true
					}
					clone := *decl
					clone.Name = qualName(alias, decl.Name)
					merged.Decls = append(merged.Decls, &clone)
				case *ast.StructDecl:
					exp.AllDecl[decl.Name] = true
					if decl.Pub {
						exp.PubType[decl.Name] = true
					}
					clone := *decl
					clone.Name = qualName(alias, decl.Name)
					merged.Decls = append(merged.Decls, &clone)
				case *ast.EnumDecl:
					exp.AllDecl[decl.Name] = true
					if decl.Pub {
						exp.PubType[decl.Name] = true
					}
					clone := *decl
					clone.Name = qualName(alias, decl.Name)
					merged.Decls = append(merged.Decls, &clone)
				case *ast.TraitDecl:
					exp.AllDecl[decl.Name] = true
					if decl.Pub {
						exp.PubType[decl.Name] = true
					}
					clone := *decl
					clone.Name = qualName(alias, decl.Name)
					merged.Decls = append(merged.Decls, &clone)
				case *ast.ImplDecl:
					merged.Decls = append(merged.Decls, decl)
				}
			}
		}
		exports[alias] = exp
	}

	for alias, dep := range root.Imports {
		collectDep(alias, dep)
	}

	for _, f := range root.Files {
		for _, d := range f.Decls {
			if _, isImp := d.(*ast.ImportDecl); isImp {
				continue
			}
			merged.Decls = append(merged.Decls, d)
		}
	}

	prog := &Program{
		File:              merged,
		Structs:           map[string]*StructType{},
		InstStructs:       map[string]*StructType{},
		Enums:             map[string]*EnumType{},
		InstEnums:         map[string]*EnumType{},
		Traits:            map[string]*TraitType{},
		Funcs:             map[string]*FuncSig{},
		FuncInstMap:       map[string]*FuncInst{},
		Consts:            map[string]*Binding{},
		ExprTypes:         map[ast.Expr]Type{},
		IdentBindings:     map[*ast.IdentExpr]*Binding{},
		MethodCalls:       map[*ast.CallExpr]*FuncSig{},
		GenericCalls:      map[*ast.CallExpr]*FuncInst{},
		GenericTraitCalls: map[*ast.CallExpr]*DynCallInfo{},
		DynCalls:          map[*ast.CallExpr]*DynCallInfo{},
		DynBoxes:          map[ast.Expr]*TraitImpl{},
		Lambdas:           map[*ast.LambdaExpr]*LambdaInfo{},
		ClosureCalls:      map[*ast.CallExpr]*FuncType{},
		BuiltinCalls:      map[*ast.CallExpr]string{},
		RuntimeCalls:      map[*ast.CallExpr]*RuntimeCallInfo{},
		EnumVariants:      map[ast.Node]*EnumVariantRef{},
	}
	c := &checker{prog: prog, imports: exports}
	c.collectDecls()
	c.checkBodies()
	allDiags = append(allDiags, c.diags...)
	return prog, allDiags
}

type pkgExports struct {
	Name    string
	PubFunc map[string]bool
	PubType map[string]bool
	PubVar  map[string]bool
	AllDecl map[string]bool
}

func qualName(alias, name string) string {
	return fmt.Sprintf("__pkg_%s__%s", alias, name)
}
