package ui

import (
	"image/color"
	"math"

	"github.com/vanvonvan/glint/internal/optics"
)

// beam is the light on one half of a cell's axis, from its edge to its centre
// or back. It eases towards its target after a delay, so light appears to run.
type beam struct {
	now, target [3]float64 // red, green, blue
	wait        float64    // ticks until it starts to change
}

// cellView is what is animated about one cell.
type cellView struct {
	in, out     [4]beam // by direction of travel
	angle, spin float64 // of a mirror
	goal        float64
	lit         float64 // how brightly a crystal shines
	flare       float64 // a short burst when it starts to
	nudge       float64 // a shake, when a click does nothing
	hover       float64
}

// boardView animates and draws a board.
type boardView struct {
	board *optics.Board
	light []optics.Light
	cells []cellView
	calm  bool // reduced motion
	tick  float64
	win   float64 // rises from 0 to 1 once solved
	won   bool

	hover  int // cell under the mouse, or -1
	cursor int // cell chosen with the keyboard, or -1
	hint   int // cell a hint points at, or -1

	x, y, size float64 // place on the canvas, and the size of a cell
	glow       glow
	layers     layers
}

func leanAngle(back bool) float64 {
	if back {
		return math.Pi / 4
	}
	return -math.Pi / 4
}

func newBoardView(b *optics.Board, light []optics.Light, calm bool) *boardView {
	v := &boardView{board: b, cells: make([]cellView, len(b.Cells)), calm: calm, hover: -1, cursor: -1, hint: -1}
	for i, p := range b.Cells {
		v.cells[i].angle = leanAngle(p.Back)
		v.cells[i].goal = v.cells[i].angle
	}
	v.setLight(light, -1)
	return v
}

// place fits the bench into a square with its centre at x, y.
func (v *boardView) place(x, y, side float64) {
	v.size = side / (float64(max(v.board.W, v.board.H)) + 2*benchPad)
	v.x = x - v.size*float64(v.board.W)/2
	v.y = y - v.size*float64(v.board.H)/2
}

func (v *boardView) middle(i int) pt {
	x, y := v.board.XY(i)
	return pt{v.x + (float64(x)+0.5)*v.size, v.y + (float64(y)+0.5)*v.size}
}

// cellAt returns the cell under a point, or -1.
func (v *boardView) cellAt(x, y float64) int {
	cx, cy := int(math.Floor((x-v.x)/v.size)), int(math.Floor((y-v.y)/v.size))
	if !v.board.In(cx, cy) {
		return -1
	}
	return v.board.Index(cx, cy)
}

// turn shows a piece turning. Undo turns it back the other way.
func (v *boardView) turn(cell int, back bool, light []optics.Light) {
	if back {
		v.cells[cell].goal -= math.Pi / 2
	} else {
		v.cells[cell].goal += math.Pi / 2
	}
	v.setLight(light, cell)
	if v.hint == cell {
		v.hint = -1
	}
}

const ticksPerCell = 1.5

// setLight makes the beams change to light. New light sets off from a cell, or
// from the lamps when that is -1.
func (v *boardView) setLight(light []optics.Light, from int) {
	start := 0
	if from >= 0 {
		start = max(0, light[from].Dist)
	}
	retarget := func(b *beam, c optics.Color, dist int, extra float64) {
		next := [3]float64{float64(c & 1), float64(c >> 1 & 1), float64(c >> 2 & 1)}
		if next == b.target {
			return
		}
		b.target, b.wait = next, 0
		if c != optics.Dark && dist > start && !v.calm {
			b.wait = (float64(dist-start) + extra) * ticksPerCell
		}
	}
	for i := range v.cells {
		for d := range 4 {
			retarget(&v.cells[i].in[d], light[i].In[d], light[i].Dist, -0.5)
			retarget(&v.cells[i].out[d], light[i].Out[d], light[i].Dist, 0)
		}
	}
	v.light = light
}

// settle jumps to the end of all animations.
func (v *boardView) settle() {
	for i := range v.cells {
		c := &v.cells[i]
		c.angle, c.spin, c.flare = c.goal, 0, 0
		for d := range 4 {
			c.in[d].now, c.in[d].wait = c.in[d].target, 0
			c.out[d].now, c.out[d].wait = c.out[d].target, 0
		}
		if v.right(i) {
			c.lit = 1
		}
	}
	if v.won {
		v.win = 1
	}
}

// right reports whether the cell is a crystal in exactly the right light.
func (v *boardView) right(i int) bool {
	p := v.board.Cells[i]
	return p.Kind == optics.Crystal && v.light[i].Received() == p.Color
}

// arrived reports whether the light a crystal is due has reached it on screen.
func (v *boardView) arrived(i int) bool {
	for d := range 4 {
		if b := v.cells[i].in[d]; b.wait > 0 {
			return false
		}
	}
	return true
}

func approach(now *float64, goal, rate float64) { *now += (goal - *now) * rate }

// update advances the animation by a tick. It returns the crystals that begin
// to shine now.
func (v *boardView) update() (chimes []int) {
	v.tick++
	for i := range v.cells {
		c := &v.cells[i]
		if v.calm {
			c.angle = c.goal
		} else {
			c.spin = (c.spin + (c.goal-c.angle)*0.20) * 0.64
			c.angle += c.spin
		}
		for d := range 4 {
			for _, b := range [2]*beam{&c.in[d], &c.out[d]} {
				if b.wait > 0 {
					b.wait--
					continue
				}
				for k := range b.now {
					approach(&b.now[k], b.target[k], 0.38)
				}
			}
		}
		goal := 0.0
		if v.right(i) && v.arrived(i) {
			goal = 1
			if c.lit < 0.02 {
				c.flare = 1
				chimes = append(chimes, i)
				c.lit = 0.05
			}
		}
		approach(&c.lit, goal, 0.16)
		if goal == 0 && c.lit < 0.02 {
			c.lit = 0
		}
		approach(&c.flare, 0, 0.07)
		approach(&c.nudge, 0, 0.12)
		h := 0.0
		if v.hover == i || v.cursor == i {
			h = 1
		}
		approach(&c.hover, h, 0.3)
	}
	if v.won {
		approach(&v.win, 1, 0.05)
	} else {
		v.win = 0
	}
	return chimes
}

// allShining reports whether every crystal has been lit on screen too.
func (v *boardView) allShining() bool {
	for i, p := range v.board.Cells {
		if p.Kind == optics.Crystal && v.cells[i].lit < 0.5 {
			return false
		}
	}
	return true
}

// shade turns amounts of red, green and blue light into a screen colour, by
// blending between the eight colours of the palette.
func shade(a [3]float64) (color.NRGBA, float64) {
	peak := max(a[0], a[1], a[2])
	if peak <= 0 {
		return color.NRGBA{A: 255}, 0
	}
	var rgb [3]float64
	for m := 1; m < 8; m++ {
		w := 1.0
		for k := range 3 {
			if m>>k&1 == 1 {
				w *= a[k] / peak
			} else {
				w *= 1 - a[k]/peak
			}
		}
		c := lightColors[m]
		rgb[0] += w * float64(c.R)
		rgb[1] += w * float64(c.G)
		rgb[2] += w * float64(c.B)
	}
	return color.NRGBA{uint8(rgb[0]), uint8(rgb[1]), uint8(rgb[2]), 255}, peak
}

// benchPad is the rim around the cells, in cells.
const benchPad = 0.22

func (v *boardView) drawBench(c *canvas) {
	w, h, s := v.size*float64(v.board.W), v.size*float64(v.board.H), v.size
	pad := s * benchPad
	c.box(v.x-pad, v.y-pad+s*0.06, w+2*pad, h+2*pad, s*0.22, fade(hex(0x000000), 0.28))
	c.box(v.x-pad, v.y-pad, w+2*pad, h+2*pad, s*0.22, bench)
	c.frame(v.x-pad, v.y-pad, w+2*pad, h+2*pad, s*0.22, max(1/c.scale, s*0.018), benchEdge)
	// Threaded holes, as on a real optical bench, mark out the cells.
	for y := 0; y <= v.board.H; y++ {
		for x := 0; x <= v.board.W; x++ {
			c.disc(v.x+float64(x)*s, v.y+float64(y)*s, s*0.032, hole)
		}
	}
}

func (v *boardView) drawMount(c *canvas, i int, p optics.Piece) {
	m, s := v.middle(i), v.size
	m.x += v.shake(i)
	switch {
	case p.Kind == optics.Wall:
		c.box(m.x-s*0.40, m.y-s*0.36, s*0.80, s*0.80, s*0.09, fade(hex(0x000000), 0.35))
		c.box(m.x-s*0.40, m.y-s*0.40, s*0.80, s*0.80, s*0.09, hex(0x2B4645))
		c.box(m.x-s*0.34, m.y-s*0.34, s*0.68, s*0.68, s*0.05, hex(0x345150))
	case p.Turnable():
		hover := v.cells[i].hover
		c.disc(m.x, m.y+s*0.03, s*0.40, fade(hex(0x000000), 0.35))
		c.disc(m.x, m.y, s*0.385, mix(hex(0x16302F), hex(0x24484A), hover))
		c.ring(m.x, m.y, s*0.375, s*0.05, mix(brassDark, brass, 0.55+0.45*hover))
		c.arc(m.x, m.y, s*0.385, math.Pi*1.05, math.Pi*1.7, s*0.018, fade(brassPale, 0.55+0.45*hover))
		t := turnedBy(m.x, m.y, s, v.cells[i].angle)
		for _, side := range []float64{-1, 1} {
			q := t.at(0.375*side, 0)
			c.disc(q.x, q.y, s*0.042, brassPale)
		}
	case p.Kind == optics.Mirror || p.Kind == optics.Splitter:
		c.box(m.x-s*0.36, m.y-s*0.33, s*0.72, s*0.72, s*0.08, fade(hex(0x000000), 0.35))
		c.box(m.x-s*0.36, m.y-s*0.36, s*0.72, s*0.72, s*0.08, hex(0x1D3A3A))
		c.frame(m.x-s*0.36, m.y-s*0.36, s*0.72, s*0.72, s*0.08, s*0.02, steel)
	}
}

func (v *boardView) shake(i int) float64 {
	n := v.cells[i].nudge
	if n < 0.01 || v.calm {
		return 0
	}
	return math.Sin(v.tick*1.1) * n * v.size * 0.05
}

// How far from the centre light stops or starts, for pieces that block it.
func lightReach(k optics.Kind) float64 {
	switch k {
	case optics.Wall:
		return 0.40
	case optics.Emitter:
		return 0.30
	case optics.Crystal:
		return 0.20
	}
	return 0
}

func (v *boardView) drawLight(c *canvas) {
	for i, p := range v.board.Cells {
		m := v.middle(i)
		for d := optics.Up; d <= optics.Left; d++ {
			dx, dy := d.Delta()
			along := func(t float64) pt { return pt{m.x + float64(dx)*t*v.size, m.y + float64(dy)*t*v.size} }
			r := lightReach(p.Kind)
			if col, k := shade(v.cells[i].in[d].now); k > 0 {
				v.glow.add(c, along(-0.5), along(-r), v.size, k, col)
			}
			if col, k := shade(v.cells[i].out[d].now); k > 0 {
				end := 0.5
				if _, ok := v.board.Step(i, d); !ok {
					end = 0.5 + benchPad // light leaving the board runs to the bench's edge
				}
				v.glow.add(c, along(r), along(end), v.size, k, col)
			}
		}
	}
	for i, p := range v.board.Cells {
		if cell := &v.cells[i]; p.Kind == optics.Crystal && cell.lit > 0.02 {
			k := cell.lit * (0.85 + 0.15*v.win)
			v.glow.halo(c, v.middle(i), v.size*(2.6+1.6*cell.flare+0.7*v.win), k, lightColors[p.Color])
		}
	}
	v.glow.flush(c)
}

func (v *boardView) drawPiece(c *canvas, i int, p optics.Piece) {
	m, s := v.middle(i), v.size
	m.x += v.shake(i)
	switch p.Kind {
	case optics.Mirror, optics.Splitter:
		t := turnedBy(m.x, m.y, s, v.cells[i].angle)
		if p.Kind == optics.Mirror {
			c.fill(c.roundPath(s*0.05, t.rect(-0.33, -0.065, 0.33, 0.065)...), hex(0x243C3B))
			c.fill(c.roundPath(s*0.035, t.rect(-0.31, -0.045, 0.31, 0.045)...), silver)
			c.fill(c.roundPath(s*0.01, t.rect(-0.29, -0.008, 0.29, 0.008)...), hex(0x8DA39D))
		} else {
			c.fill(c.roundPath(s*0.05, t.rect(-0.33, -0.085, 0.33, 0.085)...), fade(hex(0xBFE3DE), 0.30))
			c.stroke(c.roundPath(s*0.05, t.rect(-0.33, -0.085, 0.33, 0.085)...), s*0.022, silver)
			for _, x := range []float64{-0.225, -0.075, 0.075, 0.225} {
				a, b := t.at(x-0.032, 0), t.at(x+0.032, 0)
				c.line(a.x, a.y, b.x, b.y, s*0.03, silver)
			}
		}
		if p.Fixed {
			for _, q := range []pt{{-0.28, -0.28}, {0.28, -0.28}, {0.28, 0.28}, {-0.28, 0.28}} {
				c.disc(m.x+q.x*s, m.y+q.y*s, s*0.042, steel)
				c.line(m.x+(q.x-0.02)*s, m.y+(q.y+0.02)*s, m.x+(q.x+0.02)*s, m.y+(q.y-0.02)*s, s*0.014, bench)
			}
		}
	case optics.Emitter:
		v.drawLamp(c, m, p)
	case optics.Filter:
		col := lightColors[p.Color]
		c.box(m.x-s*0.31, m.y-s*0.31, s*0.62, s*0.62, s*0.10, fade(col, 0.34))
		c.frame(m.x-s*0.31, m.y-s*0.31, s*0.62, s*0.62, s*0.10, s*0.05, hex(0x2E4645))
		c.frame(m.x-s*0.31, m.y-s*0.31, s*0.62, s*0.62, s*0.10, s*0.028, mix(col, chalk, 0.15))
		c.line(m.x-s*0.20, m.y-s*0.10, m.x-s*0.10, m.y-s*0.20, s*0.022, fade(chalk, 0.7))
		drawPips(c, pt{m.x + s*0.13, m.y + s*0.15}, s, p.Color, chalk)
	case optics.Prism:
		tri := []pt{{m.x, m.y - s*0.36}, {m.x + s*0.345, m.y + s*0.25}, {m.x - s*0.345, m.y + s*0.25}}
		c.fill(c.roundPath(s*0.03, tri...), fade(hex(0xCFEDE8), 0.20))
		c.stroke(c.roundPath(s*0.03, tri...), s*0.032, silver)
		mid := pt{m.x, m.y + s*0.045}
		for _, q := range tri {
			c.line(mid.x, mid.y, mid.x+(q.x-mid.x)*0.86, mid.y+(q.y-mid.y)*0.86, s*0.012, fade(silver, 0.4))
		}
	case optics.Crystal:
		v.drawCrystal(c, i, m, p)
	}
	v.drawMarks(c, i, m)
}

func (v *boardView) drawLamp(c *canvas, m pt, p optics.Piece) {
	s := v.size
	t := turnedBy(m.x, m.y, s, float64(p.Dir)*math.Pi/2-math.Pi/2)
	shadow := turnedBy(m.x, m.y+s*0.035, s, float64(p.Dir)*math.Pi/2-math.Pi/2)
	c.fill(c.roundPath(s*0.10, shadow.rect(-0.36, -0.25, 0.20, 0.25)...), fade(hex(0x000000), 0.4))
	c.fill(c.roundPath(s*0.03, t.at(0.10, -0.20), t.at(0.36, -0.13), t.at(0.36, 0.13), t.at(0.10, 0.20)), brassDark)
	c.fill(c.roundPath(s*0.10, t.rect(-0.36, -0.25, 0.20, 0.25)...), brass)
	c.stroke(c.roundPath(s*0.07, t.rect(-0.325, -0.215, 0.165, 0.215)...), s*0.014, fade(brassPale, 0.75))
	c.fill(c.roundPath(s*0.015, t.rect(0.315, -0.115, 0.37, 0.115)...), mix(lightColors[p.Color], hex(0xFFFFFF), 0.35))
	q := t.at(-0.08, 0)
	c.disc(q.x, q.y, s*0.155, hex(0x2A1F10))
	c.disc(q.x, q.y, s*0.125, lightColors[p.Color])
	drawPips(c, q, s*0.8, p.Color, hex(0x1A1408))
}

// drawPips marks a colour by the place of its dots: red at the top, green at
// the bottom left, blue at the bottom right. So colour is never the only clue.
func drawPips(c *canvas, m pt, s float64, col optics.Color, ink color.NRGBA) {
	for k, q := range [3]pt{{0, -0.075}, {-0.068, 0.045}, {0.068, 0.045}} {
		if col>>k&1 == 1 {
			c.disc(m.x+q.x*s, m.y+q.y*s, s*0.036, ink)
		}
	}
}

// wrongLight returns the light a crystal gets when that isn't its colour.
func (v *boardView) wrongLight(i int) optics.Color {
	if got := v.light[i].Received(); got != v.board.Cells[i].Color && v.arrived(i) {
		return got
	}
	return optics.Dark
}

func hexagon(m pt, r float64) []pt {
	out := make([]pt, 6)
	for k := range out {
		a := float64(k)*math.Pi/3 - math.Pi/2
		out[k] = pt{m.x + math.Cos(a)*r, m.y + math.Sin(a)*r}
	}
	return out
}

func (v *boardView) drawCrystal(c *canvas, i int, m pt, p optics.Piece) {
	s, cell := v.size, &v.cells[i]
	want, lit := lightColors[p.Color], cell.lit
	r := s * (0.35 + 0.03*cell.flare)
	outer, inner := hexagon(m, r), hexagon(m, r*0.58)
	c.fill(c.roundPath(s*0.02, hexagon(pt{m.x, m.y + s*0.035}, r)...), fade(hex(0x000000), 0.4))
	// Facets catch the light differently, brightest at the top left.
	for k := range 6 {
		tone := []float64{0.50, 0.34, 0.24, 0.30, 0.46, 0.62}[k]
		col := mix(bench, want, 0.16+tone*0.55)
		col = mix(col, mix(want, hex(0xFFFFFF), tone*0.45), lit)
		n := (k + 1) % 6
		c.fill(c.polyPath(true, outer[k], outer[n], inner[n], inner[k]), col)
	}
	c.fill(c.polyPath(true, inner...), mix(mix(bench, want, 0.36), mix(want, hex(0xFFFFFF), 0.16), lit))
	for k := range 6 {
		c.line(outer[k].x, outer[k].y, inner[k].x, inner[k].y, s*0.012, fade(mix(want, hex(0xFFFFFF), 0.4), 0.5+0.4*lit))
	}
	c.stroke(c.polyPath(true, inner...), s*0.012, fade(mix(want, hex(0xFFFFFF), 0.4), 0.6+0.4*lit))
	c.stroke(c.roundPath(s*0.02, outer...), s*0.028, mix(want, hex(0xFFFFFF), 0.25+0.6*lit))
	drawPips(c, m, s, p.Color, mix(mix(want, hex(0xFFFFFF), 0.65), mix(want, hex(0x000000), 0.72), lit))

	// Light of the wrong colour is shown as a broken ring of what arrives.
	if got := v.wrongLight(i); got != optics.Dark {
		for k := range 6 {
			a := float64(k) * math.Pi / 3
			c.arc(m.x, m.y, s*0.425, a+0.22, a+math.Pi/3-0.22, s*0.032, lightColors[got])
		}
	}
}

// pulse is the slow beat of a hint, from 0 to 1.
func (v *boardView) pulse() float64 {
	if v.calm {
		return 0.5
	}
	return 0.5 + 0.5*math.Sin(v.tick*0.09)
}

// drawMarks draws the keyboard cursor and the hint around a cell.
func (v *boardView) drawMarks(c *canvas, i int, m pt) {
	s := v.size
	if v.cursor == i {
		for k := range 4 {
			t := turnedBy(m.x, m.y, s, float64(k)*math.Pi/2)
			c.stroke(c.polyPath(false, t.at(-0.47, -0.33), t.at(-0.47, -0.47), t.at(-0.33, -0.47)), s*0.03, chalk)
		}
	}
	if v.hint == i {
		pulse := v.pulse()
		c.ring(m.x, m.y, s*(0.45+0.035*pulse), s*0.045, fade(chalk, 0.65+0.35*pulse))
	}
}

// drawFlare adds a short burst over a crystal that has just been lit.
func (v *boardView) drawFlare(c *canvas) {
	for i, p := range v.board.Cells {
		if k := v.cells[i].flare; p.Kind == optics.Crystal && k > 0.02 {
			v.glow.halo(c, v.middle(i), v.size*(1.5+2*(1-k)), k*0.8, lightColors[p.Color])
		}
	}
	v.glow.flush(c)
}
