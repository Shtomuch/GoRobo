package documentstore

import (
	"encoding/json"
	"fmt"
	"os"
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

type collectionDump struct {
	Config    *CollectionConfig `json:"config"`
	Documents map[string]Document `json:"documents"`
	Indexes   []indexDump         `json:"indexes"`
}

type storeDump struct {
	Collections map[string]collectionDump `json:"collections"`
}

func (s *Store) Dump(filePath string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dump := storeDump{
		Collections: make(map[string]collectionDump),
	}

	for name, col := range s.collections {
		col.mu.RLock()
		indexes := make([]indexDump, 0, len(col.indexes))
		for _, idx := range col.indexes {
			indexes = append(indexes, idx.dump())
		}

		docs := make(map[string]Document, len(col.documents))
		for k, v := range col.documents {
			docs[k] = v
		}

		dump.Collections[name] = collectionDump{
			Config:    col.config,
			Documents: docs,
			Indexes:   indexes,
		}
		col.mu.RUnlock()
	}

	data, err := json.MarshalIndent(dump, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

func (s *Store) Restore(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var dump storeDump
	if err := json.Unmarshal(data, &dump); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.collections = make(map[string]*Collection)

	for name, colDump := range dump.Collections {
		col, err := newCollection(colDump.Config)
		if err != nil {
			return err
		}

		col.documents = colDump.Documents

		for _, idxDump := range colDump.Indexes {
			idx := newIndex(idxDump.FieldName)
			idx.restore(idxDump)
			col.indexes[idxDump.FieldName] = idx
		}

		s.collections[name] = col
	}

	return nil
}
