package views

type View[T any] struct {
	Height                int
	InvisiblePrefixHeight int
	InvisibleSuffixHeight int
	CurrentPosition       int
	StartPosition         int
	EndPosition           int
	AllItems              []T
	VisibleItems          []T
	InvisiblePrefix       []T
	InvisibleSuffix       []T
}
