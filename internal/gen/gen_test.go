package gen

import (
	"encoding/json"
	"strings"
	"testing"

	"lin/internal/sem"
)

func TestSerializeGeneratorEmitsValidLinCode(t *testing.T) {
	model := &sem.SemanticModel{
		Package: "app",
		Structs: []sem.StructModel{
			{
				Name:  "Address",
				Pub:   true,
				Attrs: []sem.AttrModel{{Name: "Serialize"}},
				Fields: []sem.FieldModel{
					{Name: "city", Type: "String"},
				},
			},
			{
				Name:  "User",
				Pub:   true,
				Attrs: []sem.AttrModel{{Name: "Serialize"}},
				Fields: []sem.FieldModel{
					{Name: "name", Type: "String"},
					{Name: "age", Type: "I64"},
					{Name: "active", Type: "Bool"},
					{Name: "addr", Type: "Address"},
				},
			},
		},
	}

	// Verify model is cleanly JSON-serializable for external plugins.
	if _, err := json.Marshal(model); err != nil {
		t.Fatalf("json.Marshal(model) failed: %v", err)
	}

	files, err := Run(model, DefaultGenerators())
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if len(files) != 1 || files[0].Name != "app_serialize.gen.lin" {
		t.Fatalf("unexpected generated files: %#v", files)
	}
	src := files[0].Source
	for _, want := range []string{"impl User {", "pub func ToJson(self) -> String", "self.addr.ToJson()", "sb.Build()"} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated source missing %q:\n%s", want, src)
		}
	}
}
