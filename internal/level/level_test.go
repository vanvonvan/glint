package level

import (
	"math/bits"
	"reflect"
	"strings"
	"testing"

	"github.com/vanvonvan/glint/internal/optics"
)

const every = `name: Every piece
hint: Just a test: with a colon
par: 2
.. ## pp r> g^
bv y< *m *c *w
|y |r m/ m\ M/
M\ s/ s\ S/ S\
`

func TestRoundTrip(t *testing.T) {
	l, err := Parse(every)
	if err != nil {
		t.Fatal(err)
	}
	if got := l.Format(); got != every {
		t.Errorf("got:\n%s\nwant:\n%s", got, every)
	}
	if p := l.Board.At(3, 0); p != (optics.Piece{Kind: optics.Emitter, Color: optics.Red, Dir: optics.Right}) {
		t.Errorf("r> = %+v", p)
	}
	if p := l.Board.At(2, 1); p != (optics.Piece{Kind: optics.Crystal, Color: optics.Magenta}) {
		t.Errorf("*m = %+v", p)
	}
	if p := l.Board.At(4, 3); p != (optics.Piece{Kind: optics.Splitter, Back: true, Fixed: true}) {
		t.Errorf("S\\ = %+v", p)
	}
}

func TestParseErrors(t *testing.T) {
	row := ".. .. ..\n"
	for name, c := range map[string]struct{ text, want string }{
		"empty":            {"", "between"},
		"too small":        {row + row, "between"},
		"too large":        {strings.Repeat(row, 13), "between"},
		"uneven rows":      {row + ".. ..\n" + row, "line 2"},
		"unknown piece":    {row + ".. ?? ..\n" + row, `unknown piece "??"`},
		"dark emitter":     {row + ".. .> ..\n" + row, "unknown piece"},
		"dark crystal":     {row + ".. *. ..\n" + row, "unknown piece"},
		"unknown mirror":   {row + ".. x/ ..\n" + row, "unknown piece"},
		"long piece":       {row + ".. m/m ..\n" + row, "unknown piece"},
		"par isn't number": {"par: two\n" + row + row + row, "par must be"},
		"par of zero":      {"par: 0\n" + row + row + row, "par must be"},
		"unknown setting":  {"size: 3\n" + row + row + row, "unknown setting"},
		"late setting":     {row + row + row + "par: 1\n", "after the board"},
	} {
		_, err := Parse(c.text)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v, want something with %q", name, err, c.want)
		}
	}
}

func board(t testing.TB, text string) *optics.Board {
	t.Helper()
	l, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return l.Board
}

func TestSolve(t *testing.T) {
	for _, c := range []struct {
		name, text string
		turns      []int
		ok         bool
	}{
		{"one turn", "r> .. m/\n.. .. ..\n.. .. *r\n", []int{2}, true},
		{"already solved", "r> .. m\\\n.. .. ..\n.. .. *r\n", []int{}, true},
		{"unreachable", "r> .. m/\n.. .. ##\n.. .. *r\n", nil, false},
		{"wrong colour", "g> .. m/\n.. .. ..\n.. .. *r\n", nil, false},
		{"bolted the wrong way", "r> .. M/\n.. .. ..\n.. .. *r\n", nil, false},
		{"no crystals", "r> .. m/\n.. .. ..\n.. .. ..\n", nil, false},
		{"ignores mirrors off the path", "r> .. m/\nm/ m/ ..\nm/ m/ *r\n", []int{2}, true},
	} {
		sol, ok := Solve(board(t, c.text), 0)
		if ok != c.ok || (ok && !reflect.DeepEqual(sol.Turns, c.turns)) {
			t.Errorf("%s: %v %v, want %v %v", c.name, sol.Turns, ok, c.turns, c.ok)
		}
	}
}

// bruteForce tries every position. It is slow but obviously right.
func bruteForce(b *optics.Board) (fewest int, ok bool) {
	cells := b.Turnables()
	fewest = len(cells) + 1
	for set := uint(0); set < 1<<len(cells); set++ {
		n := bits.OnesCount(set)
		if n >= fewest {
			continue
		}
		c := b.Clone()
		for i, cell := range cells {
			if set>>i&1 == 1 {
				c.Turn(cell)
			}
		}
		if c.Solved() {
			fewest, ok = n, true
		}
	}
	return fewest, ok
}

// randomBoard scatters pieces at random. About half of these can be solved.
func randomBoard(r *rng) *optics.Board {
	b := optics.NewBoard(5, 5)
	for i := 0; i < 9; i++ {
		kind := optics.Mirror
		if r.intn(3) == 0 {
			kind = optics.Splitter
		}
		b.Cells[r.intn(25)] = optics.Piece{Kind: kind, Back: r.intn(2) == 0}
	}
	b.Cells[r.intn(25)] = optics.Piece{Kind: optics.Prism}
	b.Cells[r.intn(25)] = optics.Piece{Kind: optics.Filter, Color: optics.Color(1 + r.intn(6))}
	b.Cells[r.intn(25)] = optics.Piece{Kind: optics.Emitter, Color: optics.Color(1 + r.intn(7)), Dir: optics.Dir(r.intn(4))}
	b.Cells[r.intn(25)] = optics.Piece{Kind: optics.Emitter, Color: optics.Color(1 + r.intn(7)), Dir: optics.Dir(r.intn(4))}
	target := b.Clone()
	for _, c := range target.Turnables() {
		if r.intn(2) == 0 {
			target.Turn(c)
		}
	}
	light := target.Trace()
	for n := 0; n < 40; n++ {
		i := r.intn(25)
		if b.Cells[i].Kind == optics.Empty && light[i].Received() != optics.Dark {
			b.Cells[i] = optics.Piece{Kind: optics.Crystal, Color: light[i].Received()}
			break
		}
	}
	return b
}

func TestSolveAgreesWithBruteForce(t *testing.T) {
	r := newRNG(7)
	solvable, unsolvable := 0, 0
	for n := 0; n < 600; n++ {
		b := randomBoard(r)
		want, wantOK := bruteForce(b)
		for _, limit := range []int{0, 1, 2} {
			sol, ok := Solve(b, limit)
			if ok != wantOK || (ok && len(sol.Turns) != want) {
				t.Fatalf("board %d, limit %d: %d turns (%v), want %d (%v)\n%s", n, limit,
					len(sol.Turns), ok, want, wantOK, (&Level{Board: b}).Format())
			}
			if ok {
				c := b.Clone()
				for _, cell := range sol.Turns {
					c.Turn(cell)
				}
				if !c.Solved() || sol.Paths < 1 {
					t.Fatalf("board %d: the solution doesn't solve it", n)
				}
			}
		}
		if wantOK {
			solvable++
		} else {
			unsolvable++
		}
	}
	if solvable < 100 || unsolvable < 10 {
		t.Errorf("the sample is lopsided: %d solvable, %d not", solvable, unsolvable)
	}
}

func TestSolveBoundedGivesUp(t *testing.T) {
	b := board(t, "r> .. m/\n.. .. ..\n.. .. *r\n")
	if _, _, done := solveBounded(b, 0, 1); done {
		t.Error("claims to have finished within one position")
	}
	if _, ok, done := solveBounded(b, 0, 1000); !ok || !done {
		t.Error("should finish within 1000 positions")
	}
}
