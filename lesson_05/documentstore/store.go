package documentstore

import (
	"fmt"
	"sync"
)

type Store struct {
	collections map[string]*Collection
	mu          sync.RWMutex
}

func NewStore() *Store {
	return &Store{
		collections: make(map[string]*Collection),
	}
}

func (s *Store) CreateCollection(name string, cfg *CollectionConfig) (*Collection, error) {
	if name == "" {
		return nil, fmt.Errorf("%w", ErrEmptyCollectionName)
	}

	if cfg == nil {
		return nil, fmt.Errorf("%w", ErrNilConfig)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.collections[name]; exists {
		return nil, fmt.Errorf("%w: name=%s", ErrCollectionAlreadyExists, name)
	}

	collection, err := newCollection(cfg)
	if err != nil {
		return nil, err
	}

	s.collections[name] = collection
	return collection, nil
}

func (s *Store) GetCollection(name string) (*Collection, error) {
	if name == "" {
		return nil, fmt.Errorf("%w", ErrEmptyCollectionName)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	collection, found := s.collections[name]
	if !found {
		return nil, fmt.Errorf("%w: name=%s", ErrCollectionNotFound, name)
	}

	return collection, nil
}

func (s *Store) DeleteCollection(name string) error {
	if name == "" {
		return fmt.Errorf("%w", ErrEmptyCollectionName)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.collections[name]; !found {
		return fmt.Errorf("%w: name=%s", ErrCollectionNotFound, name)
	}

	delete(s.collections, name)
	return nil
}

func (s *Store) ListCollections() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	names := make([]string, 0, len(s.collections))
	for name := range s.collections {
		names = append(names, name)
	}

	return names
}

func (s *Store) CollectionCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.collections)
}
