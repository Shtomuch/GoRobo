package document_store

type Collection struct {
	config    *CollectionConfig
	documents map[string]Document
}

type CollectionConfig struct {
	PrimaryKey string `json:"primary_key"`
}

func NewCollection(cfg *CollectionConfig) *Collection {
	return &Collection{
		config:    cfg,
		documents: make(map[string]Document),
	}
}

func (c *Collection) Put(doc Document) bool {
	if doc.Fields == nil {
		return false
	}
	keyField, exists := doc.Fields[c.config.PrimaryKey]
	if !exists {
		return false
	}
	if keyField.Type != DocumentFieldTypeString {
		return false
	}
	key, ok := keyField.Value.(string)
	if !ok {
		return false
	}
	c.documents[key] = doc
	return true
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

func (c *Collection) Count() int {
	return len(c.documents)
}

func (c *Collection) GetConfig() *CollectionConfig {
	return c.config
}

func (c *Collection) Update(key string, updateFn func(*Document)) bool {
	doc, exists := c.documents[key]
	if !exists {
		return false
	}
	updateFn(&doc)
	c.documents[key] = doc
	return true
}
