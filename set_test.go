package set_test

import (
	"testing"

	"github.com/markanesko/go-set"
)

func newIntSet(vals ...int) *set.Set[int] {
	return set.NewSet(vals...)
}

func assertIntSetEquals(t *testing.T, got *set.Set[int], want *set.Set[int]) {
	t.Helper()
	if !got.Equals(*want) {
		t.Fatalf("sets not equal:\n got  %v\n want %v", got, want)
	}
}

func TestNewSetAndBasicOps(t *testing.T) {
	s := set.NewSet(1, 2, 2, 3)

	if s.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", s.Len())
	}

	tests := []struct {
		val  int
		want bool
	}{
		{1, true},
		{2, true},
		{3, true},
		{4, false},
	}

	for _, tt := range tests {
		if got := s.Has(tt.val); got != tt.want {
			t.Errorf("Has(%d) = %v, want %v", tt.val, got, tt.want)
		}
	}
}

func TestZeroValueSetAdd(t *testing.T) {
	var s set.Set[int]
	s.Add(1, 2, 3)

	if s.Len() != 3 {
		t.Fatalf("Len() on zero-value-after-Add = %d, want 3", s.Len())
	}

	want := newIntSet(1, 2, 3)
	assertIntSetEquals(t, &s, want)
}

func TestAddAndRemove(t *testing.T) {
	s := set.NewSet[int]()
	s.Add(1, 2, 3)
	s.Remove(2)

	if s.Has(2) {
		t.Errorf("Has(2) = true after Remove(2), want false")
	}

	if s.Len() != 2 {
		t.Errorf("Len() = %d, want 2", s.Len())
	}
}

func TestClearAndIsEmpty(t *testing.T) {
	s := newIntSet(1, 2, 3)
	if s.IsEmpty() {
		t.Fatalf("IsEmpty() = true on non-empty set")
	}

	s.Clear()

	if !s.IsEmpty() {
		t.Fatalf("IsEmpty() = false after Clear()")
	}
	if s.Len() != 0 {
		t.Fatalf("Len() = %d after Clear(), want 0", s.Len())
	}
}

func TestDisjoint(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := newIntSet(4, 5)
	c := newIntSet(3, 4)

	if !a.Disjoint(*b) {
		t.Errorf("a and b should be disjoint")
	}
	if a.Disjoint(*c) {
		t.Errorf("a and c should NOT be disjoint")
	}
}

func TestSubsetSupersetEquals(t *testing.T) {
	a := newIntSet(1, 2)
	b := newIntSet(1, 2, 3)
	c := newIntSet(1, 2)
	d := newIntSet(2, 3)

	if !a.IsSubset(*b) {
		t.Errorf("a should be subset of b")
	}
	if !b.IsSuperset(*a) {
		t.Errorf("b should be superset of a")
	}
	if !a.Equals(*c) {
		t.Errorf("a and c should be equal")
	}
	if a.Equals(*d) {
		t.Errorf("a and d should NOT be equal")
	}
}

func TestUnion(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := newIntSet(3, 4)

	u := a.Union(*b)
	want := newIntSet(1, 2, 3, 4)
	assertIntSetEquals(t, &u, want)

	if !a.Equals(*newIntSet(1, 2, 3)) {
		t.Errorf("Union should not mutate receiver")
	}
}

func TestUnionWith(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := newIntSet(3, 4)

	a.UnionWith(*b)
	want := newIntSet(1, 2, 3, 4)
	assertIntSetEquals(t, a, want)
}

func TestIntersection(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := newIntSet(2, 3, 4)

	i := a.Intersection(*b)
	want := newIntSet(2, 3)
	assertIntSetEquals(t, &i, want)
}

func TestIntersectionWith(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := newIntSet(2, 3, 4)

	a.IntersectionWith(*b)
	want := newIntSet(2, 3)
	assertIntSetEquals(t, a, want)
}

func TestDifference(t *testing.T) {
	a := newIntSet(1, 2, 3, 4)
	b := newIntSet(3, 4)

	d := a.Difference(*b)
	want := newIntSet(1, 2)
	assertIntSetEquals(t, &d, want)
}

func TestDifferenceWith(t *testing.T) {
	a := newIntSet(1, 2, 3, 4)
	b := newIntSet(3, 4)

	a.DifferenceWith(*b)
	want := newIntSet(1, 2)
	assertIntSetEquals(t, a, want)
}

func TestSymmetricDifference(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := newIntSet(3, 4)

	sd := a.SymmetricDifference(*b)
	want := newIntSet(1, 2, 4)
	assertIntSetEquals(t, &sd, want)

	sd2 := a.SymmetricDifference(*a)
	if !sd2.IsEmpty() {
		t.Errorf("SymmetricDifference with itself should be empty, got %v", sd2)
	}
}

func TestSymmetricDifferenceWith(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := newIntSet(3, 4)

	a.SymmetricDifferenceWith(*b)
	want := newIntSet(1, 2, 4)
	assertIntSetEquals(t, a, want)
}

func TestCloneIndependence(t *testing.T) {
	a := newIntSet(1, 2, 3)
	b := a.Clone()

	bPtr := &b
	bPtr.Add(4)

	if a.Has(4) {
		t.Fatalf("Clone modification leaked into original set")
	}

	wantOriginal := newIntSet(1, 2, 3)
	assertIntSetEquals(t, a, wantOriginal)

	wantClone := newIntSet(1, 2, 3, 4)
	assertIntSetEquals(t, bPtr, wantClone)
}
