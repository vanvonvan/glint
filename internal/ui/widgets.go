package ui

import (
	"image/color"
	"math"
	"strings"
)

type kind int

const (
	row     kind = iota // a line in a menu, with the light pointing at it
	plaque              // the main button: engraved brass
	tool                // an icon with a word
	tile                // drawn by its screen
	toggle              // a row with a switch
	slider              // a row with a scale from 0 to 10
	tabItem             // a chapter in the list
)

type icon int

const (
	noIcon icon = iota
	iconBack
	iconUndo
	iconRestart
	iconHint
	iconSound
	iconMuted
	iconMenu
)

// widget is something to click. Screens describe their widgets anew each tick;
// what is animated about them is kept in Game, by id.
type widget struct {
	id         string
	kind       kind
	x, y, w, h float64
	label, sub string
	stars      int // drawn at the end of a row when showStars is set
	showStars  bool
	icon       icon
	off        bool // shown, but can't be used
	on         bool // toggle position, or the chosen tab
	value      int
	do         func()
	set        func(int)
}

func (w *widget) has(x, y float64) bool {
	return x >= w.x && x < w.x+w.w && y >= w.y && y < w.y+w.h
}

func (g *Game) drawWidget(c *canvas, w *widget) {
	hot := g.hot[w.id]
	ink := mix(muted, chalk, 0.55+0.45*hot)
	if w.off {
		ink = fade(muted, 0.55)
	}
	mid := w.y + w.h/2
	switch w.kind {
	case row, toggle, slider:
		g.drawPointer(c, w, hot)
		size := min(27, w.h*0.60)
		shift := 10 * hot
		if g.store.Settings.ReduceMotion {
			shift = 0
		}
		base := mid + size*0.34
		c.text(w.label, w.x+shift, base, size, serif, left, ink)
		end := w.x + w.w
		switch {
		case w.kind == toggle:
			t := g.knob(w.id, w.on)
			c.box(end-46, mid-12, 46, 24, 12, mix(hex(0x0E2223), brass, t))
			c.frame(end-46, mid-12, 46, 24, 12, 1.5, mix(steel, brassPale, t))
			c.disc(end-34+22*t, mid, 7.5, mix(muted, hex(0x2A1F10), t))
		case w.kind == slider:
			x0, x1 := end-sliderW, end
			at := x0 + (x1-x0)*float64(w.value)/10
			c.line(x0, mid, x1, mid, 3, steel)
			c.line(x0, mid, at, mid, 3, brass)
			for k := 0; k <= 10; k++ {
				c.line(x0+(x1-x0)*float64(k)/10, mid+11, x0+(x1-x0)*float64(k)/10, mid+14, 1.2, steel)
			}
			c.disc(at, mid, 9, mix(brass, brassPale, hot))
			c.disc(at, mid, 3.5, hex(0x2A1F10))
		case w.showStars && w.stars > 0:
			drawStars(c, end-30, mid, 8.5, w.stars, 1)
		default:
			c.text(w.sub, end, mid+5.5, 16, sans, right, mix(muted, chalk, 0.5*hot))
		}
	case plaque:
		c.box(w.x, w.y+3, w.w, w.h, 8, fade(hex(0x000000), 0.35))
		c.box(w.x, w.y, w.w, w.h, 8, mix(brass, brassPale, 0.6*hot))
		c.frame(w.x+3.5, w.y+3.5, w.w-7, w.h-7, 5, 1.2, fade(brassDark, 0.7))
		c.text(w.label, w.x+w.w/2, mid+6, 18, bold, center, hex(0x23190A))
		if g.showFocus && g.focus == w.id {
			c.frame(w.x-4, w.y-4, w.w+8, w.h+8, 11, 2, chalk)
		}
	case tool:
		if hot > 0.02 && !w.off {
			c.box(w.x, w.y, w.w, w.h, 8, fade(roomLight, hot))
		}
		if g.showFocus && g.focus == w.id {
			c.frame(w.x, w.y, w.w, w.h, 8, 2, chalk)
		}
		x := w.x + 20
		if w.label == "" {
			x = w.x + w.w/2
		}
		drawIcon(c, w.icon, x, mid, ink)
		if w.label != "" {
			c.text(w.label, w.x+38, mid+5.5, 16, sans, left, ink)
		}
	}
}

const sliderW = 190

// drawPointer is the light that points at the chosen line of a menu.
func (g *Game) drawPointer(c *canvas, w *widget, hot float64) {
	if hot < 0.02 || w.off {
		return
	}
	x, length := w.x-18, 150.0
	if _, over := g.top().(overlay); over {
		length = 62 // stay on the panel
	}
	reach := length * hot
	if g.store.Settings.ReduceMotion {
		reach = length
	}
	g.glow.add(c, pt{x - length, w.y + w.h/2}, pt{x - length + reach, w.y + w.h/2}, 46, hot, lightColors[7])
}

// drawStars draws three glints around x, the first n of them earned. grow runs
// from 0 to 1 as they appear one after the other.
func drawStars(c *canvas, x, y, r float64, n int, grow float64) {
	for k := range 3 {
		cx := x + float64(k-1)*r*2.5
		c.fill(glint(c, cx, y, r), fade(steel, 0.75))
		if k < n {
			if t := clamp01(grow*3 - float64(k)*0.8); t > 0 {
				pop := 1 + 0.5*math.Sin(min(1, t)*math.Pi)
				c.fill(glint(c, cx, y, r*ease(t)*pop), brassPale)
			}
		}
	}
}

// textLines breaks s into lines no wider than w.
func textLines(s string, w, size float64, f font) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + word)
		if line != "" && textWidth(next, size, f) > w {
			lines = append(lines, line)
			next = word
		}
		line = next
	}
	return append(lines, line)
}

// paragraph draws wrapped text and returns the baseline after the last line.
func (c *canvas) paragraph(s string, x, y, w, size float64, f font, a align, col color.NRGBA) float64 {
	for _, line := range textLines(s, w, size, f) {
		c.text(line, x, y, size, f, a, col)
		y += size * 1.42
	}
	return y
}
