package sound

import (
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Speaker plays the sounds through the computer's speakers.
type Speaker struct {
	ctx    *audio.Context
	clips  [count][][]byte
	volume float64
}

func NewSpeaker() *Speaker {
	s := &Speaker{ctx: audio.NewContext(Rate), volume: 1}
	for id := ID(0); id < count; id++ {
		for _, buf := range render(id) {
			s.clips[id] = append(s.clips[id], encode(buf))
		}
	}
	return s
}

// encode turns samples into what the engine plays: 32-bit floats, in stereo.
func encode(buf []float64) []byte {
	out := make([]byte, 0, len(buf)*8)
	for _, v := range buf {
		bits := math.Float32bits(float32(v))
		out = binary.LittleEndian.AppendUint32(out, bits)
		out = binary.LittleEndian.AppendUint32(out, bits)
	}
	return out
}

// Play starts a sound. Step picks a version of it, and wraps around.
func (s *Speaker) Play(id ID, step int) {
	if s.volume <= 0 {
		return
	}
	p := s.ctx.NewPlayerF32FromBytes(s.clips[id][step%len(s.clips[id])])
	p.SetVolume(s.volume)
	p.Play()
}

// SetVolume sets how loud the sounds started from now on are, from 0 to 1.
func (s *Speaker) SetVolume(v float64) { s.volume = min(1, max(0, v)) }
