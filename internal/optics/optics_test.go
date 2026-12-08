package optics

import "testing"

func em(c Color, d Dir) Piece { return Piece{Kind: Emitter, Color: c, Dir: d} }

func TestColorMixing(t *testing.T) {
	for _, c := range []struct {
		got  Color
		want string
	}{
		{Dark, "dark"}, {Red, "red"}, {Green, "green"}, {Blue, "blue"},
		{Red | Green, "yellow"}, {Red | Blue, "magenta"}, {Green | Blue, "cyan"},
		{Red | Green | Blue, "white"},
	} {
		if c.got.String() != c.want {
			t.Errorf("%d = %s, want %s", c.got, c.got, c.want)
		}
	}
}

func TestDirections(t *testing.T) {
	for d := Up; d <= Left; d++ {
		if d.TurnLeft().TurnRight() != d || d.Opposite().Opposite() != d || d.TurnRight().TurnRight() != d.Opposite() {
			t.Errorf("turning from %d is inconsistent", d)
		}
		dx, dy := d.Delta()
		ox, oy := d.Opposite().Delta()
		if dx+ox != 0 || dy+oy != 0 {
			t.Errorf("opposite of %d doesn't cancel it", d)
		}
	}
}

func TestReflect(t *testing.T) {
	for _, c := range []struct {
		in, slash, back Dir
	}{{Right, Up, Down}, {Left, Down, Up}, {Up, Right, Left}, {Down, Left, Right}} {
		if got := Reflect(c.in, false); got != c.slash {
			t.Errorf("/ sends %d to %d, want %d", c.in, got, c.slash)
		}
		if got := Reflect(c.in, true); got != c.back {
			t.Errorf("\\ sends %d to %d, want %d", c.in, got, c.back)
		}
	}
}

// Light reversed along its path must come back the way it came.
func TestReflectIsReversible(t *testing.T) {
	for d := Up; d <= Left; d++ {
		for _, back := range []bool{false, true} {
			if Reflect(Reflect(d, back).Opposite(), back) != d.Opposite() {
				t.Errorf("mirror back=%v is not reversible for %d", back, d)
			}
		}
	}
}

func TestStraightBeamLeavesTheBoard(t *testing.T) {
	b := NewBoard(4, 1)
	b.Set(0, 0, em(Green, Right))
	l := b.Trace()
	for x := 1; x < 4; x++ {
		if l[x].In[Right] != Green || l[x].Out[Right] != Green || l[x].Dist != x {
			t.Errorf("cell %d: %+v", x, l[x])
		}
	}
}

func TestBlockers(t *testing.T) {
	for _, p := range []Piece{{Kind: Wall}, em(Red, Up), {Kind: Crystal, Color: Green}} {
		b := NewBoard(4, 1)
		b.Set(0, 0, em(Green, Right))
		b.Set(2, 0, p)
		l := b.Trace()
		if l[2].In[Right] != Green {
			t.Errorf("kind %d: light doesn't arrive", p.Kind)
		}
		if l[3].Received() != Dark || l[3].Dist != -1 {
			t.Errorf("kind %d: light passes through", p.Kind)
		}
	}
}

// scatter sends light rightwards into p at the centre of a 3x3 board.
func scatter(c Color, p Piece) (up, right, down Color) {
	b := NewBoard(3, 3)
	b.Set(0, 1, em(c, Right))
	b.Set(1, 1, p)
	l := b.Trace()
	return l[b.Index(1, 0)].In[Up], l[b.Index(2, 1)].In[Right], l[b.Index(1, 2)].In[Down]
}

func TestPieces(t *testing.T) {
	for _, c := range []struct {
		name            string
		in              Color
		p               Piece
		up, right, down Color
	}{
		{"mirror /", Cyan, Piece{Kind: Mirror}, Cyan, Dark, Dark},
		{"mirror \\", Cyan, Piece{Kind: Mirror, Back: true}, Dark, Dark, Cyan},
		{"splitter /", Red, Piece{Kind: Splitter}, Red, Red, Dark},
		{"splitter \\", Red, Piece{Kind: Splitter, Back: true}, Dark, Red, Red},
		{"filter passes its part", White, Piece{Kind: Filter, Color: Yellow}, Dark, Yellow, Dark},
		{"filter blocks the rest", Blue, Piece{Kind: Filter, Color: Yellow}, Dark, Dark, Dark},
		{"prism splits white", White, Piece{Kind: Prism}, Red, Green, Blue},
		{"prism turns magenta", Magenta, Piece{Kind: Prism}, Red, Dark, Blue},
	} {
		up, right, down := scatter(c.in, c.p)
		if up != c.up || right != c.right || down != c.down {
			t.Errorf("%s: got %s/%s/%s, want %s/%s/%s", c.name, up, right, down, c.up, c.right, c.down)
		}
	}
}

func TestBeamsCrossWithoutMixing(t *testing.T) {
	b := NewBoard(3, 3)
	b.Set(0, 1, em(Red, Right))
	b.Set(1, 0, em(Blue, Down))
	l := b.Trace()
	if l[b.Index(2, 1)].Received() != Red || l[b.Index(1, 2)].Received() != Blue {
		t.Error("crossing beams changed colour")
	}
}

func TestCrystalNeedsExactColour(t *testing.T) {
	board := func(want Color, emitters ...Color) *Board {
		b := NewBoard(3, 3)
		b.Set(1, 1, Piece{Kind: Crystal, Color: want})
		at := []struct {
			x, y int
			d    Dir
		}{{0, 1, Right}, {1, 0, Down}, {2, 1, Left}}
		for i, c := range emitters {
			b.Set(at[i].x, at[i].y, em(c, at[i].d))
		}
		return b
	}
	for _, c := range []struct {
		name string
		b    *Board
		want bool
	}{
		{"exact", board(Red, Red), true},
		{"mixed from two sides", board(Yellow, Red, Green), true},
		{"white from three sides", board(White, Red, Green, Blue), true},
		{"no light", board(Red), false},
		{"wrong colour", board(Red, Blue), false},
		{"one component missing", board(Yellow, Red), false},
		{"one component too many", board(Red, Red, Green), false},
		{"no crystals at all", NewBoard(3, 3), false},
	} {
		if c.b.Solved() != c.want {
			t.Errorf("%s: solved = %v", c.name, !c.want)
		}
	}
}

func TestLoopsEnd(t *testing.T) {
	// A splitter feeds a ring of mirrors that sends the light back into it.
	b := NewBoard(4, 3)
	b.Set(0, 0, em(White, Right))
	b.Set(1, 0, Piece{Kind: Splitter, Back: true})
	b.Set(2, 0, Piece{Kind: Mirror, Back: true})
	b.Set(2, 2, Piece{Kind: Mirror})
	b.Set(1, 2, Piece{Kind: Mirror, Back: true})
	l := b.Trace()
	if l[b.Index(1, 1)].In[Up] != White || l[b.Index(1, 1)].In[Down] != White {
		t.Error("light should run round the ring both ways")
	}
}

func TestTurn(t *testing.T) {
	b := NewBoard(5, 1)
	b.Cells = []Piece{{Kind: Mirror}, {Kind: Splitter}, {Kind: Mirror, Fixed: true}, {Kind: Prism}, {}}
	for i, want := range []bool{true, true, false, false, false} {
		if got := b.Turn(i); got != want {
			t.Errorf("Turn(%d) = %v", i, got)
		}
		if b.Cells[i].Back != want {
			t.Errorf("cell %d: Back = %v", i, !want)
		}
	}
	if b.Turn(-1) || b.Turn(5) {
		t.Error("turned a cell off the board")
	}
	if n := b.Turnables(); len(n) != 2 || n[0] != 0 || n[1] != 1 {
		t.Errorf("Turnables = %v", n)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	b := NewBoard(1, 1)
	b.Set(0, 0, Piece{Kind: Mirror})
	b.Clone().Turn(0)
	if b.At(0, 0).Back {
		t.Error("turning a clone changed the original")
	}
}
