//go:build ebitenginevmguest

package sound

import "github.com/hajimehoshi/ebiten/v2/audio"

// output hands sound to the engine, which passes it to the end-to-end test
// instead of the speakers.
type output struct{ ctx *audio.Context }

func newOutput() *output { return &output{audio.NewContext(Rate)} }

func (o *output) play(clip []byte, volume float64) {
	p := o.ctx.NewPlayerF32FromBytes(clip)
	p.SetVolume(volume)
	p.Play()
}
