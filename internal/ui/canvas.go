package ui

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The design is laid out in units on a canvas at least this large. The scale
// follows the window, and everything is drawn at the screen's resolution.
const (
	minW = 960
	minH = 680
)

// canvas draws in design units onto an image.
type canvas struct {
	img   *ebiten.Image
	scale float64
	alpha float64 // fades everything drawn
	dx    float64 // moves everything drawn
	dy    float64
}

// view returns the scale and the size in design units for a screen in pixels.
func view(pw, ph float64) (scale, w, h float64) {
	scale = min(pw/minW, ph/minH)
	return scale, pw / scale, ph / scale
}

type pt struct{ x, y float64 }

func (c *canvas) px(x, y float64) (float32, float32) {
	return float32((x + c.dx) * c.scale), float32((y + c.dy) * c.scale)
}

func (c *canvas) opts(col color.NRGBA) *vector.DrawPathOptions {
	o := &vector.DrawPathOptions{AntiAlias: true}
	o.ColorScale.ScaleWithColor(fade(col, c.alpha))
	return o
}

func (c *canvas) fill(p *vector.Path, col color.NRGBA) {
	if col.A > 0 {
		vector.FillPath(c.img, p, nil, c.opts(col))
	}
}

func (c *canvas) stroke(p *vector.Path, w float64, col color.NRGBA) {
	if col.A > 0 {
		vector.StrokePath(c.img, p, &vector.StrokeOptions{Width: float32(w * c.scale),
			LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}, c.opts(col))
	}
}

func (c *canvas) arcPath(x, y, r, from, to float64) *vector.Path {
	p := &vector.Path{}
	cx, cy := c.px(x, y)
	p.Arc(cx, cy, float32(r*c.scale), float32(from), float32(to), vector.Clockwise)
	return p
}

func (c *canvas) circlePath(x, y, r float64) *vector.Path {
	p := c.arcPath(x, y, r, 0, 2*math.Pi)
	p.Close()
	return p
}

func (c *canvas) disc(x, y, r float64, col color.NRGBA)    { c.fill(c.circlePath(x, y, r), col) }
func (c *canvas) ring(x, y, r, w float64, col color.NRGBA) { c.stroke(c.circlePath(x, y, r), w, col) }
func (c *canvas) arc(x, y, r, from, to, w float64, col color.NRGBA) {
	c.stroke(c.arcPath(x, y, r, from, to), w, col)
}

func (c *canvas) polyPath(closed bool, pts ...pt) *vector.Path {
	p := &vector.Path{}
	for i, q := range pts {
		if x, y := c.px(q.x, q.y); i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	if closed {
		p.Close()
	}
	return p
}

// roundPath is a closed polygon with rounded corners.
func (c *canvas) roundPath(r float64, pts ...pt) *vector.Path {
	p := &vector.Path{}
	n := len(pts)
	mid := func(a, b pt) pt { return pt{(a.x + b.x) / 2, (a.y + b.y) / 2} }
	m := mid(pts[n-1], pts[0])
	p.MoveTo(c.px(m.x, m.y))
	for i := range pts {
		x1, y1 := c.px(pts[i].x, pts[i].y)
		m := mid(pts[i], pts[(i+1)%n])
		x2, y2 := c.px(m.x, m.y)
		p.ArcTo(x1, y1, x2, y2, float32(r*c.scale))
	}
	p.Close()
	return p
}

func (c *canvas) line(x1, y1, x2, y2, w float64, col color.NRGBA) {
	c.stroke(c.polyPath(false, pt{x1, y1}, pt{x2, y2}), w, col)
}

func (c *canvas) boxPath(x, y, w, h, r float64) *vector.Path {
	return c.roundPath(min(r, w/2, h/2), pt{x, y}, pt{x + w, y}, pt{x + w, y + h}, pt{x, y + h})
}

func (c *canvas) box(x, y, w, h, r float64, col color.NRGBA) { c.fill(c.boxPath(x, y, w, h, r), col) }
func (c *canvas) frame(x, y, w, h, r, lw float64, col color.NRGBA) {
	c.stroke(c.boxPath(x, y, w, h, r), lw, col)
}

// turned maps points given around a centre, in cells, to design units.
type turned struct{ x, y, size, sin, cos float64 }

func turnedBy(x, y, size, angle float64) turned {
	return turned{x, y, size, math.Sin(angle), math.Cos(angle)}
}

func (t turned) at(x, y float64) pt {
	return pt{t.x + (x*t.cos-y*t.sin)*t.size, t.y + (x*t.sin+y*t.cos)*t.size}
}

func (t turned) rect(x1, y1, x2, y2 float64) []pt {
	return []pt{t.at(x1, y1), t.at(x2, y1), t.at(x2, y2), t.at(x1, y2)}
}

type align int

const (
	left align = iota
	center
	right
)

// text draws one line with its baseline at y.
func (c *canvas) text(s string, x, y, size float64, f font, a align, col color.NRGBA) {
	s = curly(s)
	face := &text.GoTextFace{Source: fontSources[f], Size: size * c.scale}
	o := &text.DrawOptions{}
	o.PrimaryAlign = text.Align(a)
	px, py := c.px(x, y)
	// Whole pixels keep still text as sharp as it can be.
	o.GeoM.Translate(math.Round(float64(px)), math.Round(float64(py)-face.Metrics().HAscent))
	o.ColorScale.ScaleWithColor(fade(col, c.alpha))
	text.Draw(c.img, s, face, o)
}

// curly sets apostrophes the way a printer would.
func curly(s string) string { return strings.ReplaceAll(s, "'", "’") }

func textWidth(s string, size float64, f font) float64 {
	// Measured large, so that the layout is the same at every window size.
	return text.Advance(curly(s), &text.GoTextFace{Source: fontSources[f], Size: 100}) * size / 100
}

//go:embed light.kage
var lightSource []byte

// glow collects beams of light and draws them all at once.
type glow struct {
	shader *ebiten.Shader
	layer  *ebiten.Image
	verts  []ebiten.Vertex
	index  []uint32
}

// add queues a beam between two points, dimmed by strength.
func (g *glow) add(c *canvas, a, b pt, cell, strength float64, col color.NRGBA) {
	g.queue(c, a, b, cell, strength, strength, col)
}

// halo queues a soft round glow without a bright core.
func (g *glow) halo(c *canvas, m pt, size, strength float64, col color.NRGBA) {
	g.queue(c, m, m, size, strength, 0, col)
}

func (g *glow) queue(c *canvas, a, b pt, cell, strength, core float64, col color.NRGBA) {
	if strength < 0.004 {
		return
	}
	ax, ay := c.px(a.x, a.y)
	bx, by := c.px(b.x, b.y)
	length := math.Hypot(float64(bx-ax), float64(by-ay))
	ux, uy := 1.0, 0.0
	if length > 0 {
		ux, uy = float64(bx-ax)/length, float64(by-ay)/length
	}
	size := cell * c.scale
	m := size * 0.9
	base := uint32(len(g.verts))
	for _, k := range [4]pt{{-m, -m}, {length + m, -m}, {length + m, m}, {-m, m}} {
		g.verts = append(g.verts, ebiten.Vertex{
			DstX: ax + float32(k.x*ux-k.y*uy), DstY: ay + float32(k.x*uy+k.y*ux),
			ColorR: float32(float64(col.R) / 255 * strength), ColorG: float32(float64(col.G) / 255 * strength),
			ColorB: float32(float64(col.B) / 255 * strength), ColorA: float32(core),
			Custom0: float32(k.x), Custom1: float32(k.y), Custom2: float32(length), Custom3: float32(size),
		})
	}
	g.index = append(g.index, base, base+1, base+2, base, base+2, base+3)
}

// brightest keeps the stronger of two lights, so beams join without seams.
var brightest = ebiten.Blend{
	BlendFactorSourceRGB: ebiten.BlendFactorOne, BlendFactorSourceAlpha: ebiten.BlendFactorOne,
	BlendFactorDestinationRGB: ebiten.BlendFactorOne, BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB: ebiten.BlendOperationMax, BlendOperationAlpha: ebiten.BlendOperationMax,
}

// flush adds the queued light to the canvas.
func (g *glow) flush(c *canvas) {
	if len(g.index) == 0 {
		return
	}
	if g.shader == nil {
		s, err := ebiten.NewShader(lightSource)
		if err != nil {
			panic(err) // built in, so the tests rule this out
		}
		g.shader = s
	}
	size := c.img.Bounds()
	if g.layer == nil || g.layer.Bounds().Dx() != size.Dx() || g.layer.Bounds().Dy() != size.Dy() {
		if g.layer != nil {
			g.layer.Deallocate()
		}
		g.layer = ebiten.NewImage(size.Dx(), size.Dy())
	}
	// Only touch the part of the screen the light reaches.
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, v := range g.verts {
		x0, y0 = min(x0, float64(v.DstX)), min(y0, float64(v.DstY))
		x1, y1 = max(x1, float64(v.DstX)), max(y1, float64(v.DstY))
	}
	r := image.Rect(int(x0)-1, int(y0)-1, int(x1)+2, int(y1)+2).Intersect(size)
	if !r.Empty() {
		part := g.layer.SubImage(r).(*ebiten.Image)
		part.Clear()
		part.DrawTrianglesShader32(g.verts, g.index, g.shader, &ebiten.DrawTrianglesShaderOptions{Blend: brightest})
		o := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
		o.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
		o.ColorScale.ScaleAlpha(float32(c.alpha))
		c.img.DrawImage(part, o)
	}
	g.verts, g.index = g.verts[:0], g.index[:0]
}
