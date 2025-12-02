package set

import "fmt"

type Set[T comparable] struct {
	m map[T]struct{}
}

func NewSet[T comparable](values ...T) *Set[T] {
	s := &Set[T]{
		make(map[T]struct{}, len(values)),
	}

	for _, v := range values {
		s.m[v] = struct{}{}
	}

	return s
}

func (s Set[T]) String() string {
	values := s.Values()
	return fmt.Sprintf("Set%v", values)
}

func (s *Set[T]) Add(values ...T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}

	for _, v := range values {
		s.m[v] = struct{}{}
	}
}

func (s *Set[T]) Remove(values ...T) {
	for _, v := range values {
		delete(s.m, v)
	}
}

func (s *Set[T]) Has(value T) bool {
	_, ok := s.m[value]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.m)
}

func (s *Set[T]) Clear() {
	clear(s.m)
}

func (s *Set[T]) Values() []T {
	out := make([]T, 0, len(s.m))
	for k := range s.m {
		out = append(out, k)
	}

	return out
}

func (s *Set[T]) Disjoint(b Set[T]) bool {
	for k := range s.m {
		if _, ok := b.m[k]; ok {
			return false
		}
	}

	return true
}

func (s *Set[T]) IsEmpty() bool {
	return len(s.m) == 0
}

func (s *Set[T]) IsSubset(b Set[T]) bool {
	if len(s.m) > len(b.m) {
		return false
	}

	for k := range s.m {
		if _, ok := b.m[k]; !ok {
			return false
		}
	}

	return true
}

func (s *Set[T]) IsSuperset(b Set[T]) bool {
	if len(s.m) < len(b.m) {
		return false
	}

	for k := range b.m {
		if _, ok := s.m[k]; !ok {
			return false
		}
	}

	return true
}

func (s *Set[T]) Equals(b Set[T]) bool {
	if len(s.m) != len(b.m) {
		return false
	}

	for k := range s.m {
		if _, ok := b.m[k]; !ok {
			return false
		}
	}

	return true
}

func (s *Set[T]) UnionWith(b Set[T]) *Set[T] {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}

	for k := range b.m {
		s.m[k] = struct{}{}
	}

	return s
}

func (s *Set[T]) IntersectionWith(b Set[T]) *Set[T] {
	for k := range s.m {
		if _, ok := b.m[k]; !ok {
			delete(s.m, k)
		}
	}

	return s
}

func (s *Set[T]) DifferenceWith(b Set[T]) *Set[T] {
	for k := range s.m {
		if _, ok := b.m[k]; ok {
			delete(s.m, k)
		}
	}

	return s
}

func (s *Set[T]) SymmetricDifferenceWith(b Set[T]) *Set[T] {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}

	for k := range b.m {
		if _, ok := s.m[k]; ok {
			delete(s.m, k)
		} else {
			s.m[k] = struct{}{}
		}
	}

	return s
}

func (s Set[T]) Clone() Set[T] {
	out := Set[T]{m: make(map[T]struct{}, len(s.m))}

	for k := range s.m {
		out.m[k] = struct{}{}
	}

	return out
}

func (s Set[T]) Union(b Set[T]) Set[T] {
	out := s.Clone()
	out.UnionWith(b)

	return out
}

func (s Set[T]) Intersection(b Set[T]) Set[T] {
	out := s.Clone()
	out.IntersectionWith(b)

	return out
}

func (s Set[T]) Difference(b Set[T]) Set[T] {
	out := s.Clone()
	out.DifferenceWith(b)

	return out
}

func (s Set[T]) SymmetricDifference(b Set[T]) Set[T] {
	out := s.Clone()
	out.SymmetricDifferenceWith(b)

	return out
}
