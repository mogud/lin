package sem

import (
	"lin/internal/ast"
	"lin/internal/pkgload"
)

// SemanticModel is the read-only, JSON-serializable declaration view passed to Source Generators.
type SemanticModel struct {
	Module  string        `json:"module"`
	Structs []StructModel `json:"structs"`
	Enums   []EnumModel   `json:"enums"`
	Funcs   []FuncModel   `json:"funcs"`
}

type AttrModel struct {
	Name string `json:"name"`
}

type FieldModel struct {
	Name  string      `json:"name"`
	Type  string      `json:"type"`
	Pub   bool        `json:"pub"`
	Attrs []AttrModel `json:"attrs,omitempty"`
}

type StructModel struct {
	Name   string       `json:"name"`
	Pub    bool         `json:"pub"`
	Attrs  []AttrModel  `json:"attrs,omitempty"`
	Fields []FieldModel `json:"fields"`
}

type VariantModel struct {
	Name   string   `json:"name"`
	Fields []string `json:"fields,omitempty"`
}

type EnumModel struct {
	Name     string         `json:"name"`
	Pub      bool           `json:"pub"`
	Attrs    []AttrModel    `json:"attrs,omitempty"`
	Variants []VariantModel `json:"variants"`
}

type ParamModel struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	IsVar bool   `json:"is_var,omitempty"`
}

type FuncModel struct {
	Name   string       `json:"name"`
	Pub    bool         `json:"pub"`
	Attrs  []AttrModel  `json:"attrs,omitempty"`
	Params []ParamModel `json:"params,omitempty"`
	Return string       `json:"return"`
}

// ExportDeclModel resolves declarations (without checking function bodies) so Source Generators
// can inspect types, fields, and @Attrs and emit new .lin source before full body typechecking.
func ExportDeclModel(root *pkgload.LoadedPackage) *SemanticModel {
	merged := &ast.File{}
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
	c := &checker{prog: prog}
	c.collectDecls()
	model := ExportModel(prog)
	model.Module = root.Name
	return model
}

// ExportModel projects a checked Program into a read-only SemanticModel.
func ExportModel(prog *Program) *SemanticModel {
	model := &SemanticModel{Module: "main"}
	for _, st := range prog.StructOrder {
		if st.Origin != nil || st.Decl == nil {
			continue
		}
		sm := StructModel{
			Name:  st.Name,
			Pub:   st.Decl.Pub,
			Attrs: exportAttrs(st.Decl.Attrs),
		}
		for i, f := range st.Fields {
			var fAttrs []AttrModel
			if i < len(st.Decl.Fields) {
				fAttrs = exportAttrs(st.Decl.Fields[i].Attrs)
			}
			sm.Fields = append(sm.Fields, FieldModel{
				Name:  f.Name,
				Type:  f.Type.String(),
				Pub:   f.Pub,
				Attrs: fAttrs,
			})
		}
		model.Structs = append(model.Structs, sm)
	}
	for _, en := range prog.EnumOrder {
		if en.Origin != nil || en.Decl == nil {
			continue
		}
		em := EnumModel{
			Name:  en.Name,
			Pub:   en.Decl.Pub,
			Attrs: exportAttrs(en.Decl.Attrs),
		}
		for _, v := range en.Variants {
			vm := VariantModel{Name: v.Name}
			for _, ft := range v.Fields {
				vm.Fields = append(vm.Fields, ft.String())
			}
			em.Variants = append(em.Variants, vm)
		}
		model.Enums = append(model.Enums, em)
	}
	for _, fn := range prog.FuncOrder {
		if fn.Receiver != nil || fn.Decl == nil {
			continue
		}
		fm := FuncModel{
			Name:   fn.Name,
			Pub:    fn.Decl.Pub,
			Attrs:  exportAttrs(fn.Decl.Attrs),
			Return: fn.Return.String(),
		}
		for _, p := range fn.Params {
			fm.Params = append(fm.Params, ParamModel{
				Name:  p.Name,
				Type:  p.Type.String(),
				IsVar: p.IsVar,
			})
		}
		model.Funcs = append(model.Funcs, fm)
	}
	return model
}

func exportAttrs(attrs []*ast.Attribute) []AttrModel {
	if len(attrs) == 0 {
		return nil
	}
	out := make([]AttrModel, len(attrs))
	for i, a := range attrs {
		out[i] = AttrModel{Name: a.Name}
	}
	return out
}
