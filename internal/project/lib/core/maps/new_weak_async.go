package maps

import "weak"

func NewWeakAsync[K any, T any]() *WeakAsync[K, T] {
	return &WeakAsync[K, T]{
		Items: make(map[weak.Pointer[K]]T),
	}
}
