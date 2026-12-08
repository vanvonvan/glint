package ui

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/optics"
)

// mixing is three overlapping discs of light with every mix named. The discs
// are kept as a picture, because the overlaps take a few steps to make.
type mixing struct {
	img   *ebiten.Image
	scale float64
}

func (m *mixing) draw(c *canvas, x, y, r float64) {
	if m.img == nil || m.scale != c.scale {
		if m.img != nil {
			m.img.Deallocate()
		}
		m.img, m.scale = paintMixing(r, c.scale), c.scale
	}
	o := &ebiten.DrawImageOptions{}
	px, py := c.px(x-r*1.8, y-r*1.8)
	o.GeoM.Translate(float64(px), float64(py))
	o.ColorScale.ScaleAlpha(float32(c.alpha))
	c.img.DrawImage(m.img, o)

	ink := hex(0x10201F)
	for _, l := range []struct {
		name   string
		dx, dy float64
		col    optics.Color
	}{
		{"Red", 0, -1.02, optics.Red}, {"Green", -0.98, 0.66, optics.Green}, {"Blue", 0.98, 0.66, optics.Blue},
		{"Yellow", -0.56, -0.22, optics.Yellow}, {"Magenta", 0.57, -0.22, optics.Magenta},
		{"Cyan", 0, 0.78, optics.Cyan}, {"White", 0, 0.10, optics.White},
	} {
		c.text(l.name, x+l.dx*r, y+l.dy*r, 13, bold, center, ink)
		drawPips(c, pt{x + l.dx*r, y + l.dy*r + 13}, 62, l.col, ink)
	}
}

// paintMixing paints each mix over the place where its discs overlap. Adding
// the palette's red and green wouldn't quite give the palette's yellow.
func paintMixing(r, scale float64) *ebiten.Image {
	side := int(r*3.6*scale) + 2
	out, layer, mask := ebiten.NewImage(side, side), ebiten.NewImage(side, side), ebiten.NewImage(side, side)
	defer layer.Deallocate()
	defer mask.Deallocate()
	on := func(img *ebiten.Image) *canvas {
		return &canvas{img: img, scale: scale, alpha: 1, dx: r * 1.8, dy: r * 1.8}
	}
	at := [3]pt{{0, -r * 0.62}, {-r * 0.58, r * 0.40}, {r * 0.58, r * 0.40}}
	// Single colours first, then the mixes on top of them.
	for _, m := range []optics.Color{optics.Red, optics.Green, optics.Blue, optics.Yellow, optics.Magenta, optics.Cyan, optics.White} {
		layer.Fill(lightColors[m])
		for k := range 3 {
			if m>>k&1 == 1 {
				mask.Clear()
				on(mask).disc(at[k].x, at[k].y, r, hex(0xFFFFFF))
				layer.DrawImage(mask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})
			}
		}
		out.DrawImage(layer, nil)
	}
	return out
}
