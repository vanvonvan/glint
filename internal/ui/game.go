package ui

import (
	"math"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/level"
	"github.com/vanvonvan/glint/internal/sound"
	"github.com/vanvonvan/glint/internal/store"
)

// Input is what the player did since the last tick.
type Input struct {
	X, Y    float64 // mouse, in pixels
	Moved   bool
	Clicked bool // the button went down
	Held    bool // the button is down
	Keys    []ebiten.Key
	Shift   bool
	Command bool // Cmd, or Ctrl
}

// Speaker plays sounds.
type Speaker interface {
	Play(id sound.ID, step int)
	SetVolume(v float64)
}

// screen is one page of the game.
type screen interface {
	widgets(g *Game) []widget
	update(g *Game, in Input)
	draw(g *Game, c *canvas)
	back(g *Game)
}

// Game is the whole game without its window, so that tests can play it.
type Game struct {
	store    *store.Store
	speaker  Speaker
	now      func() time.Time
	chapters []level.Chapter

	stack []screen // the last one is shown
	age   float64  // ticks since the screen changed
	tick  float64

	pw, ph      float64 // screen size in pixels
	scale, w, h float64 // the same in design units

	hot       map[string]float64 // how lit up each widget is
	knobs     map[string]float64
	hoverID   string
	focus     string // widget chosen with the keyboard
	showFocus bool
	dragging  string
	glow      glow
	mixing    mixing

	notice    string // a message at the foot of the screen
	noticeAge float64
	quit      bool
}

// New makes a game. A problem with the saved progress is shown to the player.
func New(s *store.Store, speaker Speaker, now func() time.Time, problem error) *Game {
	g := &Game{store: s, speaker: speaker, now: now, chapters: level.Journey(),
		hot: map[string]float64{}, knobs: map[string]float64{}}
	g.Resize(minW, minH)
	if problem != nil {
		g.say(problem.Error())
	}
	g.applyVolume()
	g.show(newTitle(g))
	return g
}

// Resize tells the game how many pixels it has.
func (g *Game) Resize(pw, ph float64) {
	g.pw, g.ph = max(1, pw), max(1, ph)
	g.scale, g.w, g.h = view(g.pw, g.ph)
}

func (g *Game) Quitting() bool   { return g.quit }
func (g *Game) Fullscreen() bool { return g.store.Settings.Fullscreen }

// Close saves before the window goes away.
func (g *Game) Close(width, height int) {
	if !g.store.Settings.Fullscreen && width > 0 && height > 0 {
		g.store.Settings.Width, g.store.Settings.Height = width, height
	}
	g.save()
}

func (g *Game) save() {
	if g.store.Save() != nil {
		g.say("Your progress couldn't be saved. Check that the disk isn't full.")
	}
}

func (g *Game) say(s string) { g.notice, g.noticeAge = s, 0 }

func (g *Game) top() screen { return g.stack[len(g.stack)-1] }

func (g *Game) changed() {
	g.age, g.focus, g.hoverID, g.dragging = 0, "", "", ""
	clear(g.hot)
}

// show replaces every screen, push opens one on top, and pop closes it.
func (g *Game) show(s screen) { g.stack = []screen{s}; g.changed() }
func (g *Game) push(s screen) { g.stack = append(g.stack, s); g.changed() }
func (g *Game) pop() {
	if len(g.stack) > 1 {
		g.stack = g.stack[:len(g.stack)-1]
		g.changed()
	}
}

func (g *Game) play(id sound.ID, step int) { g.speaker.Play(id, step) }

func (g *Game) applyVolume() {
	v := float64(g.store.Settings.Volume) / 10
	if g.store.Settings.Muted {
		v = 0
	}
	g.speaker.SetVolume(v * v) // ears hear loudness by ratios
}

func (g *Game) toggleMute() {
	g.store.Settings.Muted = !g.store.Settings.Muted
	g.applyVolume()
	g.save()
	g.play(sound.Press, 0)
}

func (g *Game) toggleFullscreen() {
	g.store.Settings.Fullscreen = !g.store.Settings.Fullscreen
	g.save()
}

func (g *Game) knob(id string, on bool) float64 {
	if v, ok := g.knobs[id]; ok {
		return v
	}
	if on {
		return 1
	}
	return 0
}

// Step advances the game by one tick.
func (g *Game) Step(in Input) {
	g.tick++
	g.age++
	g.noticeAge++
	mx, my := in.X/g.scale, in.Y/g.scale
	if in.Moved || in.Clicked {
		g.showFocus = false
	}

	ws := g.top().widgets(g)
	g.hoverID = ""
	for i := range ws {
		if ws[i].has(mx, my) && !ws[i].off && !g.showFocus {
			g.hoverID = ws[i].id
		}
	}
	for i := range ws {
		w := &ws[i]
		goal := 0.0
		if w.id == g.hoverID || (g.showFocus && w.id == g.focus) {
			goal = 1
		}
		h := g.hot[w.id]
		approach(&h, goal, 0.28)
		g.hot[w.id] = h
		if w.kind == toggle {
			t, goal := g.knob(w.id, w.on), 0.0
			if w.on {
				goal = 1
			}
			approach(&t, goal, 0.3)
			g.knobs[w.id] = t
		}
	}

	if !in.Held {
		g.dragging = ""
	}
	for i := range ws {
		w := &ws[i]
		if w.kind == slider && (g.dragging == w.id || (in.Clicked && w.has(mx, my) && mx > w.x+w.w-sliderW-14)) {
			g.dragging = w.id
			g.slide(w, int(math.Round((mx-(w.x+w.w-sliderW))/sliderW*10)))
			return
		}
	}
	if in.Clicked {
		for i := range ws {
			if ws[i].has(mx, my) && ws[i].do != nil {
				g.use(&ws[i])
				return
			}
		}
	}

	now := g.top()
	in.X, in.Y = mx, my
	in.Keys = slices.DeleteFunc(slices.Clone(in.Keys), func(k ebiten.Key) bool { return g.shortcut(k, in) })
	if g.top() == now {
		now.update(g, in)
	}
}

func (g *Game) slide(w *widget, v int) {
	if v = min(10, max(0, v)); v != w.value {
		w.set(v)
	}
}

func (g *Game) use(w *widget) {
	if w.off {
		g.play(sound.Refuse, 0)
		return
	}
	g.play(sound.Press, 0)
	w.do()
}

// shortcut handles the keys that work everywhere. It reports whether it did.
func (g *Game) shortcut(k ebiten.Key, in Input) bool {
	switch {
	case k == ebiten.KeyM && !in.Command:
		g.toggleMute()
	case k == ebiten.KeyF:
		g.toggleFullscreen()
	case k == ebiten.KeyQ && in.Command:
		g.quit = true
	case k == ebiten.KeyEscape:
		g.play(sound.Press, 0)
		g.top().back(g)
	default:
		return false
	}
	return true
}

// navigate moves between widgets and uses them with the keyboard.
func (g *Game) navigate(in Input) {
	for _, k := range in.Keys {
		ws := g.top().widgets(g)
		at := slices.IndexFunc(ws, func(w widget) bool { return w.id == g.focus && !w.off })
		switch k {
		case ebiten.KeyTab:
			g.tab(ws, at, in.Shift)
		case ebiten.KeyUp, ebiten.KeyDown, ebiten.KeyLeft, ebiten.KeyRight:
			if at >= 0 && g.showFocus && ws[at].kind == slider && (k == ebiten.KeyLeft || k == ebiten.KeyRight) {
				step := 1
				if k == ebiten.KeyLeft {
					step = -1
				}
				g.slide(&ws[at], ws[at].value+step)
				continue
			}
			g.arrow(ws, at, k)
		case ebiten.KeyEnter, ebiten.KeyNumpadEnter, ebiten.KeySpace:
			if at >= 0 && g.showFocus && ws[at].do != nil {
				g.use(&ws[at])
				return
			}
			g.arrow(ws, at, ebiten.KeyDown) // show where the focus is first
		}
	}
}

func (g *Game) tab(ws []widget, at int, back bool) {
	step := 1
	if back {
		step = -1
		if at < 0 {
			at = 0
		}
	}
	for n := 1; n <= len(ws); n++ {
		i := ((at+n*step)%len(ws) + len(ws)) % len(ws)
		if !ws[i].off {
			g.focus, g.showFocus = ws[i].id, true
			return
		}
	}
}

func (g *Game) arrow(ws []widget, at int, k ebiten.Key) {
	if at < 0 || !g.showFocus {
		// Start from the widget under the mouse, or else the first that
		// isn't a small tool in a corner.
		pick := slices.IndexFunc(ws, func(w widget) bool { return w.id == g.hoverID && !w.off })
		if at >= 0 {
			pick = at
		}
		if pick < 0 {
			pick = slices.IndexFunc(ws, func(w widget) bool { return w.kind != tool && !w.off })
		}
		if pick >= 0 {
			g.focus, g.showFocus = ws[pick].id, true
		}
		return
	}
	var spots []pt
	for _, w := range ws {
		spots = append(spots, pt{w.x + w.w/2, w.y + w.h/2})
	}
	if i := nearest(spots, at, k, func(i int) bool { return !ws[i].off }); i >= 0 {
		g.focus = ws[i].id
	}
}

// nearest finds the closest spot in the direction of an arrow key, or -1.
func nearest(spots []pt, from int, k ebiten.Key, ok func(int) bool) int {
	best, score := -1, math.Inf(1)
	for i, q := range spots {
		dx, dy := q.x-spots[from].x, q.y-spots[from].y
		switch k {
		case ebiten.KeyUp:
			dy = -dy
		case ebiten.KeyLeft:
			dx, dy = dy, -dx
		case ebiten.KeyRight:
			dx, dy = dy, dx
		}
		if i == from || dy < 1 || !ok(i) {
			continue
		}
		if s := dy + 2.5*math.Abs(dx); s < score {
			best, score = i, s
		}
	}
	return best
}

// Draw paints the game. The image must have the size given to Resize.
func (g *Game) Draw(img *ebiten.Image) {
	img.Fill(room)
	c := &canvas{img: img, scale: g.scale, alpha: 1}
	from := len(g.stack) - 1
	if _, over := g.top().(overlay); over {
		from--
	}
	for i := max(0, from); i < len(g.stack); i++ {
		s := g.stack[i]
		c.alpha, c.dy = 1, 0
		if i == len(g.stack)-1 {
			t := ease(g.age / 14)
			if !g.store.Settings.ReduceMotion {
				c.dy = 10 * (1 - t)
			}
			if _, over := s.(overlay); over {
				c.box(-20, -20, g.w+40, g.h+40, 0, fade(hex(0x081718), 0.62*t))
			}
			c.alpha = t
		}
		s.draw(g, c)
		if i == len(g.stack)-1 {
			ws := s.widgets(g)
			for k := range ws {
				g.drawWidget(c, &ws[k])
			}
			g.glow.flush(c)
		}
	}
	c.alpha, c.dy = 1, 0
	if a := min(g.noticeAge/12, (480-g.noticeAge)/30); g.notice != "" && a > 0 {
		c.alpha = clamp01(a)
		w := textWidth(g.notice, 16, sans) + 44
		c.box(g.w/2-w/2, g.h-64, w, 42, 8, chalk)
		c.text(g.notice, g.w/2, g.h-37.5, 16, sans, center, hex(0x1B2A28))
	}
}

// overlay marks screens that lie over the one below.
type overlay interface{ overlay() }
