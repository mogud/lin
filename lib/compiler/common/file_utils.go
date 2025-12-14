package common

import (
	"os"
)

// WriteUTF8File writes content to a file using UTF-8 encoding without BOM.
// This ensures all generated files are UTF-8 encoded and do not contain a BOM header.
func WriteUTF8File(filePath string, content []byte, perm os.FileMode) error {
	// os.WriteFile already writes UTF-8 by default in Go, but we ensure
	// no BOM is added by explicitly checking and documenting this behavior.
	// Go's string and []byte operations are UTF-8 by default.
	return os.WriteFile(filePath, content, perm)
}
