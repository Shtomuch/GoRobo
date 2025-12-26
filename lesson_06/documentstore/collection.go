package documentstore

import "log"

type Collection struct {
	config    *CollectionConfig
	documents map[string]Document
}

type CollectionConfig struct {
	PrimaryKey string `json:"primary_key"`
}

func newCollection(cfg *CollectionConfig) *Collection {
	return &Collection{
		config:    cfg,
		documents: make(map[string]Document),
	}
}

func (c *Collection) Put(doc Document) {
	if doc.Fields == nil {
		return
	}
	keyField, exists := doc.Fields[c.config.PrimaryKey]
	if !exists {
		return
	}
	if keyField.Type != DocumentFieldTypeString {
		return
	}
	key, ok := keyField.Value.(string)
	if !ok {
		return
	}
	_, existed := c.documents[key]
	c.documents[key] = doc
	if existed {
		log.Printf("[DOCUMENT] Updated document with key: %s", key)
	} else {
		log.Printf("[DOCUMENT] Created document with key: %s", key)
	}
}

func (c *Collection) Get(key string) (*Document, bool) {
	doc, exists := c.documents[key]
	if exists {
		return &doc, true
	}
	return nil, false
}

func (c *Collection) Delete(key string) bool {
	_, exists := c.documents[key]
	if exists {
		delete(c.documents, key)
		log.Printf("[DOCUMENT] Deleted document with key: %s", key)
		return true
	}
	return false
}

func (c *Collection) List() []Document {
	result := make([]Document, 0, len(c.documents))
	for _, doc := range c.documents {
		result = append(result, doc)
	}
	return result
}
