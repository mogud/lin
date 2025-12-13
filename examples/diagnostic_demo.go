package main

import (
	"github.com/mogud/lin/lib/compiler/diagnostic"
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
	source3.AddLine(diagnostic.LineStatusCodeModify, "func main() {")
	source3.AddLine(diagnostic.LineStatusCode, "    fmt.Println(\"Hello, World!\")")
	source3.AddLine(diagnostic.LineStatusCode, "}")

	helloWorldSource := diagnostic.NewMemorySource(1)
	helloWorldSource.AddLine(diagnostic.LineStatusCode, "Hello, World!")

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
				Location: source1.GetLocation(1, 7, 6),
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
			{
				Level:    diagnostic.LevelWarning,
				Location: source1.GetLocation(1, 5, 15),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.3"},
					},
					{
						Level: diagnostic.LevelHelp,
						Texts: []string{"Test Help Message -- 1.0.3"},
					},
				},
			},
			{
				Location: source1.GetLocation(10, 4, 4),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{
							"Text without level 1 -- 1.0.4",
							"Text without level 2 -- 1.0.4",
						},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source1.GetLocation(1, 9, 9),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{
							"Test Note Message 1 -- 1.0.5",
							"Test Note Message 2 -- 1.0.5",
							"Test Note Message 3 -- 1.0.5",
							"Test Note Message 4 -- 1.0.5",
						},
					},
					{
						Level: diagnostic.LevelHelp,
						Texts: []string{
							"Test Help Message 1 -- 1.0.5",
							"Test Help Message 2 -- 1.0.5",
						},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source1.GetLocation(1, 8, 20),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.6"},
					},
					{
						Level: diagnostic.LevelHelp,
						Texts: []string{"Test Help Message -- 1.0.6"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source1.GetLocation(2, 8, 20),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.7"},
					},
				},
			},
			{
				Level:    diagnostic.LevelNote,
				Location: source1.GetLocation(1, 6, 29),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.8"},
					},
					{
						Level: diagnostic.LevelHelp,
						Texts: []string{"Test Help Message -- 1.0.8"},
					},
				},
			},
			{
				Level:    diagnostic.LevelNote,
				Location: source1.GetLocation(3, 4, 76),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.9"},
					},
				},
			},
			{
				Level:    diagnostic.LevelNote,
				Location: source1.GetLocation(3, 6, 11),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.10"},
					},
				},
			},
			{
				Level:    diagnostic.LevelNote,
				Location: source1.GetLocation(4, 1, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.11"},
					},
				},
			},
			{
				Level:    diagnostic.LevelNote,
				Location: source1.GetLocation(4, 5, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.12"},
					},
				},
			},
			{
				Level:    diagnostic.LevelNote,
				Location: source1.GetLocation(4, 9, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Test Note Message -- 1.0.13"},
					},
				},
			},
		},
		Blocks: []*diagnostic.Block{
			{
				Message: &diagnostic.LevelMessage{
					Level: diagnostic.LevelHelp,
					Texts: []string{
						"Test Help Block Message 1 -- 1.1.0",
						"Test Help Block Message 2 -- 1.1.0",
					},
				},
			},
			{
				Source: helloWorldSource,
				Message: &diagnostic.LevelMessage{
					Level: diagnostic.LevelNote,
					Texts: []string{"Test Note Block Message -- 1.2.0"},
				},
				Hints: []*diagnostic.Hint{
					{
						Level:    diagnostic.LevelNote,
						Location: helloWorldSource.GetLocation(1, 8, 5),
						Messages: []*diagnostic.LevelMessage{
							{
								Level: diagnostic.LevelNote,
							},
						},
					},
				},
			},
		},
		Next: &diagnostic.Diagnostic{
			Source: source2,
			Text:   "invalid identifier",
			Hints: []*diagnostic.Hint{
				{
					Level:    diagnostic.LevelError,
					Location: source2.GetLocation(3, 1, 3),
				},
			},
			Blocks: []*diagnostic.Block{
				{
					Source: source3,
					Message: &diagnostic.LevelMessage{
						Level: diagnostic.LevelHelp,
						Texts: []string{"if you typed in a wrong word, here's the suggestion"},
					},
					Hints: []*diagnostic.Hint{
						{
							Location: source3.GetLocation(1, 1, 4),
							Messages: []*diagnostic.LevelMessage{
								{
									Texts: []string{"replace 'fuc' with 'func'"},
								},
							},
						},
						{
							Location: source3.GetLocation(1, 13, 36),
							Messages: []*diagnostic.LevelMessage{
								{
									Level: diagnostic.LevelNote,
									Texts: []string{"'main' function body range"},
								},
							},
						},
					},
				},
			},
		},
	}

	diag2 := &diagnostic.Diagnostic{
		Source: source2,
		Text:   "invalid identifier",
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source2.GetLocation(3, 1, 3),
			},
		},
		Blocks: []*diagnostic.Block{
			{
				Source: source3,
				Message: &diagnostic.LevelMessage{
					Level: diagnostic.LevelHelp,
					Texts: []string{"if you typed in a wrong word, here's the suggestion"},
				},
				Hints: []*diagnostic.Hint{
					{
						Location: source3.GetLocation(1, 1, 4),
						Messages: []*diagnostic.LevelMessage{
							{
								Texts: []string{"replace 'fuc' with 'func'"},
							},
						},
					},
					{
						Location: source3.GetLocation(1, 13, 36),
						Messages: []*diagnostic.LevelMessage{
							{
								Level: diagnostic.LevelNote,
								Texts: []string{"'main' function body range"},
							},
						},
					},
				},
			},
		},
	}

	renderDevice := diagnostic.NewRenderDevice()
	diag.Report(renderDevice)
	diag2.Report(renderDevice)
}
