// Package ui is everything the player sees and touches.
package ui

import (
	"bytes"
	"embed"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/vanvonvan/glint/internal/optics"
)

// The look is an instrument maker's optical bench: slate green, brass and
// chalk. The only strong colours on screen are the light's.
var (
	room      = hex(0x12292A)
	roomLight = hex(0x1B3A3A)
	bench     = hex(0x0B1D1F)
	benchEdge = hex(0x2A4A49)
	hole      = hex(0x1A3435)
	steel     = hex(0x3E5F5D)
	silver    = hex(0xDCE8E2)
	brass     = hex(0xC99A4B)
	brassDark = hex(0x7C5A28)
	brassPale = hex(0xF0D08C)
	chalk     = hex(0xEFE8D6)
	muted     = hex(0x9DB0A8)
)

// lightColors is what each mix of light looks like, indexed by optics.Color.
var lightColors = [8]color.NRGBA{
	optics.Dark: hex(0x000000), optics.Red: hex(0xFF4A3D), optics.Green: hex(0x3DDC6B),
	optics.Blue: hex(0x3F7BFF), optics.Yellow: hex(0xFFD23F), optics.Cyan: hex(0x4FE3F0),
	optics.Magenta: hex(0xF25CD0), optics.White: hex(0xFFF6E5),
}

func hex(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func fade(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(float64(c.A)*clamp01(a) + 0.5)
	return c
}

func mix(a, b color.NRGBA, t float64) color.NRGBA {
	t = clamp01(t)
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.NRGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), m(a.A, b.A)}
}

func clamp01(t float64) float64 { return min(1, max(0, t)) }

// ease runs from 0 to 1, starting fast and settling gently.
func ease(t float64) float64 {
	t = 1 - clamp01(t)
	return 1 - t*t*t
}

//go:embed fonts/*.ttf
var fontFiles embed.FS

type font int

const (
	serif font = iota // names and titles
	sans              // everything else
	bold
)

var fontSources = func() (out [3]*text.GoTextFaceSource) {
	for i, name := range []string{"YoungSerif-Regular", "InstrumentSans-Regular", "InstrumentSans-Bold"} {
		raw, err := fontFiles.ReadFile("fonts/" + name + ".ttf")
		if err == nil {
			out[i], err = text.NewGoTextFaceSource(bytes.NewReader(raw))
		}
		if err != nil {
			panic(err) // the fonts are built in, so the tests rule this out
		}
	}
	return out
}()
