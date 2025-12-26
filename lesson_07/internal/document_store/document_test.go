package document_store

import "testing"

func TestNewDocument(t *testing.T) {
	doc := NewDocument()
	if doc == nil {
		t.Fatal("NewDocument returned nil")
	}
	if doc.Fields == nil {
		t.Fatal("Fields map is nil")
	}
	if len(doc.Fields) != 0 {
		t.Errorf("Expected empty fields, got %d", len(doc.Fields))
	}
}

func TestDocument_SetField(t *testing.T) {
	doc := NewDocument()
	doc.SetField("name", DocumentFieldTypeString, "John")

	if len(doc.Fields) != 1 {
		t.Errorf("Expected 1 field, got %d", len(doc.Fields))
	}

	field, exists := doc.Fields["name"]
	if !exists {
		t.Fatal("Field 'name' not found")
	}
	if field.Type != DocumentFieldTypeString {
		t.Errorf("Expected type string, got %s", field.Type)
	}
	if field.Value != "John" {
		t.Errorf("Expected value 'John', got %v", field.Value)
	}
}

func TestDocument_SetField_NilFields(t *testing.T) {
	doc := &Document{}
	doc.SetField("test", DocumentFieldTypeNumber, 42)

	if doc.Fields == nil {
		t.Fatal("Fields should be initialized")
	}
	if len(doc.Fields) != 1 {
		t.Errorf("Expected 1 field, got %d", len(doc.Fields))
	}
}

func TestDocument_SetField_Overwrite(t *testing.T) {
	doc := NewDocument()
	doc.SetField("age", DocumentFieldTypeNumber, 25)
	doc.SetField("age", DocumentFieldTypeNumber, 30)

	field, _ := doc.Fields["age"]
	if field.Value != 30 {
		t.Errorf("Expected value 30, got %v", field.Value)
	}
}

func TestDocument_GetField(t *testing.T) {
	doc := NewDocument()
	doc.SetField("active", DocumentFieldTypeBool, true)

	field, exists := doc.GetField("active")
	if !exists {
		t.Fatal("Field should exist")
	}
	if field.Type != DocumentFieldTypeBool {
		t.Errorf("Expected type bool, got %s", field.Type)
	}
	if field.Value != true {
		t.Errorf("Expected true, got %v", field.Value)
	}
}

func TestDocument_GetField_NotExists(t *testing.T) {
	doc := NewDocument()

	_, exists := doc.GetField("nonexistent")
	if exists {
		t.Error("Field should not exist")
	}
}

func TestDocument_DeleteField(t *testing.T) {
	doc := NewDocument()
	doc.SetField("temp", DocumentFieldTypeString, "value")

	deleted := doc.DeleteField("temp")
	if !deleted {
		t.Error("DeleteField should return true")
	}
	if doc.HasField("temp") {
		t.Error("Field should be deleted")
	}
}

func TestDocument_DeleteField_NotExists(t *testing.T) {
	doc := NewDocument()

	deleted := doc.DeleteField("nonexistent")
	if deleted {
		t.Error("DeleteField should return false for non-existent field")
	}
}

func TestDocument_HasField(t *testing.T) {
	doc := NewDocument()
	doc.SetField("exists", DocumentFieldTypeString, "yes")

	if !doc.HasField("exists") {
		t.Error("HasField should return true")
	}
	if doc.HasField("notexists") {
		t.Error("HasField should return false for non-existent field")
	}
}

func TestDocumentFieldTypes(t *testing.T) {
	doc := NewDocument()
	doc.SetField("str", DocumentFieldTypeString, "hello")
	doc.SetField("num", DocumentFieldTypeNumber, 42)
	doc.SetField("bool", DocumentFieldTypeBool, true)
	doc.SetField("arr", DocumentFieldTypeArray, []int{1, 2, 3})
	doc.SetField("obj", DocumentFieldTypeObject, map[string]string{"key": "value"})

	tests := []struct {
		name     string
		expected DocumentFieldType
	}{
		{"str", DocumentFieldTypeString},
		{"num", DocumentFieldTypeNumber},
		{"bool", DocumentFieldTypeBool},
		{"arr", DocumentFieldTypeArray},
		{"obj", DocumentFieldTypeObject},
	}

	for _, tt := range tests {
		field, exists := doc.GetField(tt.name)
		if !exists {
			t.Errorf("Field %s should exist", tt.name)
			continue
		}
		if field.Type != tt.expected {
			t.Errorf("Field %s: expected type %s, got %s", tt.name, tt.expected, field.Type)
		}
	}
}
