package bitset

import "testing"

// FromWithLength documents that the backing slice may be longer than the
// number of words needed for the length. The set operations below must only
// touch the words covered by the bitset length and must not panic.

func TestComplementWithPaddedWords(t *testing.T) {
	b := FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff})

	got := b.Complement()

	if got.Len() != 10 {
		t.Fatalf("Complement length = %d, want 10", got.Len())
	}
	for i := uint(0); i < 10; i++ {
		want := i != 0 && i != 2
		if got.Test(i) != want {
			t.Fatalf("Complement bit %d = %v, want %v", i, got.Test(i), want)
		}
	}
	if got.Test(10) || got.Test(63) {
		t.Fatalf("Complement set a bit at or beyond the length")
	}
}

func TestIntersectionWithPaddedWords(t *testing.T) {
	b := FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff})
	var compare BitSet
	compare.Set(0).Set(1).Set(70)

	got := b.Intersection(&compare)

	if got.Len() != 10 {
		t.Fatalf("Intersection length = %d, want 10", got.Len())
	}
	if got.Count() != 1 || !got.Test(0) {
		t.Fatalf("Intersection = %s, want only bit 0", got)
	}
}

func TestUnionWithPaddedWords(t *testing.T) {
	b := FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff})
	var compare BitSet
	compare.Set(15)

	got := b.Union(&compare)

	if got.Len() != 16 {
		t.Fatalf("Union length = %d, want 16", got.Len())
	}
	if got.Count() != 3 || !got.Test(0) || !got.Test(2) || !got.Test(15) {
		t.Fatalf("Union = %s, want bits 0, 2 and 15", got)
	}
}

func TestSymmetricDifferenceWithPaddedWords(t *testing.T) {
	b := FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff})
	var compare BitSet
	compare.Set(0).Set(15)

	got := b.SymmetricDifference(&compare)

	if got.Len() != 16 {
		t.Fatalf("SymmetricDifference length = %d, want 16", got.Len())
	}
	if got.Count() != 2 || !got.Test(2) || !got.Test(15) || got.Test(0) {
		t.Fatalf("SymmetricDifference = %s, want bits 2 and 15 only", got)
	}
}

func TestCardinalitiesWithPaddedWords(t *testing.T) {
	newPadded := func() *BitSet {
		return FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff, 0xffffffffffffffff})
	}
	newCompare := func() *BitSet {
		var compare BitSet
		return compare.Set(0).Set(1).Set(70)
	}

	tests := []struct {
		name string
		got  func(a, b *BitSet) uint
		want func(a, b *BitSet) uint
	}{
		{"DifferenceCardinality",
			func(a, b *BitSet) uint { return a.DifferenceCardinality(b) },
			func(a, b *BitSet) uint { return a.Difference(b).Count() }},
		{"IntersectionCardinality",
			func(a, b *BitSet) uint { return a.IntersectionCardinality(b) },
			func(a, b *BitSet) uint { return a.Intersection(b).Count() }},
		{"UnionCardinality",
			func(a, b *BitSet) uint { return a.UnionCardinality(b) },
			func(a, b *BitSet) uint { return a.Union(b).Count() }},
		{"SymmetricDifferenceCardinality",
			func(a, b *BitSet) uint { return a.SymmetricDifferenceCardinality(b) },
			func(a, b *BitSet) uint { return a.SymmetricDifference(b).Count() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := tt.got(newPadded(), newCompare()), tt.want(newPadded(), newCompare()); got != want {
				t.Errorf("padded receiver: got %d, want %d", got, want)
			}
			if got, want := tt.got(newCompare(), newPadded()), tt.want(newCompare(), newPadded()); got != want {
				t.Errorf("padded argument: got %d, want %d", got, want)
			}
		})
	}
}

func TestInPlaceUnionWithPaddedWords(t *testing.T) {
	b := FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff, 0xffffffffffffffff})
	var receiver BitSet
	receiver.Set(1).Set(70)

	receiver.InPlaceUnion(b)

	if receiver.Len() != 71 {
		t.Fatalf("InPlaceUnion length = %d, want 71", receiver.Len())
	}
	if receiver.Count() != 4 || !receiver.Test(0) || !receiver.Test(1) || !receiver.Test(2) || !receiver.Test(70) {
		t.Fatalf("InPlaceUnion = %s, want bits 0, 1, 2 and 70", &receiver)
	}
}

func TestInPlaceSymmetricDifferenceWithPaddedWords(t *testing.T) {
	b := FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff, 0xffffffffffffffff})
	var receiver BitSet
	receiver.Set(0).Set(70)

	receiver.InPlaceSymmetricDifference(b)

	if receiver.Len() != 71 {
		t.Fatalf("InPlaceSymmetricDifference length = %d, want 71", receiver.Len())
	}
	if receiver.Count() != 2 || !receiver.Test(2) || !receiver.Test(70) {
		t.Fatalf("InPlaceSymmetricDifference = %s, want bits 2 and 70", &receiver)
	}
}
