package runtime

import _ "embed"

//go:embed csrc/lin_runtime.h
var HeaderC string

//go:embed csrc/lin_runtime.c
var SourceC string
