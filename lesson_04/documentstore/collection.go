package documentstore

type Collection struct {
	config    *CollectionConfig
	documents map[string]Document
}

type CollectionConfig struct {
	PrimaryKey string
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
	c.documents[key] = doc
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
