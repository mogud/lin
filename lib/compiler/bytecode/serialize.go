package bytecode

import (
	"encoding/json"
	"fmt"
	"os"
)

// SaveToFile saves bytecode instructions to a file in JSON format.
// The file is written using UTF-8 encoding without BOM.
func SaveToFile(instructions []*Instruction, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filePath, err)
	}
	defer file.Close()

	// JSON encoder uses UTF-8 by default, no BOM is added
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(instructions)
}

// LoadFromFile loads bytecode instructions from a JSON file.
func LoadFromFile(filePath string) ([]*Instruction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	var instructions []*Instruction
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&instructions)
	if err != nil {
		return nil, fmt.Errorf("failed to decode bytecode: %w", err)
	}

	return instructions, nil
}
