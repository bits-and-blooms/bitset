//go:build amd64 && gc && !purego
// +build amd64,gc,!purego

package bitset

import "testing"

func TestPextPdepImplementations(t *testing.T) {
	cases := [][2]uint64{
		{0, 0}, {1, 0}, {0, ^uint64(0)}, {^uint64(0), ^uint64(0)},
		{1, 1 << 63}, {1 << 63, 1 << 63}, {0x123456789abcdef0, 0xaaaaaaaaaaaaaaaa},
	}
	for _, tc := range append(cases, generatePextTestCases(1000)...) {
		w, m := tc[0], tc[1]
		var extracted, deposited uint64
		j := 0
		for i := 0; i < 64; i++ {
			if m>>i&1 != 0 {
				extracted |= (w >> i & 1) << j
				deposited |= (w >> j & 1) << i
				j++
			}
		}
		if pextGo(w, m) != extracted || pdepGo(w, m) != deposited {
			t.Fatalf("Go extract/deposit mismatch for w=%x, m=%x", w, m)
		}
		if useBMI2 && (pextBMI2(w, m) != extracted || pdepBMI2(w, m) != deposited) {
			t.Fatalf("BMI2 extract/deposit mismatch for w=%x, m=%x", w, m)
		}
	}
}
