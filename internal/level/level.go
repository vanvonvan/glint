// Package level reads, writes, solves and generates puzzles.
package level

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/vanvonvan/glint/internal/optics"
)

// Level is one puzzle in its starting position.
type Level struct {
	Name  string
	Hint  string // one line of teaching, shown under the board
	Par   int    // the fewest turns that solve it
	Board *optics.Board
}

// The text format has a header of "key: value" lines, then the board, one row
// per line, with two characters per cell:
//
//	..  empty        ##  wall          pp  prism
//	r>  emitter      *y  crystal       |c  filter      (colours rgbymcw)
//	m/  mirror       s/  splitter      (m\ and s\ lean the other way)
//	M/  mirror, bolted down            S/  splitter, bolted down
const (
	colorLetters = ".rgybmcw" // indexed by optics.Color
	dirLetters   = "^>v<"     // indexed by optics.Dir
)

const (
	minSize = 3
	maxSize = 12
)

func parsePiece(s string) (optics.Piece, error) {
	bad := fmt.Errorf("unknown piece %q", s)
	if len(s) != 2 {
		return optics.Piece{}, bad
	}
	switch s {
	case "..":
		return optics.Piece{}, nil
	case "##":
		return optics.Piece{Kind: optics.Wall}, nil
	case "pp":
		return optics.Piece{Kind: optics.Prism}, nil
	}
	if s[1] == '/' || s[1] == '\\' {
		p := optics.Piece{Kind: optics.Mirror, Back: s[1] == '\\'}
		switch s[0] {
		case 'm':
		case 'M':
			p.Fixed = true
		case 's':
			p.Kind = optics.Splitter
		case 'S':
			p.Kind, p.Fixed = optics.Splitter, true
		default:
			return optics.Piece{}, bad
		}
		return p, nil
	}
	if d := strings.IndexByte(dirLetters, s[1]); d >= 0 {
		if c := strings.IndexByte(colorLetters, s[0]); c > 0 {
			return optics.Piece{Kind: optics.Emitter, Color: optics.Color(c), Dir: optics.Dir(d)}, nil
		}
		return optics.Piece{}, bad
	}
	if c := strings.IndexByte(colorLetters, s[1]); c > 0 {
		switch s[0] {
		case '*':
			return optics.Piece{Kind: optics.Crystal, Color: optics.Color(c)}, nil
		case '|':
			return optics.Piece{Kind: optics.Filter, Color: optics.Color(c)}, nil
		}
	}
	return optics.Piece{}, bad
}

func formatPiece(p optics.Piece) string {
	lean := "/"
	if p.Back {
		lean = "\\"
	}
	switch p.Kind {
	case optics.Wall:
		return "##"
	case optics.Prism:
		return "pp"
	case optics.Emitter:
		return string([]byte{colorLetters[p.Color], dirLetters[p.Dir]})
	case optics.Crystal:
		return "*" + string(colorLetters[p.Color])
	case optics.Filter:
		return "|" + string(colorLetters[p.Color])
	case optics.Mirror:
		if p.Fixed {
			return "M" + lean
		}
		return "m" + lean
	case optics.Splitter:
		if p.Fixed {
			return "S" + lean
		}
		return "s" + lean
	}
	return ".."
}

// Parse reads one level.
func Parse(text string) (*Level, error) {
	l := &Level{}
	var rows [][]optics.Piece
	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if key, value, ok := strings.Cut(line, ": "); ok {
			if len(rows) > 0 {
				return nil, fmt.Errorf("line %d: %q comes after the board", n+1, key)
			}
			switch key {
			case "name":
				l.Name = value
			case "hint":
				l.Hint = value
			case "par":
				par, err := strconv.Atoi(value)
				if err != nil || par < 1 {
					return nil, fmt.Errorf("line %d: par must be a number above zero, not %q", n+1, value)
				}
				l.Par = par
			default:
				return nil, fmt.Errorf("line %d: unknown setting %q", n+1, key)
			}
			continue
		}
		var row []optics.Piece
		for _, f := range strings.Fields(line) {
			p, err := parsePiece(f)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", n+1, err)
			}
			row = append(row, p)
		}
		if len(rows) > 0 && len(row) != len(rows[0]) {
			return nil, fmt.Errorf("line %d: the row has %d cells, but the first has %d", n+1, len(row), len(rows[0]))
		}
		rows = append(rows, row)
	}
	if len(rows) < minSize || len(rows) > maxSize || len(rows[0]) < minSize || len(rows[0]) > maxSize {
		return nil, fmt.Errorf("the board must be between %d and %d cells each way", minSize, maxSize)
	}
	l.Board = optics.NewBoard(len(rows[0]), len(rows))
	for y, row := range rows {
		for x, p := range row {
			l.Board.Set(x, y, p)
		}
	}
	return l, nil
}

// Format writes a level so that Parse reads it back unchanged.
func (l *Level) Format() string {
	var s strings.Builder
	fmt.Fprintf(&s, "name: %s\n", l.Name)
	if l.Hint != "" {
		fmt.Fprintf(&s, "hint: %s\n", l.Hint)
	}
	if l.Par > 0 {
		fmt.Fprintf(&s, "par: %d\n", l.Par)
	}
	for y := 0; y < l.Board.H; y++ {
		for x := 0; x < l.Board.W; x++ {
			if x > 0 {
				s.WriteByte(' ')
			}
			s.WriteString(formatPiece(l.Board.At(x, y)))
		}
		s.WriteByte('\n')
	}
	return s.String()
}
