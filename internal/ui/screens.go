package ui

import (
	"fmt"

	"github.com/vanvonvan/glint/internal/level"
	"github.com/vanvonvan/glint/internal/play"
	"github.com/vanvonvan/glint/internal/sound"
	"github.com/vanvonvan/glint/internal/store"
)

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// rows lays out lines of a menu below each other.
func rows(x, y, w, h float64, ws ...widget) []widget {
	for i := range ws {
		ws[i].x, ws[i].y, ws[i].w, ws[i].h = x, y+float64(i)*h, w, h
	}
	return ws
}

func backButton(g *Game, s screen) widget {
	return widget{id: "back", kind: tool, icon: iconBack, label: "Back", x: 24, y: 22, w: 92, h: 40,
		do: func() { s.back(g) }}
}

func heading(g *Game, c *canvas, title, sub string) {
	c.text(title, g.w/2, 92, 44, serif, center, chalk)
	if sub != "" {
		c.text(sub, g.w/2, 126, 17, sans, center, muted)
	}
}

// panel is the plate a menu over another screen lies on.
func panel(g *Game, c *canvas, w, h float64) {
	x, y := g.w/2-w/2, g.h/2-h/2
	c.box(x, y+6, w, h, 18, fade(hex(0x000000), 0.35))
	c.box(x, y, w, h, 18, room)
	c.frame(x, y, w, h, 18, 1.5, benchEdge)
}

// ---- Title ----

// title has the menu on the left, and on the right a board to play with.
type title struct {
	toy *play.Session
	v   *boardView
}

func newTitle(g *Game) *title {
	t := &title{toy: play.New(g.chapters[4].Levels[0])}
	sol, _ := level.Solve(t.toy.Board, 1)
	for _, c := range sol.Turns {
		t.toy.Board.Turn(c)
	}
	t.v = newBoardView(t.toy.Board, t.toy.Board.Trace(), g.store.Settings.ReduceMotion)
	return t
}

// solved counts the journey's solved levels.
func (g *Game) solved() (n, all int) {
	for c, ch := range g.chapters {
		k, _ := g.store.ChapterSolved(c, len(ch.Levels))
		n += k
		all += len(ch.Levels)
	}
	return n, all
}

func (t *title) widgets(g *Game) []widget {
	n, all := g.solved()
	first := widget{id: "journey", label: "Journey", sub: fmt.Sprintf("%d of %d solved", n, all),
		do: func() { g.push(newJourney(g)) }}
	if n == 0 {
		first = widget{id: "journey", label: "Start playing", do: func() { g.startJourney(0, 0) }}
	}
	daily := g.now().Format("Monday 2 January")
	if g.store.DailyResult(g.now()).Stars > 0 {
		daily = "Solved today"
	}
	return rows(g.w/2-390, g.h/2-34, 360, 48,
		first,
		widget{id: "daily", label: "Daily puzzle", sub: daily, do: func() { g.push(&dailyList{}) }},
		widget{id: "endless", label: "Endless", do: func() { g.push(&endlessList{}) }},
		widget{id: "help", label: "How to play", do: func() { g.push(newHelp(g)) }},
		widget{id: "settings", label: "Settings", do: func() { g.push(&settings{}) }},
		widget{id: "quit", label: "Quit", do: func() { g.quit = true }},
	)
}

func (t *title) update(g *Game, in Input) {
	t.v.calm = g.store.Settings.ReduceMotion
	t.v.place(g.w/2+215, g.h/2, 420)
	cell := t.v.cellAt(in.X, in.Y)
	t.v.hover = -1
	if cell >= 0 && t.v.board.Cells[cell].Turnable() {
		t.v.hover = cell
		if in.Clicked {
			t.v.board.Turn(cell)
			t.v.turn(cell, false, t.v.board.Trace())
			g.play(sound.Turn, 0)
		}
	}
	for _, i := range t.v.update() {
		if g.age > 60 { // the title doesn't sing by itself
			g.chime(t.v, i)
		}
	}
	g.navigate(in)
}

func (t *title) draw(g *Game, c *canvas) {
	x := g.w/2 - 390
	c.text("Glint", x-4, g.h/2-120, 104, serif, left, chalk)
	c.text("Turn the mirrors, mix the light.", x, g.h/2-78, 19, sans, left, muted)
	t.v.place(g.w/2+215, g.h/2, 420)
	t.v.draw(c)
}

func (t *title) back(g *Game) {}

// chime plays a crystal's note. Crystals on a board share a chord.
func (g *Game) chime(v *boardView, cell int) {
	step := 0
	for i := range cell {
		if v.board.Cells[i].Kind == v.board.Cells[cell].Kind {
			step++
		}
	}
	g.play(sound.Chime, step)
}

// ---- Journey ----

type journey struct {
	chapter  int
	pictures map[int]*picture
}

func newJourney(g *Game) *journey {
	j := &journey{pictures: map[int]*picture{}}
	for c, ch := range g.chapters { // open where there's something left to do
		if n, _ := g.store.ChapterSolved(c, len(ch.Levels)); g.store.Unlocked(c, len(ch.Levels)) {
			j.chapter = c
			if n < len(ch.Levels) {
				break
			}
		}
	}
	return j
}

const (
	tileW = 134.0
	tileH = 206.0
)

func (j *journey) widgets(g *Game) []widget {
	ws := []widget{backButton(g, j)}
	x, y := g.w/2-430, g.h/2-190
	for c, ch := range g.chapters {
		open := g.store.Unlocked(c, len(ch.Levels))
		n, stars := g.store.ChapterSolved(c, len(ch.Levels))
		w := widget{id: fmt.Sprint("chapter", c), kind: tabItem, x: x, y: y + float64(c)*72, w: 262, h: 64,
			label: ch.Name, sub: ch.About, off: !open, on: c == j.chapter, stars: stars,
			do: func() { j.chapter = c }}
		if !open {
			before, _ := g.store.ChapterSolved(c-1, len(g.chapters[c-1].Levels))
			w.sub = fmt.Sprintf("Opens after %d more in chapter %d", store.NeedToUnlock-before, c)
		}
		w.showStars = n > 0
		ws = append(ws, w)
	}
	for i := range g.chapters[j.chapter].Levels {
		ws = append(ws, widget{id: fmt.Sprint("level", j.chapter, "-", i), kind: tile,
			x: g.w/2 - 130 + float64(i%4)*(tileW+8), y: y + float64(i/4)*(tileH+14), w: tileW, h: tileH,
			do: func() { g.startJourney(j.chapter, i) }})
	}
	return ws
}

func (j *journey) update(g *Game, in Input) { g.navigate(in) }
func (j *journey) back(g *Game)             { g.pop() }

func (j *journey) draw(g *Game, c *canvas) {
	n, all := g.solved()
	heading(g, c, "Journey", fmt.Sprintf("%d of %d solved", n, all))
	for _, w := range j.widgets(g) {
		hot := g.hot[w.id]
		focused := g.showFocus && g.focus == w.id
		switch w.kind {
		case tabItem:
			ink, sub := chalk, muted
			if w.off {
				ink, sub = fade(muted, 0.6), fade(muted, 0.75)
			}
			if w.on {
				c.box(w.x, w.y, w.w, w.h, 10, roomLight)
				c.box(w.x, w.y+14, 3.5, w.h-28, 2, brass)
			} else if hot > 0.02 {
				c.box(w.x, w.y, w.w, w.h, 10, fade(roomLight, 0.6*hot))
			}
			if focused {
				c.frame(w.x, w.y, w.w, w.h, 10, 2, chalk)
			}
			c.text(w.label, w.x+18, w.y+28, 18.5, serif, left, ink)
			c.text(w.sub, w.x+18, w.y+49, 14, sans, left, sub)
			if w.showStars {
				c.fill(glint(c, w.x+w.w-42, w.y+22, 7.5), brassPale)
				c.text(fmt.Sprint(w.stars), w.x+w.w-30, w.y+27, 14, sans, left, chalk)
			}
		case tile:
			i := 0
			for k := range g.chapters[j.chapter].Levels {
				if w.id == fmt.Sprint("level", j.chapter, "-", k) {
					i = k
				}
			}
			j.drawTile(g, c, w, i, hot, focused)
		}
	}
}

func (j *journey) drawTile(g *Game, c *canvas, w widget, i int, hot float64, focused bool) {
	l := g.chapters[j.chapter].Levels[i]
	res := g.store.JourneyResult(j.chapter, i)
	if hot > 0.02 {
		c.box(w.x, w.y, w.w, w.h, 10, fade(roomLight, hot))
	}
	if focused {
		c.frame(w.x, w.y, w.w, w.h, 10, 2, chalk)
	}
	// A solved level shows its solution, lit up.
	key := (j.chapter*100+i)*2 + min(1, res.Stars)
	pic := j.pictures[key]
	if pic == nil {
		pic = &picture{}
		j.pictures[key] = pic
	}
	var v *boardView
	if pic.stale(c) {
		b := l.Board.Clone()
		if res.Stars > 0 {
			sol, _ := level.Solve(b, 1)
			for _, t := range sol.Turns {
				b.Turn(t)
			}
		}
		v = newBoardView(b, b.Trace(), true)
		v.settle()
	}
	pic.draw(c, v, w.x+w.w/2, w.y+w.w/2, w.w-18)
	y := w.y + w.w + 12
	for _, line := range textLines(l.Name, w.w-8, 14.5, sans) {
		c.text(line, w.x+w.w/2, y, 14.5, sans, center, chalk)
		y += 18
	}
	drawStars(c, w.x+w.w/2, w.y+w.h-17, 7, res.Stars, 1)
}

// ---- Daily ----

type dailyList struct{}

func (d *dailyList) widgets(g *Game) []widget {
	var days []widget
	for i := range 7 {
		date := g.now().AddDate(0, 0, -i)
		name := date.Format("Monday 2 January")
		if i == 0 {
			name = "Today"
		} else if i == 1 {
			name = "Yesterday"
		}
		days = append(days, widget{id: fmt.Sprint("day", i), label: name, sub: level.DailyDifficulty(date).String(),
			stars: g.store.DailyResult(date).Stars, showStars: true, do: func() { g.startDaily(date) }})
	}
	return append(rows(g.w/2-230, 190+(g.h-minH)/2, 460, 52, days...), backButton(g, d))
}

func (d *dailyList) update(g *Game, in Input) { g.navigate(in) }
func (d *dailyList) back(g *Game)             { g.pop() }

func (d *dailyList) draw(g *Game, c *canvas) {
	sub := "A new puzzle every day, the same one for everybody. Weekends are hardest."
	if n := g.store.Streak(g.now()); n > 1 {
		sub = fmt.Sprintf("You've solved %d days in a row.", n)
	}
	heading(g, c, "Daily puzzle", sub)
}

// ---- Endless ----

type endlessList struct{}

func (e *endlessList) widgets(g *Game) []widget {
	var ws []widget
	for d := level.Gentle; d <= level.Fiendish; d++ {
		sub := "New"
		if n := g.store.Endless[d]; n > 0 {
			sub = fmt.Sprintf("%d solved", n)
		}
		ws = append(ws, widget{id: fmt.Sprint("endless", int(d)), label: d.String(), sub: sub, do: func() { g.startEndless(d) }})
	}
	return append(rows(g.w/2-190, g.h/2-90, 380, 62, ws...), backButton(g, e))
}

func (e *endlessList) update(g *Game, in Input) { g.navigate(in) }
func (e *endlessList) back(g *Game)             { g.pop() }
func (e *endlessList) draw(g *Game, c *canvas) {
	heading(g, c, "Endless", "Puzzles that never run out. Each one has been checked to have a solution.")
}

// ---- Settings ----

type settings struct{}

func (s *settings) widgets(g *Game) []widget {
	set := &g.store.Settings
	flip := func(b *bool) func() { return func() { *b = !*b; g.applyVolume(); g.save() } }
	ws := rows(g.w/2-230, 190+(g.h-minH)/2, 460, 60,
		widget{id: "volume", kind: slider, label: "Volume", value: set.Volume, set: func(v int) {
			set.Volume, set.Muted = v, false
			g.applyVolume()
			g.save()
			g.play(sound.Chime, 0)
		}},
		widget{id: "mute", kind: toggle, label: "Mute", on: set.Muted, do: flip(&set.Muted)},
		widget{id: "motion", kind: toggle, label: "Reduce motion", on: set.ReduceMotion, do: flip(&set.ReduceMotion)},
		widget{id: "full", kind: toggle, label: "Full screen", on: set.Fullscreen, do: g.toggleFullscreen},
		widget{id: "erase", label: "Erase progress", do: func() {
			g.push(&ask{title: "Erase all progress?", text: "This clears every star, the daily puzzles and endless mode. It can't be undone.",
				yes: "Erase everything", no: "Keep my progress", do: func() {
					g.store.Reset()
					g.save()
					g.show(newTitle(g))
					g.say("Your progress has been erased.")
				}})
		}},
	)
	return append(ws, backButton(g, s))
}

func (s *settings) update(g *Game, in Input) { g.navigate(in) }
func (s *settings) back(g *Game)             { g.pop() }
func (s *settings) draw(g *Game, c *canvas)  { heading(g, c, "Settings", "") }

// ---- Question ----

type ask struct {
	title, text, yes, no string
	do                   func()
}

func (a *ask) overlay() {}
func (a *ask) widgets(g *Game) []widget {
	return []widget{
		{id: "no", kind: plaque, label: a.no, x: g.w/2 - 210, y: g.h/2 + 40, w: 200, h: 48, do: g.pop},
		{id: "yes", kind: tool, label: a.yes, x: g.w/2 + 20, y: g.h/2 + 44, w: 190, h: 40, do: a.do},
	}
}
func (a *ask) update(g *Game, in Input) { g.navigate(in) }
func (a *ask) back(g *Game)             { g.pop() }
func (a *ask) draw(g *Game, c *canvas) {
	panel(g, c, 540, 260)
	c.text(a.title, g.w/2, g.h/2-58, 36, serif, center, chalk)
	c.paragraph(a.text, g.w/2, g.h/2-18, 440, 17, sans, center, muted)
}

// ---- How to play ----

type lesson struct {
	name, text string
	v          *boardView
}

type help struct {
	page    int
	lessons []lesson
}

func newHelp(g *Game) *help {
	h := &help{}
	for _, l := range []struct{ name, text, board string }{
		{"Mirror", "Click a mirror to turn it. Light bounces off both sides.", ".. .. ..\nr> .. m\\\n.. .. *r\n"},
		{"Crystal", "Needs exactly its own colour. A broken ring means the colour is wrong.", ".. .. ..\ng> .. *y\n.. .. ..\n"},
		{"Mixing", "Light from several sides adds up. Red and green make yellow.", ".. rv ..\ng> *y ..\n.. .. ..\n"},
		{"Splitter", "Half the light bounces off, half goes straight on.", ".. .. ..\nb> s\\ *b\n.. *b ..\n"},
		{"Glass", "Coloured glass lets only its own colour through.", ".. .. ..\nw> |g *g\n.. .. ..\n"},
		{"Prism", "As the light travels, red turns left, green goes straight on and blue turns right.", ".. *r ..\nw> pp *g\n.. *b ..\n"},
	} {
		lv, err := level.Parse(l.board)
		if err != nil {
			panic(err) // built in, so the tests rule this out
		}
		h.lessons = append(h.lessons, lesson{l.name, l.text, newBoardView(lv.Board, lv.Board.Trace(), g.store.Settings.ReduceMotion)})
	}
	return h
}

func (h *help) widgets(g *Game) []widget {
	label := "Colours and keys"
	if h.page == 1 {
		label = "The pieces"
	}
	return []widget{
		{id: "page", kind: plaque, label: label, x: g.w/2 - 100, y: g.h - 78, w: 200, h: 46, do: func() { h.page = 1 - h.page; g.age = 0 }},
		backButton(g, h),
	}
}

func (h *help) update(g *Game, in Input) {
	for _, l := range h.lessons {
		l.v.update()
	}
	g.navigate(in)
}
func (h *help) back(g *Game) { g.pop() }

func (h *help) draw(g *Game, c *canvas) {
	heading(g, c, "How to play", "Light every crystal in its own colour.")
	if h.page == 1 {
		h.drawColours(g, c)
		return
	}
	top := 156 + (g.h-minH)/2
	for i, l := range h.lessons {
		x := g.w/2 - 435 + float64(i%3)*296
		y := top + float64(i/3)*210
		l.v.place(x+66, y+84, 132)
		l.v.draw(c)
		c.text(l.name, x+146, y+50, 20, serif, left, chalk)
		c.paragraph(l.text, x+146, y+75, 132, 14.5, sans, left, muted)
	}
}

func (h *help) drawColours(g *Game, c *canvas) {
	top := 180 + (g.h-minH)/2
	x, y := g.w/2-230, top+180
	g.mixing.draw(c, x, y, 88)
	c.paragraph("The dots mean the same as the colours: top is red, left is green, right is blue.", x, top+374, 330, 15, sans, center, muted)
	x = g.w/2 + 70
	for i, k := range [][2]string{
		{"Choose a mirror", "Arrow keys"}, {"Turn it", "Space"}, {"Undo", "Z"}, {"Restart", "R"},
		{"Hint", "H"}, {"Mute", "M"}, {"Full screen", "F"}, {"Menu, or back", "Esc"},
	} {
		y := top + 34 + float64(i)*42
		c.text(k[0], x, y, 18, sans, left, chalk)
		c.text(k[1], x+320, y, 18, bold, right, brassPale)
		c.line(x, y+14, x+320, y+14, 1, fade(steel, 0.5))
	}
}

// ---- Pause ----

type pause struct{ p *playing }

func (p *pause) overlay() {}
func (p *pause) widgets(g *Game) []widget {
	return rows(g.w/2-110, g.h/2-92, 290, 52,
		widget{id: "resume", label: "Keep playing", do: g.pop},
		widget{id: "restart", label: "Restart", do: func() { g.pop(); p.p.restart(g) }},
		widget{id: "help", label: "How to play", do: func() { g.push(newHelp(g)) }},
		widget{id: "settings", label: "Settings", do: func() { g.push(&settings{}) }},
		widget{id: "leave", label: "Leave this puzzle", do: func() { g.pop(); g.pop() }},
	)
}
func (p *pause) update(g *Game, in Input) { g.navigate(in) }
func (p *pause) back(g *Game)             { g.pop() }
func (p *pause) draw(g *Game, c *canvas) {
	panel(g, c, 430, 440)
	c.text("Paused", g.w/2-112, g.h/2-128, 44, serif, left, chalk)
}
