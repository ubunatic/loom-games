package nativehud

// mt19937 reproduces Python 3's random.Random (MT19937) for deterministic
// HUD grain and bevel noise matching the approved five-state sheet.
type mt19937 struct {
	mt    [624]uint32
	index int
}

func newMT19937(seed int64) *mt19937 {
	m := &mt19937{}
	m.seed(seed)
	return m
}

func (m *mt19937) seed(s int64) {
	var key uint32
	if s < 0 {
		key = uint32(-s)
	} else {
		key = uint32(s)
	}
	m.initByArray([]uint32{key})
}

func (m *mt19937) initGenrand(s uint32) {
	m.mt[0] = s
	for i := 1; i < 624; i++ {
		m.mt[i] = 1812433253*(m.mt[i-1]^(m.mt[i-1]>>30)) + uint32(i)
	}
	m.index = 624
}

func (m *mt19937) initByArray(initKey []uint32) {
	m.initGenrand(19650218)
	i, j := 1, 0
	k := 624
	if len(initKey) > k {
		k = len(initKey)
	}
	for ; k > 0; k-- {
		m.mt[i] = (m.mt[i] ^ ((m.mt[i-1] ^ (m.mt[i-1] >> 30)) * 1664525)) + initKey[j] + uint32(j)
		i++
		j++
		if i >= 624 {
			m.mt[0] = m.mt[623]
			i = 1
		}
		if j >= len(initKey) {
			j = 0
		}
	}
	for k = 623; k > 0; k-- {
		m.mt[i] = (m.mt[i] ^ ((m.mt[i-1] ^ (m.mt[i-1] >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= 624 {
			m.mt[0] = m.mt[623]
			i = 1
		}
	}
	m.mt[0] = 0x80000000
}

func (m *mt19937) genrandUint32() uint32 {
	if m.index >= 624 {
		m.twist()
	}
	y := m.mt[m.index]
	m.index++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

func (m *mt19937) twist() {
	mag01 := [2]uint32{0x0, 0x9908b0df}
	const upperMask = 0x80000000
	const lowerMask = 0x7fffffff
	var y uint32
	kk := 0
	for ; kk < 624-397; kk++ {
		y = (m.mt[kk] & upperMask) | (m.mt[kk+1] & lowerMask)
		m.mt[kk] = m.mt[kk+397] ^ (y >> 1) ^ mag01[y&0x1]
	}
	for ; kk < 624-1; kk++ {
		y = (m.mt[kk] & upperMask) | (m.mt[kk+1] & lowerMask)
		m.mt[kk] = m.mt[kk+(397-624)] ^ (y >> 1) ^ mag01[y&0x1]
	}
	y = (m.mt[623] & upperMask) | (m.mt[0] & lowerMask)
	m.mt[623] = m.mt[397-1] ^ (y >> 1) ^ mag01[y&0x1]
	m.index = 0
}

// random matches Python's random.random() (53-bit resolution float in [0, 1)).
func (m *mt19937) random() float64 {
	a := m.genrandUint32() >> 5
	b := m.genrandUint32() >> 6
	return (float64(a)*67108864.0 + float64(b)) * (1.0 / 9007199254740992.0)
}

func (m *mt19937) uniform(a, b float64) float64 {
	return a + (b-a)*m.random()
}

// randint matches Python's random.randint(a, b) for small ranges (n <= 2^32).
func (m *mt19937) randint(a, b int) int {
	n := uint32(b - a + 1)
	if n <= 1 {
		return a
	}
	k := 32
	for x := n; x > 0; x >>= 1 {
		k--
	}
	bits := 32 - k
	for {
		r := m.genrandUint32() >> uint(32-bits)
		if r < n {
			return a + int(r)
		}
	}
}
