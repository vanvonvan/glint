package play

import (
	"testing"
	"time"

	"github.com/vanvonvan/glint/internal/level"
)

func lev(t *testing.T) *level.Level {
	t.Helper()
	l, err := level.Parse("name: Test\npar: 1\nr> .. m/ ..\n.. .. .. m/\n.. .. m\\ *r\n.. m/ .. ..\n")
	if err != nil {
		t.Fatal(err)
	}
	if sol, ok := level.Solve(l.Board, 0); !ok || len(sol.Turns) != 1 {
		t.Fatalf("the test level changed: %v %v", sol, ok)
	}
	return l
}

const (
	answer = 2  // the mirror that solves it
	decoy  = 13 // a mirror no light reaches
)

func turn(t *testing.T, s *Session, cells ...int) {
	t.Helper()
	for _, c := range cells {
		if !s.Turn(c) {
			t.Fatalf("couldn't turn %d", c)
		}
	}
}

func TestWinAtPar(t *testing.T) {
	s := New(lev(t))
	if s.Won() || s.Stars() != 0 || s.Moves() != 0 || s.CanUndo() {
		t.Fatal("a new game isn't fresh")
	}
	if lit, all := s.Crystals(); lit != 0 || all != 1 {
		t.Errorf("crystals = %d of %d", lit, all)
	}
	turn(t, s, answer)
	if !s.Won() || s.Stars() != 3 || s.Moves() != 1 {
		t.Errorf("won %v, %d stars, %d moves", s.Won(), s.Stars(), s.Moves())
	}
	if lit, _ := s.Crystals(); lit != 1 {
		t.Error("the crystal isn't lit")
	}
}

func TestNothingMovesAfterWinning(t *testing.T) {
	s := New(lev(t))
	turn(t, s, answer)
	if s.Turn(decoy) {
		t.Error("turned a mirror after winning")
	}
	if _, ok := s.Undo(); ok {
		t.Error("undid the winning turn")
	}
	if _, ok := s.Hint(); ok || s.Hints != 0 {
		t.Error("gave a hint after winning")
	}
}

func TestStars(t *testing.T) {
	for _, c := range []struct{ wasted, hints, want int }{
		{0, 0, 3}, {0, 1, 2}, {2, 0, 2}, {3, 0, 2}, {4, 0, 1}, {4, 2, 1},
	} {
		s := New(lev(t))
		for i := 0; i < c.wasted; i++ {
			turn(t, s, decoy)
		}
		for i := 0; i < c.hints; i++ {
			s.Hint()
		}
		turn(t, s, answer)
		if s.Stars() != c.want {
			t.Errorf("%d wasted and %d hints: %d stars, want %d", c.wasted, c.hints, s.Stars(), c.want)
		}
	}
}

func TestTurnRefusesOtherCells(t *testing.T) {
	s := New(lev(t))
	for _, c := range []int{0, 1, 11, -1, 99} { // lamp, empty, crystal, off the board
		if s.Turn(c) || s.Moves() != 0 {
			t.Errorf("cell %d counted as a turn", c)
		}
	}
}

func TestUndoAndRestart(t *testing.T) {
	s := New(lev(t))
	if _, ok := s.Undo(); ok {
		t.Error("undid nothing")
	}
	turn(t, s, decoy, 10)
	if c, ok := s.Undo(); !ok || c != 10 || s.Moves() != 1 {
		t.Errorf("undo gave %d, %v; %d moves left", c, ok, s.Moves())
	}
	s.Hint()
	s.Restart()
	if s.Moves() != 0 || s.Board.Cells[decoy] != s.Level.Board.Cells[decoy] {
		t.Error("restart didn't go back to the start")
	}
	if s.Hints != 1 {
		t.Error("restart wiped the hints used, so a hint would be free")
	}
	turn(t, s, answer)
	if s.Level.Board.Solved() {
		t.Error("playing changed the level itself")
	}
}

// Following the hints must solve any puzzle in par turns, from any position.
func TestHintsLeadToTheSolution(t *testing.T) {
	levels := []*level.Level{level.Daily(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))}
	for _, ch := range level.Journey() {
		levels = append(levels, ch.Levels...)
	}
	for _, l := range levels {
		s := New(l)
		for i := 0; i < l.Par; i++ {
			c, ok := s.Hint()
			if !ok {
				t.Fatalf("%s: no hint after %d turns", l.Name, i)
			}
			turn(t, s, c)
		}
		if !s.Won() {
			t.Errorf("%s: the hints don't solve it at par", l.Name)
		}
	}
}
