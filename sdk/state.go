package sdk

import "sync"

type StateMap[T any] struct {
	mtx  *sync.RWMutex
	data map[string]T
}

func NewStateMap[T any]() *StateMap[T] {
	return &StateMap[T]{
		mtx:  &sync.RWMutex{},
		data: make(map[string]T),
	}
}

func (s *StateMap[T]) Store(key string, value T) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	s.data[key] = value
}

func (s *StateMap[T]) Load(key string) (value T, ok bool) {
	s.mtx.RLock()
	defer s.mtx.RUnlock()

	value, ok = s.data[key]

	return
}

func (s *StateMap[T]) Each(f func(key string, value T) bool) {
	s.mtx.RLock()
	defer s.mtx.RUnlock()

	for k, v := range s.data {
		if !f(k, v) {
			break
		}
	}
}

func (s *StateMap[T]) Delete(key string) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	delete(s.data, key)
}
