package app

import "slices"

// some are the items that pass, in a list of their own.
func some[T any](items []T, passes func(T) bool) []T {
	return slices.DeleteFunc(slices.Clone(items), func(item T) bool { return !passes(item) })
}

// one is the first item that passes, or nil.
func one[T any](items []*T, passes func(*T) bool) *T {
	if at := slices.IndexFunc(items, passes); at >= 0 {
		return items[at]
	}
	return nil
}
