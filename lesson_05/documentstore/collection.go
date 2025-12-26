package documentstore

import (
	"fmt"
	"sync"
)

type Collection struct {
	config    *CollectionConfig
	documents map[string]Document
	mu        sync.RWMutex
}

type CollectionConfig struct {
	PrimaryKey string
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

	docCopy := Document{
		Fields: make(map[string]DocumentField, len(doc.Fields)),
	}
	for k, v := range doc.Fields {
		docCopy.Fields[k] = v
	}

	return &docCopy, nil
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

	delete(c.documents, key)
	return nil
}

func (c *Collection) List() []Document {
	c.mu.RLock()
	defer c.mu.RUnlock()

	documents := make([]Document, 0, len(c.documents))
	for _, doc := range c.documents {
		docCopy := Document{
			Fields: make(map[string]DocumentField, len(doc.Fields)),
		}
		for k, v := range doc.Fields {
			docCopy.Fields[k] = v
		}
		documents = append(documents, docCopy)
	}

	return documents
}

func (c *Collection) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.documents)
}
