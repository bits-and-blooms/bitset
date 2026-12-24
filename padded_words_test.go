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

// The words beyond the length must not affect any operation.
func TestFromWithLengthIgnoresPaddingWords(t *testing.T) {
	padded := func() *BitSet {
		return FromWithLength(10, []uint64{0b0000000101, 0xffffffffffffffff, 0xffffffffffffffff})
	}
	want := New(10).Set(0).Set(2)
	other := New(20).Set(0)

	b := padded()
	if !b.Equal(want) || !want.Equal(b) || !want.IsSuperSet(b) {
		t.Errorf("got %v, want %v", b, want)
	}
	if b.Len() != 10 || b.Count() != 2 || len(b.Words()) != 1 {
		t.Errorf("Len %d, Count %d, %d words, want 10, 2, 1", b.Len(), b.Count(), len(b.Words()))
	}
	if i, ok := b.NextSet(3); ok {
		t.Errorf("NextSet(3) found bit %d", i)
	}
	if r := b.Rank(100); r != 2 {
		t.Errorf("Rank(100) = %d, want 2", r)
	}
	empty := FromWithLength(10, []uint64{0, 1})
	if empty.Any() || !empty.None() {
		t.Error("a padding word makes an empty set look non-empty")
	}

	cardinalities := []struct {
		name      string
		got, want uint
	}{
		{"DifferenceCardinality", b.DifferenceCardinality(other), 1},
		{"IntersectionCardinality", b.IntersectionCardinality(other), 1},
		{"UnionCardinality", b.UnionCardinality(other), 2},
		{"UnionCardinality (argument)", New(10).UnionCardinality(b), 2},
		{"SymmetricDifferenceCardinality", b.SymmetricDifferenceCardinality(other), 1},
	}
	for _, c := range cardinalities {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
		}
	}

	inPlace := []struct {
		name string
		op   func(b, compare *BitSet)
		want uint
	}{
		{"InPlaceUnion", (*BitSet).InPlaceUnion, 2},
		{"InPlaceIntersection", (*BitSet).InPlaceIntersection, 1},
		{"InPlaceDifference", (*BitSet).InPlaceDifference, 1},
		{"InPlaceSymmetricDifference", (*BitSet).InPlaceSymmetricDifference, 1},
	}
	for _, c := range inPlace {
		x := padded()
		c.op(x, other)
		if x.Count() != c.want {
			t.Errorf("%s on a padded set: Count %d, want %d", c.name, x.Count(), c.want)
		}
	}
	x := New(10).Set(0)
	x.InPlaceUnion(padded())
	if x.Count() != 2 {
		t.Errorf("InPlaceUnion with a padded argument: Count %d, want 2", x.Count())
	}
	x = New(10).Set(0)
	x.InPlaceSymmetricDifference(padded())
	if x.Count() != 1 {
		t.Errorf("InPlaceSymmetricDifference with a padded argument: Count %d, want 1", x.Count())
	}
}

// Growing the set must not bring back the bits of the padding words.
func TestFromWithLengthGrowsIntoPaddingWords(t *testing.T) {
	buf := []uint64{0b0000000101, 0xffffffffffffffff, 0xffffffffffffffff}
	b := FromWithLength(10, buf)
	b.Set(100)
	if b.Count() != 3 || !b.Test(100) {
		t.Errorf("Count %d, Test(100) %v, want 3, true", b.Count(), b.Test(100))
	}
	if &b.Words()[0] != &buf[0] {
		t.Error("the set should still use the slice of the caller")
	}
	if buf[2] != 0xffffffffffffffff {
		t.Error("a word that is not needed was modified")
	}
}
