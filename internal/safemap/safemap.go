package safemap

import "sync"

type Map[Key comparable, Value any] struct {
	data map[Key]Value
	mu   sync.RWMutex
}

type KV[Key comparable, Value any] struct {
	Key   Key
	Value Value
}

func NewSafemap[Key comparable, Value any]() Map[Key, Value] {
	return Map[Key, Value]{
		data: make(map[Key]Value),
		mu:   sync.RWMutex{},
	}
}

func (m *Map[Key, Value]) KeySlice() []Key {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r := make([]Key, 0, len(m.data))

	for k := range m.data {
		r = append(r, k)
	}

	return r
}

func (m *Map[Key, Value]) ValueSlice() []Value {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r := make([]Value, 0, len(m.data))

	for _, v := range m.data {
		r = append(r, v)
	}

	return r
}

func (m *Map[Key, Value]) KVSlice() []KV[Key, Value] {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r := make([]KV[Key, Value], 0, len(m.data))

	for k, v := range m.data {
		r = append(r, KV[Key, Value]{
			Key:   k,
			Value: v,
		})
	}

	return r
}

func (m *Map[Key, Value]) Get(key Key) (Value, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	v, ok := m.data[key]

	return v, ok
}

func (m *Map[Key, Value]) GetUnchecked(key Key) Value {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.data[key]
}

func (m *Map[Key, Value]) Contains(key Key) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, ok := m.data[key]

	return ok
}

func (m *Map[Key, Value]) Set(key Key, value Value) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.data[key] = value
}

func (m *Map[Key, Value]) Delete(key Key) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.data, key)
}

func (m *Map[Key, Value]) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for k := range m.data {
		delete(m.data, k)
	}
}

func (m *Map[Key, Value]) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.data)
}
