//go:build !amd64 || !gc || purego
// +build !amd64 !gc purego

package bitset

func pext(w, m uint64) uint64 { return pextGo(w, m) }
func pdep(w, m uint64) uint64 { return pdepGo(w, m) }
