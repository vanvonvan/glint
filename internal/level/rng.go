package level

// rng is SplitMix64. The daily puzzle must be the same on every machine and
// with every Go version, so it can't depend on the standard library's choices.
type rng struct{ state uint64 }

func newRNG(seed uint64) *rng { return &rng{seed} }

func (r *rng) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// intn returns a number from 0 up to but not including n.
func (r *rng) intn(n int) int { return int(r.next() % uint64(n)) }

// between returns a number from lo to hi, including both.
func (r *rng) between(lo, hi int) int { return lo + r.intn(hi-lo+1) }
