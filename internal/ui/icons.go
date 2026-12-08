package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

// glint is the game's star: four points, drawn in by light.
func glint(c *canvas, x, y, r float64) *vector.Path {
	p := &vector.Path{}
	p.MoveTo(c.px(x, y-r))
	k := 0.16 * r
	for _, q := range [4][4]float64{{k, -k, r, 0}, {k, k, 0, r}, {-k, k, -r, 0}, {-k, -k, 0, -r}} {
		x1, y1 := c.px(x+q[0], y+q[1])
		x2, y2 := c.px(x+q[2], y+q[3])
		p.QuadTo(x1, y1, x2, y2)
	}
	p.Close()
	return p
}

func drawIcon(c *canvas, i icon, x, y float64, col color.NRGBA) {
	const w = 2
	lines := func(pts ...pt) {
		for k := range pts {
			pts[k].x += x
			pts[k].y += y
		}
		c.stroke(c.polyPath(false, pts...), w, col)
	}
	speaker := func() {
		c.fill(c.roundPath(0.8, pt{x - 9, y - 3.5}, pt{x - 5, y - 3.5}, pt{x, y - 8}, pt{x, y + 8}, pt{x - 5, y + 3.5}, pt{x - 9, y + 3.5}), col)
	}
	switch i {
	case iconBack:
		lines(pt{-1, -7}, pt{-8, 0}, pt{-1, 7})
		lines(pt{-8, 0}, pt{8, 0})
	case iconUndo:
		lines(pt{-3.5, -9}, pt{-8, -4.5}, pt{-3.5, 0})
		lines(pt{-8, -4.5}, pt{2, -4.5})
		c.arc(x+2, y+1, 5.5, -math.Pi/2, math.Pi/2, w, col)
		lines(pt{2, 6.5}, pt{-4, 6.5})
	case iconRestart:
		c.arc(x, y, 7.2, -2.39, math.Pi, w, col)
		lines(pt{-5.3, -4.9}, pt{-7.6, -2.6})
		lines(pt{-7.6, -7.6}, pt{-7.6, -2.6}, pt{-2.6, -2.6})
	case iconHint:
		c.arc(x, y-2.5, 6, math.Pi*0.72, math.Pi*2.28, w, col)
		lines(pt{-2.8, 5}, pt{2.8, 5})
		lines(pt{-1.6, 8.5}, pt{1.6, 8.5})
	case iconSound:
		speaker()
		c.arc(x+1, y, 5, -math.Pi/4, math.Pi/4, w, col)
		c.arc(x+1, y, 9.5, -math.Pi/4, math.Pi/4, w, col)
	case iconMuted:
		speaker()
		lines(pt{4, -3.5}, pt{11, 3.5})
		lines(pt{11, -3.5}, pt{4, 3.5})
	case iconMenu:
		for _, dy := range []float64{-5.5, 0, 5.5} {
			lines(pt{-8, dy}, pt{8, dy})
		}
	}
}
