//go:build amd64 && gc && !purego
// +build amd64,gc,!purego

package bitset

func hasBMI2() bool
func pextBMI2(w, m uint64) uint64
func pdepBMI2(w, m uint64) uint64

var pext = pextGo
var pdep = pdepGo

func init() {
	if hasBMI2() {
		pext, pdep = pextBMI2, pdepBMI2
	}
}
