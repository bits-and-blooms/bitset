//go:build amd64 && gc && !purego
// +build amd64,gc,!purego

package bitset

func cpuid(leaf uint32) (a, b, c, d uint32)
func pextBMI2(w, m uint64) uint64
func pdepBMI2(w, m uint64) uint64

var useBMI2 = hasBMI2()

func hasBMI2() bool {
	maxLeaf, b, c, d := cpuid(0)
	if maxLeaf < 7 {
		return false
	}
	// The vendor ID is in EBX, EDX, ECX order.
	switch {
	case b == 0x756e6547 && d == 0x49656e69 && c == 0x6c65746e: // GenuineIntel
	case b == 0x68747541 && d == 0x69746e65 && c == 0x444d4163: // AuthenticAMD
		// Before Zen 3, PEXT and PDEP are microcoded and slow.
		signature, _, _, _ := cpuid(1)
		family := signature >> 8 & 0xf
		if family == 0xf {
			family += signature >> 20 & 0xff
		}
		if family < 0x19 {
			return false
		}
	default:
		return false
	}
	_, features, _, _ := cpuid(7)
	return features&(1<<8) != 0
}

func pext(w, m uint64) uint64 {
	if useBMI2 {
		return pextBMI2(w, m)
	}
	return pextGo(w, m)
}

func pdep(w, m uint64) uint64 {
	if useBMI2 {
		return pdepBMI2(w, m)
	}
	return pdepGo(w, m)
}
