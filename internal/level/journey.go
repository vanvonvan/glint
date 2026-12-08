package level

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed journey.txt
var journeyText string

// Chapter is a run of journey levels that teaches one idea.
type Chapter struct {
	Name, About string
	Levels      []*Level
}

// Journey returns the built-in chapters.
func Journey() []Chapter {
	chapters, err := parseJourney(journeyText)
	if err != nil {
		panic("the built-in levels are broken: " + err.Error()) // the tests rule this out
	}
	return chapters
}

// parseJourney reads chapters that start with "== name | about". Levels are
// separated by blank lines, and lines starting with "# " are comments.
func parseJourney(text string) ([]Chapter, error) {
	var chapters []Chapter
	for _, block := range strings.Split(text, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" || strings.HasPrefix(block, "# ") {
			continue
		}
		if title, ok := strings.CutPrefix(block, "== "); ok {
			name, about, _ := strings.Cut(title, " | ")
			chapters = append(chapters, Chapter{Name: name, About: about})
			continue
		}
		if len(chapters) == 0 {
			return nil, fmt.Errorf("a level comes before the first chapter")
		}
		l, err := Parse(block)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.name(), err)
		}
		ch := &chapters[len(chapters)-1]
		ch.Levels = append(ch.Levels, l)
	}
	return chapters, nil
}

func (l *Level) name() string {
	if l == nil || l.Name == "" {
		return "a level"
	}
	return l.Name
}
