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

func (ss Level) String() string {
	return levelToString[ss]
}

type LevelMessage struct {
	Level Level
	Texts []string
}

type Hint struct {
	Level    Level
	Start    *Location
	End      *Location
	Messages []*LevelMessage
}

type Block struct {
	Source  Source
	Message *LevelMessage
	Hints   []*Hint
}
