package documentstore

import (
	"fmt"
	"sync"
)

type Collection struct {
	config    *CollectionConfig
	documents map[string]Document
	indexes   map[string]*index
	mu        sync.RWMutex
}

type CollectionConfig struct {
	PrimaryKey string `json:"primary_key"`
}

func newCollection(cfg *CollectionConfig) (*Collection, error) {
	if cfg == nil {
		return nil, fmt.Errorf("%w", ErrNilConfig)
	}

	if cfg.PrimaryKey == "" {
		return nil, fmt.Errorf("%w: primary key cannot be empty", ErrNilConfig)
	}

	return &Collection{
		config:    cfg,
		documents: make(map[string]Document),
		indexes:   make(map[string]*index),
	}, nil
}

func (c *Collection) Put(doc Document) error {
	if doc.Fields == nil {
		return fmt.Errorf("%w: fields is nil", ErrInvalidDocument)
	}

	keyField, exists := doc.Fields[c.config.PrimaryKey]
	if !exists {
		return fmt.Errorf("%w: field %s", ErrMissingPrimaryKey, c.config.PrimaryKey)
	}

	if keyField.Type != DocumentFieldTypeString {
		return fmt.Errorf("%w: field %s has type %s", ErrPrimaryKeyNotString, c.config.PrimaryKey, keyField.Type)
	}

	key, ok := keyField.Value.(string)
	if !ok || key == "" {
		return fmt.Errorf("%w: field %s value is not a non-empty string", ErrInvalidPrimaryKey, c.config.PrimaryKey)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.documents[key] = doc
	c.updateIndexes(key, doc)

	return nil
}

func (c *Collection) Get(key string) (*Document, error) {
	if key == "" {
		return nil, fmt.Errorf("%w: key is empty", ErrInvalidPrimaryKey)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	doc, found := c.documents[key]
	if !found {
		return nil, fmt.Errorf("%w: key=%s", ErrDocumentNotFound, key)
	}

	return c.copyDocument(doc), nil
}

func (c *Collection) Delete(key string) error {
	if key == "" {
		return fmt.Errorf("%w: key is empty", ErrInvalidPrimaryKey)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, found := c.documents[key]; !found {
		return fmt.Errorf("%w: key=%s", ErrDocumentNotFound, key)
	}

	c.removeFromIndexes(key)
	delete(c.documents, key)

	return nil
}

func (c *Collection) List() []Document {
	c.mu.RLock()
	defer c.mu.RUnlock()

	documents := make([]Document, 0, len(c.documents))
	for _, doc := range c.documents {
		documents = append(documents, *c.copyDocument(doc))
	}

	return documents
}

func (c *Collection) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.documents)
}

func (c *Collection) CreateIndex(fieldName string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.indexes[fieldName]; exists {
		return fmt.Errorf("%w: field %s", ErrIndexAlreadyExists, fieldName)
	}

	idx := newIndex(fieldName)

	for key, doc := range c.documents {
		if field, ok := doc.Fields[fieldName]; ok && field.Type == DocumentFieldTypeString {
			if strVal, ok := field.Value.(string); ok {
				idx.insert(strVal, key)
			}
		}
	}

	c.indexes[fieldName] = idx
	return nil
}

func (c *Collection) DeleteIndex(fieldName string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.indexes[fieldName]; !exists {
		return fmt.Errorf("%w: field %s", ErrIndexNotFound, fieldName)
	}

	delete(c.indexes, fieldName)
	return nil
}

type QueryParams struct {
	Desc     bool    `json:"desc"`
	MinValue *string `json:"min_value"`
	MaxValue *string `json:"max_value"`
}

func (c *Collection) Query(fieldName string, params QueryParams) ([]Document, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	idx, exists := c.indexes[fieldName]
	if !exists {
		return nil, fmt.Errorf("%w: field %s", ErrIndexNotFound, fieldName)
	}

	docIDs := idx.query(params.MinValue, params.MaxValue, params.Desc)

	result := make([]Document, 0, len(docIDs))
	for _, id := range docIDs {
		if doc, found := c.documents[id]; found {
			result = append(result, *c.copyDocument(doc))
		}
	}

	return result, nil
}

func (c *Collection) updateIndexes(docID string, doc Document) {
	for fieldName, idx := range c.indexes {
		if field, ok := doc.Fields[fieldName]; ok && field.Type == DocumentFieldTypeString {
			if strVal, ok := field.Value.(string); ok {
				idx.insert(strVal, docID)
			}
		} else {
			idx.remove(docID)
		}
	}
}

func (c *Collection) removeFromIndexes(docID string) {
	for _, idx := range c.indexes {
		idx.remove(docID)
	}
}

func (c *Collection) copyDocument(doc Document) *Document {
	docCopy := Document{
		Fields: make(map[string]DocumentField, len(doc.Fields)),
	}
	for k, v := range doc.Fields {
		docCopy.Fields[k] = v
	}
	return &docCopy
}

func (c *Collection) GetConfig() *CollectionConfig {
	return c.config
}

func (c *Collection) ListIndexes() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	names := make([]string, 0, len(c.indexes))
	for name := range c.indexes {
		names = append(names, name)
	}
	return names
}
