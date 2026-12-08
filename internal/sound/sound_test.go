package sound

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestEverySoundIsClean(t *testing.T) {
	for id := ID(0); id < count; id++ {
		clips := render(id)
		if len(clips) == 0 {
			t.Errorf("sound %d doesn't exist", id)
		}
		for v, buf := range clips {
			peak, jump, energy := 0.0, 0.0, 0.0
			for i, s := range buf {
				if math.IsNaN(s) {
					t.Fatalf("sound %d/%d breaks down at sample %d", id, v, i)
				}
				peak = max(peak, math.Abs(s))
				energy += s * s
				if i > 0 {
					jump = max(jump, math.Abs(s-buf[i-1]))
				}
			}
			if peak > 0.6 || peak < 0.1 {
				t.Errorf("sound %d/%d peaks at %.2f", id, v, peak)
			}
			// A start or end away from zero is heard as a crackle.
			if math.Abs(buf[0]) > 0.02 || math.Abs(buf[len(buf)-1]) > 0.001 {
				t.Errorf("sound %d/%d starts at %.3f and ends at %.3f", id, v, buf[0], buf[len(buf)-1])
			}
			if jump > 0.35 || energy == 0 {
				t.Errorf("sound %d/%d: largest jump %.2f, energy %.2f", id, v, jump, energy)
			}
		}
	}
}

// pitch finds the strongest of some frequencies in a sound.
func pitch(buf []float64, among []float64) int {
	best, most := -1, 0.0
	for k, f := range among {
		var re, im float64
		for i, s := range buf {
			a := 2 * math.Pi * f * float64(i) / Rate
			re += s * math.Cos(a)
			im += s * math.Sin(a)
		}
		if p := re*re + im*im; p > most {
			best, most = k, p
		}
	}
	return best
}

func TestChimesPlayTheChord(t *testing.T) {
	for i, buf := range render(Chime) {
		if got := pitch(buf, chord[:]); got != i {
			t.Errorf("chime %d sounds like note %d", i, got)
		}
	}
}

func TestTurnsVary(t *testing.T) {
	if n := len(render(Turn)); n != variants {
		t.Errorf("%d versions of a turn, want %d", n, variants)
	}
}

func TestEncode(t *testing.T) {
	raw := encode([]float64{0.5, -0.25})
	want := []float32{0.5, 0.5, -0.25, -0.25}
	if len(raw) != 16 {
		t.Fatalf("%d bytes, want 16", len(raw))
	}
	for i, w := range want {
		if got := math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:])); got != w {
			t.Errorf("value %d = %v, want %v", i, got, w)
		}
	}
}

func TestVolumeIsLimited(t *testing.T) {
	s := &Speaker{}
	for in, want := range map[float64]float64{-1: 0, 0.4: 0.4, 3: 1} {
		if s.SetVolume(in); s.volume != want {
			t.Errorf("volume %v became %v", in, s.volume)
		}
	}
	s.SetVolume(0)
	s.Play(Turn, 0) // silent, so it must not need a sound device
}

func TestNoSoundDevice(t *testing.T) {
	s := &Speaker{out: &output{}, volume: 1}
	for id := ID(0); id < count; id++ {
		s.clips[id] = [][]byte{encode([]float64{0.5})}
		s.Play(id, 3) // must be silent, not fail
	}
}
