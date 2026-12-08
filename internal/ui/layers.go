package ui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/optics"
)

// layers keeps a board's drawing between frames. Drawing shapes is slow, so
// only the cells that look different from the last frame are painted again.
type layers struct {
	bench, under, over *ebiten.Image // below the light, and above it
	looks              []look
	size, scale        float64
	ox, oy             float64 // the corner of the images, in design units
	shift              pt      // from that corner to the board's
}

// look is everything that decides how a cell is drawn, apart from the light.
type look struct {
	piece                           optics.Piece
	angle, hover, lit, flare, shake int
	pulse                           int
	ring                            optics.Color
	cursor, hint                    bool
}

func (v *boardView) look(i int) look {
	q := func(x float64) int { return int(math.Round(x * 400)) }
	c, p := &v.cells[i], v.board.Cells[i]
	l := look{piece: p, hover: q(c.hover), lit: q(c.lit), flare: q(c.flare), shake: q(v.shake(i) / v.size),
		cursor: v.cursor == i, hint: v.hint == i}
	if p.Kind == optics.Mirror || p.Kind == optics.Splitter {
		l.angle = q(c.angle)
	}
	if p.Kind == optics.Crystal {
		l.ring = v.wrongLight(i)
	}
	if l.hint {
		l.pulse = q(v.pulse())
	}
	return l
}

// refresh brings the layers up to date for a canvas.
func (v *boardView) refresh(c *canvas) {
	l := &v.layers
	margin := v.size * 0.4
	if l.bench == nil || l.size != v.size || l.scale != c.scale {
		for _, img := range []*ebiten.Image{l.bench, l.under, l.over} {
			if img != nil {
				img.Deallocate()
			}
		}
		w := int((float64(v.board.W)*v.size+2*margin)*c.scale) + 2
		h := int((float64(v.board.H)*v.size+2*margin)*c.scale) + 2
		l.bench, l.under, l.over = ebiten.NewImage(w, h), ebiten.NewImage(w, h), ebiten.NewImage(w, h)
		l.size, l.scale, l.looks = v.size, c.scale, nil
	}
	// The images start on a whole pixel, so that they stay sharp.
	ox := math.Floor((v.x-margin)*c.scale) / c.scale
	oy := math.Floor((v.y-margin)*c.scale) / c.scale
	on := func(img *ebiten.Image) *canvas { return &canvas{img: img, scale: c.scale, alpha: 1, dx: -ox, dy: -oy} }
	// Moving the board by part of a pixel changes how its edges fall.
	if shift := (pt{v.x - ox, v.y - oy}); l.looks == nil || shift != l.shift {
		l.shift = shift
		l.under.Clear()
		l.over.Clear()
		l.bench.Clear()
		v.drawBench(on(l.bench))
		l.looks = make([]look, len(v.cells))
		for i := range l.looks {
			l.looks[i].angle = math.MinInt // unlike any real look
		}
	}
	l.ox, l.oy = ox, oy
	under, over := on(l.under), on(l.over)
	for i, p := range v.board.Cells {
		now := v.look(i)
		if now == l.looks[i] {
			continue
		}
		l.looks[i] = now
		m := v.middle(i)
		x0, y0 := under.px(m.x-v.size/2, m.y-v.size/2)
		x1, y1 := under.px(m.x+v.size/2, m.y+v.size/2)
		r := image.Rect(round(x0), round(y0), round(x1), round(y1))
		l.under.SubImage(r).(*ebiten.Image).Clear()
		l.over.SubImage(r).(*ebiten.Image).Clear()
		v.drawMount(under, i, p)
		v.drawPiece(over, i, p)
	}
}

func round(x float32) int { return int(math.Round(float64(x))) }

// paste puts a layer on the canvas.
func (v *boardView) paste(c *canvas, img *ebiten.Image) {
	o := &ebiten.DrawImageOptions{}
	x, y := c.px(v.layers.ox, v.layers.oy)
	o.GeoM.Translate(math.Round(float64(x)), math.Round(float64(y)))
	o.ColorScale.ScaleAlpha(float32(c.alpha))
	c.img.DrawImage(img, o)
}

func (v *boardView) draw(c *canvas) {
	v.refresh(c)
	v.paste(c, v.layers.bench)
	v.paste(c, v.layers.under)
	v.drawLight(c)
	v.paste(c, v.layers.over)
	v.drawFlare(c)
}

// free gives back the memory of the layers.
func (v *boardView) free() {
	for _, img := range []*ebiten.Image{v.layers.bench, v.layers.under, v.layers.over, v.glow.layer} {
		if img != nil {
			img.Deallocate()
		}
	}
	v.layers, v.glow.layer = layers{}, nil
}

// picture paints a settled board once, for lists with many boards. The margin
// leaves room for the glow.
type picture struct {
	img   *ebiten.Image
	scale float64
}

const pictureMargin = 24

// stale reports whether the board is needed to paint the picture again.
func (p *picture) stale(c *canvas) bool { return p.img == nil || p.scale != c.scale }

func (p *picture) draw(c *canvas, v *boardView, x, y, side float64) {
	if p.stale(c) {
		if p.img != nil {
			p.img.Deallocate()
		}
		n := int((side+2*pictureMargin)*c.scale) + 1
		p.img, p.scale = ebiten.NewImage(n, n), c.scale
		v.place(side/2+pictureMargin, side/2+pictureMargin, side)
		v.draw(&canvas{img: p.img, scale: c.scale, alpha: 1})
		v.free()
	}
	o := &ebiten.DrawImageOptions{}
	px, py := c.px(x-side/2-pictureMargin, y-side/2-pictureMargin)
	o.GeoM.Translate(math.Round(float64(px)), math.Round(float64(py)))
	o.ColorScale.ScaleAlpha(float32(c.alpha))
	c.img.DrawImage(p.img, o)
}
