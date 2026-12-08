package ui

import (
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/level"
)

// Script plays the game through its real input, for the tests and for the
// screenshots in the README.
type Script struct{ G *Game }

// Wait lets ticks pass with the mouse resting off the window.
func (s Script) Wait(ticks int) {
	for range ticks {
		s.G.Step(Input{X: -1000, Y: -1000})
	}
}

// Ready waits until a puzzle made in the background is on the bench.
func (s Script) Ready() error {
	for range 6000 {
		s.Wait(1)
		if p, ok := s.G.top().(*playing); ok && p.s != nil {
			return nil
		}
		time.Sleep(5 * time.Millisecond)
	}
	return fmt.Errorf("no puzzle turned up")
}

// Press clicks the middle of a widget.
func (s Script) Press(id string) error {
	for _, w := range s.G.top().widgets(s.G) {
		if w.id == id {
			s.ClickAt(w.x+w.w/2, w.y+w.h/2)
			return nil
		}
	}
	return fmt.Errorf("there is no %q here", id)
}

// ClickAt clicks a point given in design units.
func (s Script) ClickAt(x, y float64) {
	in := Input{X: x * s.G.scale, Y: y * s.G.scale, Moved: true}
	s.G.Step(in)
	in.Clicked, in.Held = true, true
	s.G.Step(in)
	in.Clicked, in.Held = false, false
	s.G.Step(in)
}

// Type presses keys one after the other.
func (s Script) Type(keys ...ebiten.Key) {
	for _, k := range keys {
		s.G.Step(Input{X: -1000, Y: -1000, Keys: []ebiten.Key{k}})
	}
}

// Solve clicks the mirrors that lead to the solution, leaving the last few.
func (s Script) Solve(leave int) error {
	p, ok := s.G.top().(*playing)
	if !ok || p.s == nil {
		return fmt.Errorf("there is no puzzle on screen")
	}
	sol, _ := level.Solve(p.s.Board, 1)
	for _, cell := range sol.Turns[:max(0, len(sol.Turns)-leave)] {
		m := p.v.middle(cell)
		s.ClickAt(m.x, m.y)
		s.Wait(3)
	}
	return nil
}
