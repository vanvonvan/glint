package level

import "github.com/vanvonvan/glint/internal/optics"

// Solution is the result of solving a board.
type Solution struct {
	// Turns lists the cells to turn, in reading order. It is the shortest
	// possible list, and empty when the board is already solved.
	Turns []int
	// Paths counts the different routes the light can take to a solution, up
	// to the limit given to Solve. Mirrors the light never touches don't
	// count, so 1 means the player has to find the one right idea.
	Paths int
	// Work counts the positions examined, a rough measure of difficulty.
	Work int
}

type solver struct {
	b       *optics.Board // the player's position
	lean    []int8        // per cell: -1 undecided, 0 as it is, 1 turned
	limit   int
	maxWork int
	best    []int
	sol     Solution
}

// Solve finds the fewest turns that solve b. It returns false when there is no
// solution. It stops counting Paths at limit, if limit is above zero, but the
// returned Turns are always the shortest.
func Solve(b *optics.Board, limit int) (Solution, bool) {
	sol, ok, _ := solveBounded(b, limit, 0)
	return sol, ok
}

// solveBounded gives up after maxWork positions when maxWork is above zero.
// done reports whether it finished, and so whether the result can be trusted.
func solveBounded(b *optics.Board, limit, maxWork int) (sol Solution, ok, done bool) {
	s := &solver{b: b, lean: make([]int8, len(b.Cells)), limit: limit, maxWork: maxWork}
	for i, p := range b.Cells {
		if p.Turnable() {
			s.lean[i] = -1
		}
	}
	crystals := false
	for _, p := range b.Cells {
		crystals = crystals || p.Kind == optics.Crystal
	}
	if !crystals {
		return Solution{}, false, true
	}
	done = s.search(0)
	if s.best == nil {
		return s.sol, false, done
	}
	s.sol.Turns = s.best
	return s.sol, true, done
}

// search follows the light until it meets an undecided mirror, then tries both
// ways. Mirrors no light reaches are never tried, which keeps this fast.
// It returns false when it runs out of work.
func (s *solver) search(turns int) bool {
	s.sol.Work++
	if s.maxWork > 0 && s.sol.Work > s.maxWork {
		return false
	}
	// Once enough paths are counted, only a shorter solution is interesting.
	if s.limit > 0 && s.sol.Paths >= s.limit && turns >= len(s.best) {
		return true
	}
	open, ok := s.trace()
	if !ok {
		return true
	}
	if open < 0 {
		s.sol.Paths++
		if s.best == nil || turns < len(s.best) {
			s.best = make([]int, 0, turns)
			for i, l := range s.lean {
				if l == 1 {
					s.best = append(s.best, i)
				}
			}
		}
		return true
	}
	finished := s.try(open, 0, turns) && s.try(open, 1, turns+1)
	s.lean[open] = -1
	return finished
}

func (s *solver) try(cell int, lean int8, turns int) bool {
	s.lean[cell] = lean
	return s.search(turns)
}

// trace follows the light through the decided pieces. It returns the first
// undecided piece the light meets, or -1. ok is false when this position can't
// lead to a solution: a crystal gets a colour it doesn't want (more light never
// fixes that), or all pieces are decided and a crystal still lacks light.
func (s *solver) trace() (open int, ok bool) {
	type ray struct {
		cell int
		dir  optics.Dir
		col  optics.Color
	}
	var bufs [64]ray
	queue := bufs[:0]
	seen := make([][4]optics.Color, len(s.b.Cells))
	open = -1
	leave := func(cell int, d optics.Dir, c optics.Color) {
		if c == optics.Dark {
			return
		}
		if next, in := s.b.Step(cell, d); in {
			if c &^= seen[next][d]; c != optics.Dark {
				seen[next][d] |= c
				queue = append(queue, ray{next, d, c})
			}
		}
	}
	for i, p := range s.b.Cells {
		if p.Kind == optics.Emitter {
			leave(i, p.Dir, p.Color)
		}
	}
	for n := 0; n < len(queue); n++ {
		r := queue[n]
		p := s.b.Cells[r.cell]
		if p.Kind == optics.Crystal && r.col&^p.Color != 0 {
			return -1, false
		}
		switch s.lean[r.cell] {
		case -1:
			if open < 0 {
				open = r.cell
			}
			continue
		case 1:
			p.Back = !p.Back
		}
		optics.Scatter(p, r.dir, r.col, func(d optics.Dir, c optics.Color) { leave(r.cell, d, c) })
	}
	if open >= 0 {
		return open, true
	}
	for i, p := range s.b.Cells {
		if p.Kind == optics.Crystal && seen[i][0]|seen[i][1]|seen[i][2]|seen[i][3] != p.Color {
			return -1, false
		}
	}
	return -1, true
}
