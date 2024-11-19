package main

import (
	"lin/lib/compiler/diagnostic"
)

func main() {
	source1 := diagnostic.NewMemorySource(20)
	source1.AddLine(diagnostic.LineStatusCode, "012345678")
	source1.AddLine(diagnostic.LineStatusCodeModify, "012345678")
	source1.AddLine(diagnostic.LineStatusCode, "012345678")
	source1.AddLine(diagnostic.LineStatusCode, "012345678")
	source1.AddLine(diagnostic.LineStatusCodeAdd, "012345678")
	source1.AddLine(diagnostic.LineStatusCode, "012345678")
	source1.AddLine(diagnostic.LineStatusCode, "012345678")
	source1.AddLine(diagnostic.LineStatusCode, "012345678")
	source1.AddLine(diagnostic.LineStatusCode, "012345678")
	source1.AddLine(diagnostic.LineStatusCode, "012345678")

	source2 := diagnostic.NewMemorySource(10)
	source2.AddLine(diagnostic.LineStatusCodeModify, "package main")
	source2.AddLine(diagnostic.LineStatusCode, "")
	source2.AddLine(diagnostic.LineStatusCode, "fuc main() {")
	source2.AddLine(diagnostic.LineStatusCode, "    fmt.Println(\"Hello, World!\")")
	source2.AddLine(diagnostic.LineStatusCode, "}")

	source3 := diagnostic.NewMemorySource(10)
	source3.AddLine(diagnostic.LineStatusCodeModify, "fuc main() {")
	source3.AddLine(diagnostic.LineStatusCode, "    fmt.Println(\"Hello, World!\")")
	source3.AddLine(diagnostic.LineStatusCode, "}")

	diag := &diagnostic.Diagnostic{
		Source:    source1,
		CodeIndex: 9527,
		Text:      "Test Diagnostic Text -- 1.0.0",
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source1.GetLocation(1, 2, 3),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Test Error Message -- 1.0.1"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source1.GetLocation(1, 7, 5),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.2"},
					},
					{
						Level: diagnostic.LevelHelp,
						Texts: []string{"Test Help Message -- 1.0.2"},
					},
				},
			},
			//{
			//	Level:    diagnostic.LevelWarning,
			//	Location: source1.GetLocation(1, 5, 14),
			//	Messages: []*diagnostic.LevelMessage{
			//		{
			//			Level: diagnostic.LevelNote,
			//			Texts: []string{"Test Note Message -- 1.0.3"},
			//		},
			//		{
			//			Level: diagnostic.LevelHelp,
			//			Texts: []string{"Test Help Message -- 1.0.3"},
			//		},
			//	},
			//},
		},
	}
	renderDevice := diagnostic.NewRenderDevice()
	diag.Report(renderDevice)
}
