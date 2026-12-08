//go:build !ebitenginevmguest

package sound

import (
	"bytes"

	"github.com/ebitengine/oto/v3"
)

// output sends sound to the computer's speakers. It doesn't go through the
// engine's audio package, because that ends the game when a computer has no
// working sound. Here it only means silence.
type output struct {
	ctx     *oto.Context // nil if there is no sound
	playing []*oto.Player
}

func newOutput() *output {
	ctx, _, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate: Rate, ChannelCount: 2, Format: oto.FormatFloat32LE, ApplicationName: "Glint"})
	if err != nil {
		return &output{}
	}
	return &output{ctx: ctx}
}

func (o *output) play(clip []byte, volume float64) {
	if o.ctx == nil {
		return
	}
	if o.ctx.Err() != nil { // it never recovers from this
		o.ctx, o.playing = nil, nil
		return
	}
	// A player stops when nothing refers to it, so keep the ones still sounding.
	still := o.playing[:0]
	for _, p := range o.playing {
		if p.IsPlaying() {
			still = append(still, p)
		}
	}
	clear(o.playing[len(still):])
	p := o.ctx.NewPlayer(bytes.NewReader(clip))
	p.SetVolume(volume)
	p.Play()
	o.playing = append(still, p)
}
