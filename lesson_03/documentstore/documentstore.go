package documentstore

type DocumentFieldType string

const (
	DocumentFieldTypeString DocumentFieldType = "string"
	DocumentFieldTypeNumber DocumentFieldType = "number"
	DocumentFieldTypeBool   DocumentFieldType = "bool"
	DocumentFieldTypeArray  DocumentFieldType = "array"
	DocumentFieldTypeObject DocumentFieldType = "object"
)

type DocumentField struct {
	Type  DocumentFieldType
	Value interface{}
}

type Document struct {
	Fields map[string]DocumentField
}

var documents = map[string]*Document{}

func Put(doc *Document) {
	if doc == nil || doc.Fields == nil {
		return
	}
	keyField, exists := doc.Fields["key"]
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
	documents[key] = doc
}

func Get(key string) (*Document, bool) {
	doc, exists := documents[key]
	if exists {
		return doc, true
	}
	return nil, false
}

func Delete(key string) bool {
	_, exists := documents[key]
	if exists {
		delete(documents, key)
		return true
	}
	return false
}

func List() []*Document {
	result := make([]*Document, 0, len(documents))
	for _, doc := range documents {
		result = append(result, doc)
	}
	return result
}
