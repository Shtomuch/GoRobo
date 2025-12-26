package document_store

type DocumentFieldType string

const (
	DocumentFieldTypeString DocumentFieldType = "string"
	DocumentFieldTypeNumber DocumentFieldType = "number"
	DocumentFieldTypeBool   DocumentFieldType = "bool"
	DocumentFieldTypeArray  DocumentFieldType = "array"
	DocumentFieldTypeObject DocumentFieldType = "object"
)

type DocumentField struct {
	Type  DocumentFieldType `json:"type"`
	Value interface{}       `json:"value"`
}

type Document struct {
	Fields map[string]DocumentField `json:"fields"`
}

func NewDocument() *Document {
	return &Document{
		Fields: make(map[string]DocumentField),
	}
}

func (d *Document) SetField(name string, fieldType DocumentFieldType, value interface{}) {
	if d.Fields == nil {
		d.Fields = make(map[string]DocumentField)
	}
	d.Fields[name] = DocumentField{
		Type:  fieldType,
		Value: value,
	}
}

func (d *Document) GetField(name string) (DocumentField, bool) {
	field, exists := d.Fields[name]
	return field, exists
}

func (d *Document) DeleteField(name string) bool {
	if _, exists := d.Fields[name]; exists {
		delete(d.Fields, name)
		return true
	}
	return false
}

func (d *Document) HasField(name string) bool {
	_, exists := d.Fields[name]
	return exists
}
