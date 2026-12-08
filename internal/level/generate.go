package level

import (
	"fmt"
	"time"

	"github.com/vanvonvan/glint/internal/optics"
)

// Recipe says what a generated puzzle is made of.
type Recipe struct {
	Size             int // cells each way
	Emitters         int
	White            bool // allow mixed and white emitters, not just red, green, blue
	Mirrors          int  // on the light's path
	Splitters        int
	Filters          int
	Prisms           int
	Crystals         int // at least this many
	Mixed            int // at least this many crystals that need a mixed colour
	Decoys           int // extra mirrors off the path
	Walls            int
	Bolted           int // pieces on the path that can't be turned
	MinPar, MaxPar   int
	MaxPaths         int // how many different solutions are acceptable
	MinWork, MaxWork int // how hard the solver has to think; see Solution.Work
}

// Difficulty is one of the endless mode's settings.
type Difficulty int

const (
	Gentle Difficulty = iota
	Tricky
	Fiendish
)

func (d Difficulty) String() string { return [...]string{"Gentle", "Tricky", "Fiendish"}[d] }

var recipes = [...]Recipe{
	Gentle: {Size: 6, Emitters: 2, Mirrors: 5, Splitters: 1, Crystals: 2, Mixed: 1, Decoys: 2,
		Walls: 2, MinPar: 3, MaxPar: 5, MaxPaths: 3, MinWork: 12, MaxWork: 4000},
	Tricky: {Size: 7, Emitters: 3, White: true, Mirrors: 7, Splitters: 2, Filters: 1, Prisms: 1, Crystals: 3,
		Mixed: 1, Decoys: 2, Walls: 3, Bolted: 1, MinPar: 5, MaxPar: 8, MaxPaths: 3, MinWork: 50, MaxWork: 20000},
	Fiendish: {Size: 8, Emitters: 3, White: true, Mirrors: 9, Splitters: 3, Filters: 1, Prisms: 1, Crystals: 4,
		Mixed: 2, Decoys: 3, Walls: 4, Bolted: 1, MinPar: 7, MaxPar: 11, MaxPaths: 2, MinWork: 150, MaxWork: 40000},
}

// Endless makes puzzle number n of a difficulty. The same n gives the same
// puzzle everywhere.
func Endless(d Difficulty, n int) *Level {
	l := Generate(recipes[d], uint64(d+1)<<56|uint64(n))
	l.Name = fmt.Sprintf("%s %d", d, n)
	return l
}

// DailyDifficulty returns how hard the puzzle of a date is. The week grows
// harder from Monday to Sunday.
func DailyDifficulty(date time.Time) Difficulty {
	switch date.Weekday() {
	case time.Wednesday, time.Thursday, time.Friday:
		return Tricky
	case time.Saturday, time.Sunday:
		return Fiendish
	}
	return Gentle
}

// Daily makes the puzzle for a date, the same one for everybody.
func Daily(date time.Time) *Level {
	y, m, d := date.Date()
	l := Generate(recipes[DailyDifficulty(date)], uint64(0xda)<<56|uint64(y*10000+int(m)*100+d))
	l.Name = date.Format("Monday 2 January")
	return l
}

// Generate makes a puzzle from a recipe. It works backwards: build a lit board,
// put crystals where light already falls, then turn the mirrors away. The
// solver then checks that what's left is a good puzzle, or it tries again.
func Generate(r Recipe, seed uint64) *Level {
	rnd := newRNG(seed)
	built := 0
	for try := 0; ; try++ {
		// A recipe that asks too much is relaxed bit by bit, so this always ends.
		relax := built/2500 + try/200000
		solved := attempt(r, rnd)
		if solved == nil {
			continue
		}
		built++
		// The routes to a solution don't depend on how the mirrors start out,
		// so check those once and then look for a good starting position.
		sol, _, done := solveBounded(solved, r.MaxPaths+relax+1, r.MaxWork)
		if !done || sol.Paths > r.MaxPaths+relax {
			continue
		}
		for n := 0; n < 12; n++ {
			b := scramble(solved, r, rnd)
			if b == nil {
				continue
			}
			sol, ok, done := solveBounded(b, 0, r.MaxWork)
			par := len(sol.Turns)
			if ok && done && sol.Work >= r.MinWork>>relax && par >= max(1, r.MinPar-relax) && par <= r.MaxPar+relax {
				return &Level{Par: par, Board: b}
			}
		}
	}
}

// scramble turns mirrors away from the solution. It returns nil when too many
// crystals are still right, because that gives away part of the answer.
func scramble(solved *optics.Board, r Recipe, rnd *rng) *optics.Board {
	b := solved.Clone()
	for _, i := range b.Turnables() {
		if rnd.intn(5) < 3 {
			b.Turn(i)
		}
	}
	light := b.Trace()
	right := 0
	for i, p := range b.Cells {
		if p.Kind == optics.Crystal && light[i].Received() == p.Color {
			right++
		}
	}
	if right*3 > r.Crystals {
		return nil
	}
	return b
}

// attempt builds one solved board, or returns nil.
func attempt(r Recipe, rnd *rng) *optics.Board {
	b := optics.NewBoard(r.Size, r.Size)
	placeEmitters(b, r, rnd)

	// Put each piece into a beam, so that all of them matter.
	var kit []optics.Piece
	add := func(n int, make func() optics.Piece) {
		for ; n > 0; n-- {
			kit = append(kit, make())
		}
	}
	add(r.Mirrors, func() optics.Piece { return optics.Piece{Kind: optics.Mirror, Back: rnd.intn(2) == 0} })
	add(r.Splitters, func() optics.Piece { return optics.Piece{Kind: optics.Splitter, Back: rnd.intn(2) == 0} })
	add(r.Filters, func() optics.Piece { return optics.Piece{Kind: optics.Filter, Color: 1 << rnd.intn(3)} })
	add(r.Prisms, func() optics.Piece { return optics.Piece{Kind: optics.Prism} })
	shuffle(kit, rnd)
	for i := 0; i < r.Bolted; i++ {
		for j := range kit {
			if kit[j].Turnable() {
				kit[j].Fixed = true
				break
			}
		}
	}
	shuffle(kit, rnd)
	for _, p := range kit {
		if !placeInBeam(b, p, rnd) {
			return nil
		}
	}
	if !placeCrystals(b, r, rnd) || !allUseful(b) {
		return nil
	}

	light := b.Trace()
	var dark []int
	for i, p := range b.Cells {
		if p.Kind == optics.Empty && light[i].Received() == optics.Dark {
			dark = append(dark, i)
		}
	}
	shuffle(dark, rnd)
	if len(dark) < r.Decoys+r.Walls {
		return nil
	}
	for _, i := range dark[:r.Decoys] {
		b.Cells[i] = optics.Piece{Kind: optics.Mirror, Back: rnd.intn(2) == 0}
	}
	for _, i := range dark[r.Decoys : r.Decoys+r.Walls] {
		b.Cells[i] = optics.Piece{Kind: optics.Wall}
	}
	return b
}

// placeEmitters stands lamps on the edge of the board, shining inwards.
func placeEmitters(b *optics.Board, r Recipe, rnd *rng) {
	first := rnd.intn(3)
	for n := 0; n < r.Emitters; {
		side, at := optics.Dir(rnd.intn(4)), rnd.between(0, r.Size-1)
		x, y := at, 0
		switch side {
		case optics.Right:
			x, y = r.Size-1, at
		case optics.Down:
			y = r.Size - 1
		case optics.Left:
			x, y = 0, at
		}
		if b.At(x, y).Kind != optics.Empty {
			continue
		}
		c := optics.Color(1 << ((first + n) % 3))
		if r.White && n == 0 {
			c = optics.White
		}
		b.Set(x, y, optics.Piece{Kind: optics.Emitter, Color: c, Dir: side.Opposite()})
		n++
	}
}

// placeInBeam puts p on a lit, empty cell where it does something.
func placeInBeam(b *optics.Board, p optics.Piece, rnd *rng) bool {
	light := b.Trace()
	var spots []int
	for i, q := range b.Cells {
		if q.Kind != optics.Empty {
			continue
		}
		c := light[i].Received()
		switch {
		case c == optics.Dark:
		case p.Kind == optics.Prism && (c == optics.Green || c&(c-1) == 0 && rnd.intn(4) > 0):
			// A prism is at its best splitting a mixed beam.
		case p.Kind == optics.Filter && (c&p.Color == 0 || c&^p.Color == 0):
			// This filter would block everything, or nothing.
		default:
			spots = append(spots, i)
		}
	}
	if len(spots) == 0 {
		return false
	}
	b.Cells[spots[rnd.intn(len(spots))]] = p
	return true
}

// placeCrystals puts crystals on lit cells, preferring places where beams meet.
func placeCrystals(b *optics.Board, r Recipe, rnd *rng) bool {
	var placed []int
	for n := 0; n < r.Crystals; n++ {
		light := b.Trace()
		var meet, single []int
		for i, p := range b.Cells {
			if p.Kind != optics.Empty {
				continue
			}
			beams := 0
			for d := range light[i].In {
				if c := light[i].In[d]; c != optics.Dark {
					beams++
				}
			}
			// Keep crystals away from lamps, where they'd be trivial to light.
			if c := light[i].Received(); beams > 1 && c&(c-1) != 0 {
				meet = append(meet, i)
			} else if beams > 0 && light[i].Dist > 3 {
				single = append(single, i)
			}
		}
		from := single
		if len(meet) > 0 && (n < r.Mixed || len(single) == 0) {
			from = meet
		}
		if len(from) == 0 {
			return false
		}
		i := from[rnd.intn(len(from))]
		b.Cells[i] = optics.Piece{Kind: optics.Crystal, Color: optics.White}
		placed = append(placed, i)
	}
	// Each crystal blocks light, so settle the colours once all are in place.
	light := b.Trace()
	mixed := 0
	for _, i := range placed {
		c := light[i].Received()
		if c == optics.Dark {
			return false
		}
		if c&(c-1) != 0 {
			mixed++
		}
		b.Cells[i].Color = c
	}
	return mixed >= r.Mixed
}

// allUseful reports whether light reaches every optical piece and every lamp
// helps to light a crystal.
func allUseful(b *optics.Board) bool {
	light := b.Trace()
	for i, p := range b.Cells {
		switch p.Kind {
		case optics.Mirror, optics.Splitter, optics.Filter, optics.Prism:
			if light[i].Received() == optics.Dark {
				return false
			}
		case optics.Emitter:
			b.Cells[i].Kind = optics.Wall
			needed := !b.Solved()
			b.Cells[i].Kind = optics.Emitter
			if !needed {
				return false
			}
		}
	}
	return true
}

func shuffle[T any](s []T, rnd *rng) {
	for i := len(s) - 1; i > 0; i-- {
		j := rnd.intn(i + 1)
		s[i], s[j] = s[j], s[i]
	}
}
