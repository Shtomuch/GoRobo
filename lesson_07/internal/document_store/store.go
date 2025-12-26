package document_store

import (
	"encoding/json"
	"os"
)

type Store struct {
	collections map[string]*Collection
}

type storeDump struct {
	Collections map[string]collectionDump `json:"collections"`
}

type collectionDump struct {
	Config    *CollectionConfig   `json:"config"`
	Documents map[string]Document `json:"documents"`
}

func NewStore() *Store {
	return &Store{
		collections: make(map[string]*Collection),
	}
}

func NewStoreFromDump(dump []byte) (*Store, error) {
	var sd storeDump
	if err := json.Unmarshal(dump, &sd); err != nil {
		return nil, err
	}
	store := NewStore()
	for name, colDump := range sd.Collections {
		col := &Collection{
			config:    colDump.Config,
			documents: colDump.Documents,
		}
		if col.documents == nil {
			col.documents = make(map[string]Document)
		}
		store.collections[name] = col
	}
	return store, nil
}

func (s *Store) Dump() ([]byte, error) {
	sd := storeDump{
		Collections: make(map[string]collectionDump),
	}
	for name, col := range s.collections {
		sd.Collections[name] = collectionDump{
			Config:    col.config,
			Documents: col.documents,
		}
	}
	return json.Marshal(sd)
}

func NewStoreFromFile(filename string) (*Store, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return NewStoreFromDump(data)
}

func (s *Store) DumpToFile(filename string) error {
	data, err := s.Dump()
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (s *Store) CreateCollection(name string, cfg *CollectionConfig) (bool, *Collection) {
	if _, exists := s.collections[name]; exists {
		return false, nil
	}
	collection := NewCollection(cfg)
	s.collections[name] = collection
	return true, collection
}

func (s *Store) GetCollection(name string) (*Collection, bool) {
	collection, exists := s.collections[name]
	if exists {
		return collection, true
	}
	return nil, false
}

func (s *Store) DeleteCollection(name string) bool {
	_, exists := s.collections[name]
	if exists {
		delete(s.collections, name)
		return true
	}
	return false
}

func (s *Store) ListCollections() []string {
	names := make([]string, 0, len(s.collections))
	for name := range s.collections {
		names = append(names, name)
	}
	return names
}

func (s *Store) CollectionCount() int {
	return len(s.collections)
}
