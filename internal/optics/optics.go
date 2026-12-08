// Package optics is the light engine: a grid of optical pieces and the rules
// for how coloured light travels through it. It knows nothing about drawing.
package optics

// Color is a set of light components. Mixing light is a bitwise OR, which is
// why red and green make yellow and all three make white.
type Color uint8

const (
	Red Color = 1 << iota
	Green
	Blue

	Dark    Color = 0
	Yellow        = Red | Green
	Magenta       = Red | Blue
	Cyan          = Green | Blue
	White         = Red | Green | Blue
)

var colorNames = [8]string{"dark", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}

func (c Color) String() string { return colorNames[c&White] }

// Dir is a direction of travel, numbered clockwise.
type Dir uint8

const (
	Up Dir = iota
	Right
	Down
	Left
)

// Delta returns the grid step for a direction. Y grows downwards.
func (d Dir) Delta() (dx, dy int) {
	switch d & 3 {
	case Up:
		return 0, -1
	case Right:
		return 1, 0
	case Down:
		return 0, 1
	default:
		return -1, 0
	}
}

func (d Dir) Opposite() Dir  { return (d + 2) & 3 }
func (d Dir) TurnLeft() Dir  { return (d + 3) & 3 }
func (d Dir) TurnRight() Dir { return (d + 1) & 3 }

// Kind is the type of piece standing on a cell.
type Kind uint8

const (
	Empty    Kind = iota
	Wall          // blocks light
	Emitter       // sends Color in direction Dir, and blocks light
	Mirror        // reflects on both faces
	Splitter      // reflects, and also lets the light straight through
	Filter        // lets only the components in Color through
	Prism         // red turns left, green goes straight on, blue turns right
	Crystal       // absorbs light, and wants exactly Color
)

// Piece is what stands on one cell. Which fields matter depends on Kind.
type Piece struct {
	Kind  Kind
	Color Color // Emitter, Filter, Crystal
	Dir   Dir   // Emitter
	Back  bool  // Mirror, Splitter: true leans like \, false like /
	Fixed bool  // Mirror, Splitter: bolted down, so the player can't turn it
}

// Turnable reports whether the player can turn the piece.
func (p Piece) Turnable() bool {
	return (p.Kind == Mirror || p.Kind == Splitter) && !p.Fixed
}

// Reflect returns where light travelling in d goes after hitting a mirror.
func Reflect(d Dir, back bool) Dir {
	if back { // \ swaps right with down, and left with up
		return 3 - d
	}
	return d ^ 1 // / swaps right with up, and left with down
}

// Board is a grid of pieces, stored row by row.
type Board struct {
	W, H  int
	Cells []Piece
}

func NewBoard(w, h int) *Board {
	return &Board{W: w, H: h, Cells: make([]Piece, w*h)}
}

func (b *Board) In(x, y int) bool      { return x >= 0 && y >= 0 && x < b.W && y < b.H }
func (b *Board) Index(x, y int) int    { return y*b.W + x }
func (b *Board) XY(i int) (x, y int)   { return i % b.W, i / b.W }
func (b *Board) At(x, y int) Piece     { return b.Cells[b.Index(x, y)] }
func (b *Board) Set(x, y int, p Piece) { b.Cells[b.Index(x, y)] = p }

func (b *Board) Clone() *Board {
	c := &Board{W: b.W, H: b.H, Cells: make([]Piece, len(b.Cells))}
	copy(c.Cells, b.Cells)
	return c
}

// Turn flips the piece on cell i, and reports whether it could be turned.
func (b *Board) Turn(i int) bool {
	if i < 0 || i >= len(b.Cells) || !b.Cells[i].Turnable() {
		return false
	}
	b.Cells[i].Back = !b.Cells[i].Back
	return true
}

// Turnables lists the cells the player can turn, in reading order.
func (b *Board) Turnables() []int {
	var out []int
	for i, p := range b.Cells {
		if p.Turnable() {
			out = append(out, i)
		}
	}
	return out
}

// Step moves one cell from i in direction d. ok is false off the board.
func (b *Board) Step(i int, d Dir) (next int, ok bool) {
	x, y := b.XY(i)
	dx, dy := d.Delta()
	if !b.In(x+dx, y+dy) {
		return 0, false
	}
	return b.Index(x+dx, y+dy), true
}

// Light is the light standing in one cell.
type Light struct {
	In  [4]Color // by direction of travel, arriving at the centre
	Out [4]Color // by direction of travel, leaving the centre
	// Dist is how many cells the first light travelled to get here. The
	// renderer uses it to let light run along its path.
	Dist int
}

// Received is the mix of everything arriving in the cell.
func (l Light) Received() Color { return l.In[0] | l.In[1] | l.In[2] | l.In[3] }

type ray struct {
	cell int
	dir  Dir
	col  Color
	dist int
}

// Scatter calls emit for each beam leaving piece p when light c arrives travelling
// in d. A beam can be Dark, which means nothing leaves that way.
func Scatter(p Piece, d Dir, c Color, emit func(Dir, Color)) {
	switch p.Kind {
	case Empty:
		emit(d, c)
	case Mirror:
		emit(Reflect(d, p.Back), c)
	case Splitter:
		emit(d, c)
		emit(Reflect(d, p.Back), c)
	case Filter:
		emit(d, c&p.Color)
	case Prism:
		emit(d.TurnLeft(), c&Red)
		emit(d, c&Green)
		emit(d.TurnRight(), c&Blue)
	}
}

// Trace follows the light from every emitter and returns the light in each
// cell. It always ends, even when splitters form a loop: a beam is followed
// only while it brings a component the cell hasn't seen in that direction.
func (b *Board) Trace() []Light {
	light := make([]Light, len(b.Cells))
	for i := range light {
		light[i].Dist = -1
	}
	var queue []ray
	leave := func(cell int, d Dir, c Color, dist int) {
		c &^= light[cell].Out[d]
		if c == Dark {
			return
		}
		light[cell].Out[d] |= c
		if next, ok := b.Step(cell, d); ok {
			queue = append(queue, ray{next, d, c, dist + 1})
		}
	}
	for i, p := range b.Cells {
		if p.Kind == Emitter {
			light[i].Dist = 0
			leave(i, p.Dir, p.Color, 0)
		}
	}
	for n := 0; n < len(queue); n++ {
		r := queue[n]
		l := &light[r.cell]
		c := r.col &^ l.In[r.dir]
		if c == Dark {
			continue
		}
		l.In[r.dir] |= c
		if l.Dist < 0 {
			l.Dist = r.dist
		}
		Scatter(b.Cells[r.cell], r.dir, c, func(d Dir, c Color) { leave(r.cell, d, c, r.dist) })
	}
	return light
}

// Solved reports whether every crystal receives exactly its colour. A board
// without crystals is never solved.
func (b *Board) Solved() bool { return b.SolvedBy(b.Trace()) }

// SolvedBy is Solved for light that has already been traced.
func (b *Board) SolvedBy(light []Light) bool {
	crystals := 0
	for i, p := range b.Cells {
		if p.Kind != Crystal {
			continue
		}
		crystals++
		if light[i].Received() != p.Color {
			return false
		}
	}
	return crystals > 0
}
