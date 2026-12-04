package order

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type memoryStore struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewMemoryStore() *memoryStore {
	return &memoryStore{
		orders: make(map[string]Order),
	}
}

func (s *memoryStore) Save(o Order) (Order, error) {
	id, err := newOrderID()
	if err != nil {
		return Order{}, err
	}

	o.ID = id
	o.PlacedAt = time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.orders[o.ID] = o
	return o, nil
}

func (s *memoryStore) ByID(id string) (Order, error) {

	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	return o, nil
}

func newOrderID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "ord_" + hex.EncodeToString(b), nil
}
