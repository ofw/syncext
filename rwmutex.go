package syncext

import "sync"

// RWMutex provides per-key reader/writer locks.
//
// It lazily allocates a *sync.RWMutex per key and stores it in a map.
// Locks are not removed.
//
// The zero value is ready to use.
//
// The returned unlock function must be called exactly once.
//
// Under the hood it keeps a map[T]*sync.RWMutex guarded by an internal mutex.
//
//nolint:revive // name matches sync.RWMutex
type RWMutex[T comparable] struct {
	mu    sync.Mutex
	locks map[T]*sync.RWMutex
}

func (m *RWMutex[T]) get(key T) *sync.RWMutex {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.locks == nil {
		m.locks = make(map[T]*sync.RWMutex)
	}
	if l, ok := m.locks[key]; ok {
		return l
	}

	l := new(sync.RWMutex)
	m.locks[key] = l
	return l
}

// RLock acquires a read lock for key and returns an unlock function.
func (m *RWMutex[T]) RLock(key T) (unlock func()) {
	l := m.get(key)
	l.RLock()
	return l.RUnlock
}

// Lock acquires a write lock for key and returns an unlock function.
func (m *RWMutex[T]) Lock(key T) (unlock func()) {
	l := m.get(key)
	l.Lock()
	return l.Unlock
}
