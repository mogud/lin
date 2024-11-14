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

// Level.String 实现了 fmt.Stringer 接口，用于将 Level 类型的值转换为字符串。
// 这个方法主要用于日志记录、错误处理或其他需要将 Level 类型值以字符串形式展示的场景。
// 参数: 无
// 返回值: string 类型，表示 Level 类型的字符串表示。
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
