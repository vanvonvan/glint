// Package play runs one attempt at a puzzle: turns, undo, hints and stars.
package play

import (
	"github.com/vanvonvan/glint/internal/level"
	"github.com/vanvonvan/glint/internal/optics"
)

// Session is one attempt at a level.
type Session struct {
	Level *level.Level
	Board *optics.Board // the current position
	Light []optics.Light
	Hints int // hints used
	done  []int
	won   bool
}

func New(l *level.Level) *Session {
	s := &Session{Level: l}
	s.Restart()
	s.Hints = 0
	return s
}

// Restart goes back to the starting position. Hints already used still count.
func (s *Session) Restart() {
	s.Board = s.Level.Board.Clone()
	s.Light = s.Board.Trace()
	s.done = nil
	s.won = false
}

func (s *Session) Won() bool     { return s.won }
func (s *Session) Moves() int    { return len(s.done) }
func (s *Session) CanUndo() bool { return len(s.done) > 0 && !s.won }

// Turn turns the piece on a cell. It returns false, and changes nothing, when
// the piece can't be turned or the puzzle is already solved.
func (s *Session) Turn(cell int) bool {
	if s.won || !s.Board.Turn(cell) {
		return false
	}
	s.done = append(s.done, cell)
	s.Light = s.Board.Trace()
	s.won = s.Board.SolvedBy(s.Light)
	return true
}

// Undo takes back the last turn and returns the cell it was on.
func (s *Session) Undo() (cell int, ok bool) {
	if !s.CanUndo() {
		return 0, false
	}
	cell = s.done[len(s.done)-1]
	s.done = s.done[:len(s.done)-1]
	s.Board.Turn(cell)
	s.Light = s.Board.Trace()
	return cell, true
}

// Hint returns a piece that has to be turned on the shortest way to a solution
// from here, starting with the one the light reaches first.
func (s *Session) Hint() (cell int, ok bool) {
	if s.won {
		return 0, false
	}
	sol, ok := level.Solve(s.Board, 1)
	if !ok || len(sol.Turns) == 0 {
		return 0, false
	}
	s.Hints++
	best := sol.Turns[0]
	far := func(c int) int {
		if d := s.Light[c].Dist; d >= 0 {
			return d
		}
		return len(s.Board.Cells)
	}
	for _, c := range sol.Turns {
		if far(c) < far(best) {
			best = c
		}
	}
	return best, true
}

// Stars is the score: three at par, two within three turns of it, else one.
// A hint costs the third star.
func (s *Session) Stars() int {
	switch over := s.Moves() - s.Level.Par; {
	case !s.won:
		return 0
	case over <= 0 && s.Hints == 0:
		return 3
	case over <= 3:
		return 2
	}
	return 1
}

// Crystals counts the crystals that are lit right, and all of them.
func (s *Session) Crystals() (lit, all int) {
	for i, p := range s.Board.Cells {
		if p.Kind == optics.Crystal {
			all++
			if s.Light[i].Received() == p.Color {
				lit++
			}
		}
	}
	return lit, all
}
