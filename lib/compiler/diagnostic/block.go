package diagnostic

type Level uint8

const (
	LevelNone Level = iota
	LevelError
	LevelWarning
	LevelNote
	LevelHelp
)

var levelToString = map[Level]string{
	LevelNone:    "",
	LevelError:   "error",
	LevelWarning: "warning",
	LevelNote:    "note",
	LevelHelp:    "help",
}

// String implements the fmt.Stringer interface, converting a Level value to a string.
// This method is mainly used for logging, error handling, or other scenarios where a Level value needs to be displayed as a string.
// Parameters: none
// Returns: string type, representing the string representation of the Level type.
func (l Level) String() string {
	return levelToString[l]
}

type LevelMessage struct {
	Level Level
	Texts []string
}

type Block struct {
	Source  Source
	Message *LevelMessage
	Hints   []*Hint
}

// GetSource returns the source for this block, falling back to the provided default source if block's source is nil.
// This makes the fallback mechanism explicit and clear.
func (b *Block) GetSource(defaultSource Source) Source {
	if b.Source != nil {
		return b.Source
	}
	return defaultSource
}
