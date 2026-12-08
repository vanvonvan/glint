package ui

import (
	"fmt"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/level"
	"github.com/vanvonvan/glint/internal/play"
	"github.com/vanvonvan/glint/internal/sound"
	"github.com/vanvonvan/glint/internal/store"
)

// playing is the screen with a puzzle on it.
type playing struct {
	s       *play.Session
	v       *boardView
	loading chan *level.Level // a puzzle being made, or nil
	waited  float64

	where string // shown above the name
	// finish records the win. next opens the following puzzle, and is nil
	// when there is none.
	finish   func(store.Result)
	next     func()
	nextName string
	praise   func() string // an extra line after winning

	wonAge float64
	sung   bool // the final chord has been played
}

func (p *playing) load(g *Game, l *level.Level) {
	p.s = play.New(l)
	p.v = newBoardView(p.s.Board, p.s.Light, g.store.Settings.ReduceMotion)
	p.wonAge, p.sung = 0, false
}

// open shows a puzzle in place of the one on screen, or on top of a menu.
func (g *Game) open(p *playing) {
	if _, ok := g.top().(*playing); ok {
		g.pop()
	}
	g.push(p)
}

func (g *Game) startJourney(chapter, i int) {
	ch := g.chapters[chapter]
	p := &playing{where: fmt.Sprintf("%s, %d of %d", ch.Name, i+1, len(ch.Levels)), nextName: "Next puzzle"}
	p.finish = func(r store.Result) { g.store.FinishJourney(chapter, i, r) }
	p.next = func() {
		switch {
		case i+1 < len(ch.Levels):
			g.startJourney(chapter, i+1)
		case chapter+1 < len(g.chapters) && g.store.Unlocked(chapter+1, len(g.chapters[chapter+1].Levels)):
			g.startJourney(chapter+1, 0)
		default:
			g.toJourney()
		}
	}
	p.praise = func() string {
		if n, all := g.solved(); n == all {
			return "That was the whole journey. Every crystal is shining."
		}
		return ""
	}
	p.load(g, ch.Levels[i])
	g.open(p)
}

// toJourney leaves the puzzle for the list of levels.
func (g *Game) toJourney() {
	g.show(newTitle(g))
	g.push(newJourney(g))
}

func (g *Game) startDaily(date time.Time) {
	p := &playing{where: "Daily puzzle", nextName: "All daily puzzles", next: g.pop}
	p.finish = func(r store.Result) { g.store.FinishDaily(date, r) }
	p.praise = func() string {
		if n := g.store.Streak(g.now()); n > 1 {
			return fmt.Sprintf("%d days in a row.", n)
		}
		return ""
	}
	p.make(func() *level.Level { return level.Daily(date) })
	g.open(p)
}

func (g *Game) startEndless(d level.Difficulty) {
	n := g.store.Endless[d] + 1
	p := &playing{where: "Endless", nextName: "Next puzzle", next: func() { g.startEndless(d) }}
	p.finish = func(store.Result) { g.store.Endless[d] = max(g.store.Endless[d], n) }
	p.make(func() *level.Level { return level.Endless(d, n) })
	g.open(p)
}

// make prepares a puzzle in the background, because a hard one can take a
// second or two.
func (p *playing) make(f func() *level.Level) {
	done := make(chan *level.Level, 1)
	p.loading = done
	go func() { done <- f() }()
}

func (p *playing) restart(g *Game) {
	if p.s == nil {
		return
	}
	p.s.Restart()
	old := p.v
	p.v = newBoardView(p.s.Board, p.s.Light, g.store.Settings.ReduceMotion)
	// Mirrors swing back from where they were.
	for i := range old.cells {
		p.v.cells[i].angle = math.Mod(old.cells[i].angle+math.Pi/4, math.Pi) - math.Pi/4
	}
	p.v.cursor = old.cursor
	p.wonAge, p.sung = 0, false
	g.changedTools()
}

// changedTools forgets the keyboard focus when the buttons change.
func (g *Game) changedTools() { g.focus = "" }

func (p *playing) done() bool { return p.s != nil && p.s.Won() && p.sung }

func (p *playing) widgets(g *Game) []widget {
	mute := iconSound
	if g.store.Settings.Muted {
		mute = iconMuted
	}
	ws := []widget{
		{id: "leave", kind: tool, icon: iconBack, label: "Leave", x: 24, y: 22, w: 98, h: 40, do: func() { g.pop() }},
		{id: "mute", kind: tool, icon: mute, x: g.w - 124, y: 22, w: 44, h: 40, do: g.toggleMute},
		{id: "menu", kind: tool, icon: iconMenu, x: g.w - 72, y: 22, w: 44, h: 40, do: func() { g.push(&pause{p}) }},
	}
	if p.s == nil {
		return ws
	}
	y := g.h - 64
	if p.done() {
		w := textWidth(p.nextName, 18, bold) + 56
		total := w + 16 + 124
		return append(ws,
			widget{id: "next", kind: plaque, label: p.nextName, x: g.w/2 + total/2 - w, y: y - 4, w: w, h: 46, do: p.next},
			widget{id: "again", kind: tool, icon: iconRestart, label: "Play again", x: g.w/2 - total/2, y: y, w: 124, h: 40, do: func() { p.restart(g) }},
		)
	}
	return append(ws,
		widget{id: "undo", kind: tool, icon: iconUndo, label: "Undo", x: g.w/2 - 161, y: y, w: 92, h: 40, off: !p.s.CanUndo(), do: func() { p.undo(g) }},
		widget{id: "restart", kind: tool, icon: iconRestart, label: "Restart", x: g.w/2 - 57, y: y, w: 108, h: 40, off: p.s.Moves() == 0, do: func() { p.restart(g) }},
		widget{id: "hint", kind: tool, icon: iconHint, label: "Hint", x: g.w/2 + 63, y: y, w: 88, h: 40, off: p.s.Won(), do: func() { p.hint(g) }},
	)
}

func (p *playing) place(g *Game) {
	if p.v != nil {
		const top, bottom = 84, 124
		p.v.place(g.w/2, top+(g.h-top-bottom)/2, min(g.h-top-bottom, g.w-80))
	}
}

func (p *playing) turn(g *Game, cell int) {
	if !p.s.Turn(cell) {
		if !p.s.Won() && p.s.Board.Cells[cell].Fixed {
			p.v.cells[cell].nudge = 1
			g.play(sound.Refuse, 0)
		}
		return
	}
	p.v.turn(cell, false, p.s.Light)
	g.play(sound.Turn, p.s.Moves())
	if p.s.Won() {
		p.v.won = true
		p.v.hint, p.v.cursor = -1, -1
		p.finish(store.Result{Stars: p.s.Stars(), Moves: p.s.Moves()})
		g.save()
	}
}

func (p *playing) undo(g *Game) {
	if cell, ok := p.s.Undo(); ok {
		p.v.turn(cell, true, p.s.Light)
		p.v.hint = -1
		g.play(sound.Undo, 0)
	}
}

func (p *playing) hint(g *Game) {
	if p.v.hint >= 0 { // asking twice points at the same piece, for free
		return
	}
	if cell, ok := p.s.Hint(); ok {
		p.v.hint = cell
		g.play(sound.Hint, 0)
	}
}

func (p *playing) update(g *Game, in Input) {
	if p.loading != nil {
		p.waited++
		select {
		case l := <-p.loading:
			p.loading = nil
			p.load(g, l)
		default:
			g.navigate(in)
			return
		}
	}
	p.place(g)
	p.v.calm = g.store.Settings.ReduceMotion
	p.v.hover = -1
	if cell := p.v.cellAt(in.X, in.Y); cell >= 0 && !g.showFocus && !p.s.Won() {
		if p.s.Board.Cells[cell].Turnable() {
			p.v.hover = cell
		}
		if in.Clicked {
			p.v.cursor = -1
			p.turn(g, cell)
		}
	}
	if in.Moved {
		p.v.cursor = -1
	}
	if p.done() {
		if p.wonAge == 1 {
			g.focus = "next" // so that Space or Enter goes on
			g.showFocus = g.showFocus || len(in.Keys) > 0
		}
		g.navigateWon(in)
	} else {
		p.keys(g, in)
	}

	for _, i := range p.v.update() {
		g.chime(p.v, i)
	}
	if p.s.Won() && !p.sung && p.v.allShining() {
		p.sung = true
		g.play(sound.Win, 0)
	}
	if p.sung {
		p.wonAge++
	}
}

// navigateWon lets Space and Enter go on to the next puzzle at once.
func (g *Game) navigateWon(in Input) {
	for _, k := range in.Keys {
		if k == ebiten.KeyEnter || k == ebiten.KeySpace || k == ebiten.KeyNumpadEnter {
			g.showFocus = true
		}
	}
	g.navigate(in)
}

func (p *playing) keys(g *Game, in Input) {
	var rest []ebiten.Key
	for _, k := range in.Keys {
		switch k {
		case ebiten.KeyZ, ebiten.KeyBackspace, ebiten.KeyU:
			p.undo(g)
		case ebiten.KeyR:
			if p.s.Moves() > 0 && !p.s.Won() {
				p.restart(g)
				g.play(sound.Undo, 0)
			}
		case ebiten.KeyH:
			p.hint(g)
		case ebiten.KeyUp, ebiten.KeyDown, ebiten.KeyLeft, ebiten.KeyRight:
			g.focus, g.showFocus = "", true
			p.move(k)
		case ebiten.KeySpace, ebiten.KeyEnter, ebiten.KeyNumpadEnter:
			if g.focus != "" && g.showFocus {
				rest = append(rest, k)
			} else if p.v.cursor >= 0 {
				p.turn(g, p.v.cursor)
			} else {
				g.showFocus = true
				p.move(ebiten.KeyDown)
			}
		case ebiten.KeyTab:
			p.v.cursor = -1
			rest = append(rest, k)
		}
	}
	in.Keys = rest
	g.navigate(in)
}

// move puts the keyboard cursor on the nearest mirror in a direction.
func (p *playing) move(k ebiten.Key) {
	cells := p.s.Board.Turnables()
	if len(cells) == 0 || p.s.Won() {
		return
	}
	at := -1
	spots := make([]pt, len(cells))
	for i, c := range cells {
		m := p.v.middle(c)
		spots[i] = pt{m.x / p.v.size * 10, m.y / p.v.size * 10}
		if c == p.v.cursor {
			at = i
		}
	}
	if at < 0 {
		p.v.cursor = cells[0]
		return
	}
	if i := nearest(spots, at, k, func(int) bool { return true }); i >= 0 {
		p.v.cursor = cells[i]
	}
}

func (p *playing) back(g *Game) { g.push(&pause{p}) }

func (p *playing) draw(g *Game, c *canvas) {
	if p.s == nil {
		if p.waited > 12 {
			c.text("Setting up the bench", g.w/2, g.h/2+8, 24, serif, center, muted)
			x := g.w/2 - 90 + math.Mod(p.waited*3, 180)
			g.glow.add(c, pt{max(g.w/2-90, x-50), g.h/2 + 36}, pt{x, g.h/2 + 36}, 40, 0.9, lightColors[7])
		}
		return
	}
	p.place(g)
	c.text(p.s.Level.Name, g.w/2, 44, 27, serif, center, chalk)
	c.text(p.where, g.w/2, 66, 14.5, sans, center, muted)
	p.v.draw(c)

	if p.done() {
		p.drawWin(g, c)
		return
	}
	if p.s.Level.Hint != "" {
		c.text(p.s.Level.Hint, g.w/2, g.h-88, 16.5, sans, center, chalk)
	}
	y := g.h - 38.0
	c.text(plural(p.s.Moves(), "turn", "turns"), g.w/2-186, y, 16, sans, right, chalk)
	c.text(fmt.Sprintf("Fewest possible: %d", p.s.Level.Par), g.w/2+186, y, 16, sans, left, muted)
}

func (p *playing) drawWin(g *Game, c *canvas) {
	t := p.wonAge / 45
	if g.store.Settings.ReduceMotion {
		t = 1
	}
	a := c.alpha
	c.alpha *= ease(p.wonAge / 20)
	s := p.verdict()
	w := textWidth(s, 17, sans)
	x := g.w/2 - (w+88)/2
	drawStars(c, x+30, g.h-95, 11, p.s.Stars(), clamp01(t))
	c.text(s, x+88, g.h-89, 17, sans, left, chalk)
	c.alpha = a
}

// verdict is what the game says about a win.
func (p *playing) verdict() string {
	moves, par := p.s.Moves(), p.s.Level.Par
	s := fmt.Sprintf("Solved in %s. It can be done in %d.", plural(moves, "turn", "turns"), par)
	if moves <= par {
		s = fmt.Sprintf("Solved in %s, the fewest possible.", plural(moves, "turn", "turns"))
		if p.s.Hints > 0 {
			s += " A hint costs the third star."
		}
	}
	if p.praise != nil {
		if extra := p.praise(); extra != "" {
			return fmt.Sprintf("Solved in %s. %s", plural(moves, "turn", "turns"), extra)
		}
	}
	return s
}
