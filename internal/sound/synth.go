package sound

import "math"

// Rate is the number of samples a second.
const Rate = 48000

// The notes of a wide major ninth chord. Any of them sound good together, so
// crystals can be lit in any order.
var chord = [...]float64{523.25, 659.26, 783.99, 987.77, 1174.66, 1318.51}

// variants is how many versions there are of the sound of turning a mirror, so
// that it doesn't get tiring.
const variants = 5

func seconds(s float64) []float64 { return make([]float64, int(s*Rate)) }

// bell adds a struck glass tone that starts after delay seconds.
func bell(buf []float64, freq, delay, decay, loud float64) {
	start := int(delay * Rate)
	for i := start; i < len(buf); i++ {
		t := float64(i-start) / Rate
		attack := 1 - math.Exp(-t*700)
		v := 0.0
		for _, p := range [...][3]float64{{1, 1, 1}, {2.003, 0.32, 1.7}, {2.76, 0.20, 2.6}, {5.40, 0.08, 5}} {
			v += p[1] * math.Exp(-t*p[2]/decay) * math.Sin(2*math.Pi*freq*p[0]*t)
		}
		buf[i] += v * attack * loud
	}
}

// click adds a short mechanical tick: a ringing body and a puff of noise.
func click(buf []float64, freq, delay, decay, loud float64) {
	start := int(delay * Rate)
	noise, last := uint32(freq)|1, 0.0
	for i := start; i < len(buf); i++ {
		t := float64(i-start) / Rate
		noise = noise*1664525 + 1013904223
		n := float64(noise)/float64(1<<31) - 1
		last += (n - last) * 0.35
		env := (1 - math.Exp(-t*2500)) * math.Exp(-t/decay)
		buf[i] += loud * env * (0.6*math.Sin(2*math.Pi*freq*t) + 0.3*math.Sin(2*math.Pi*freq*2.41*t) + 0.5*last*math.Exp(-t/0.006))
	}
}

// room adds a small, soft echo.
func room(buf []float64, wet float64) {
	dry := append([]float64(nil), buf...)
	for _, d := range [...]float64{0.0297, 0.0371, 0.0411, 0.0437} {
		n := int(d * Rate)
		line := make([]float64, n)
		low := 0.0
		for i := range buf {
			out := line[i%n]
			low += (out - low) * 0.4
			line[i%n] = dry[i] + low*0.78
			buf[i] += out * wet / 4
		}
	}
}

// finish fades the end to silence and keeps the peak at a level.
func finish(buf []float64, peak float64) []float64 {
	tail := min(len(buf), Rate/20)
	most := 0.0
	for i := range buf {
		if left := len(buf) - 1 - i; left < tail {
			buf[i] *= float64(left) / float64(tail)
		}
		most = max(most, math.Abs(buf[i]))
	}
	for i := range buf {
		buf[i] *= peak / most
	}
	return buf
}

// render computes every version of a sound, one per step.
func render(id ID) [][]float64 {
	one := func(length, peak, wet float64, f func([]float64)) []float64 {
		buf := seconds(length)
		f(buf)
		if wet > 0 {
			room(buf, wet)
		}
		return finish(buf, peak)
	}
	var out [][]float64
	switch id {
	case Turn, Undo:
		base := 620.0
		if id == Undo {
			base = 470
		}
		for v := range variants {
			f := base * math.Pow(2, float64([...]int{0, 2, -1, 3, 1}[v])/12)
			out = append(out, one(0.22, 0.34, 0.25, func(b []float64) {
				click(b, f, 0, 0.018, 0.7)
				click(b, f*1.5, 0.055, 0.026, 1) // the mount snapping into place
			}))
		}
	case Chime:
		for _, f := range chord {
			out = append(out, one(1.8, 0.42, 0.5, func(b []float64) { bell(b, f, 0, 0.42, 1) }))
		}
	case Win:
		out = append(out, one(4.2, 0.55, 0.6, func(b []float64) {
			for i, f := range [...]float64{261.63, 392.00, 523.25, 659.26, 783.99, 1174.66, 1567.98} {
				bell(b, f, float64(i)*0.075, 1.15-float64(i)*0.08, 1-float64(i)*0.09)
			}
		}))
	case Press:
		out = append(out, one(0.10, 0.20, 0, func(b []float64) { click(b, 880, 0, 0.012, 1) }))
	case Refuse:
		out = append(out, one(0.20, 0.30, 0, func(b []float64) { click(b, 150, 0, 0.040, 1) }))
	case Hint:
		out = append(out, one(1.2, 0.30, 0.5, func(b []float64) {
			bell(b, chord[2], 0, 0.25, 0.8)
			bell(b, chord[4], 0.11, 0.30, 1)
		}))
	}
	return out
}
