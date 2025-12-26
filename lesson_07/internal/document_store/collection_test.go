package document_store

import "testing"

func TestNewCollection(t *testing.T) {
	cfg := &CollectionConfig{PrimaryKey: "id"}
	col := NewCollection(cfg)

	if col == nil {
		t.Fatal("NewCollection returned nil")
	}
	if col.config != cfg {
		t.Error("Config not set correctly")
	}
	if col.documents == nil {
		t.Error("Documents map is nil")
	}
}

func TestCollection_Put(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	doc := Document{
		Fields: map[string]DocumentField{
			"id":   {Type: DocumentFieldTypeString, Value: "1"},
			"name": {Type: DocumentFieldTypeString, Value: "Test"},
		},
	}

	ok := col.Put(doc)
	if !ok {
		t.Error("Put should return true")
	}
	if col.Count() != 1 {
		t.Errorf("Expected 1 document, got %d", col.Count())
	}
}

func TestCollection_Put_NilFields(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	doc := Document{}

	ok := col.Put(doc)
	if ok {
		t.Error("Put should return false for nil fields")
	}
}

func TestCollection_Put_MissingPrimaryKey(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	doc := Document{
		Fields: map[string]DocumentField{
			"name": {Type: DocumentFieldTypeString, Value: "Test"},
		},
	}

	ok := col.Put(doc)
	if ok {
		t.Error("Put should return false for missing primary key")
	}
}

func TestCollection_Put_WrongPrimaryKeyType(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	doc := Document{
		Fields: map[string]DocumentField{
			"id": {Type: DocumentFieldTypeNumber, Value: 123},
		},
	}

	ok := col.Put(doc)
	if ok {
		t.Error("Put should return false for non-string primary key")
	}
}

func TestCollection_Put_Overwrite(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	doc1 := Document{
		Fields: map[string]DocumentField{
			"id":   {Type: DocumentFieldTypeString, Value: "1"},
			"name": {Type: DocumentFieldTypeString, Value: "First"},
		},
	}
	doc2 := Document{
		Fields: map[string]DocumentField{
			"id":   {Type: DocumentFieldTypeString, Value: "1"},
			"name": {Type: DocumentFieldTypeString, Value: "Second"},
		},
	}

	col.Put(doc1)
	col.Put(doc2)

	if col.Count() != 1 {
		t.Errorf("Expected 1 document, got %d", col.Count())
	}

	retrieved, _ := col.Get("1")
	if retrieved.Fields["name"].Value != "Second" {
		t.Error("Document should be overwritten")
	}
}

func TestCollection_Get(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	doc := Document{
		Fields: map[string]DocumentField{
			"id":   {Type: DocumentFieldTypeString, Value: "1"},
			"name": {Type: DocumentFieldTypeString, Value: "Test"},
		},
	}
	col.Put(doc)

	retrieved, exists := col.Get("1")
	if !exists {
		t.Error("Document should exist")
	}
	if retrieved == nil {
		t.Fatal("Retrieved document is nil")
	}
	if retrieved.Fields["name"].Value != "Test" {
		t.Errorf("Expected 'Test', got %v", retrieved.Fields["name"].Value)
	}
}

func TestCollection_Get_NotExists(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})

	_, exists := col.Get("nonexistent")
	if exists {
		t.Error("Document should not exist")
	}
}

func TestCollection_Delete(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	doc := Document{
		Fields: map[string]DocumentField{
			"id": {Type: DocumentFieldTypeString, Value: "1"},
		},
	}
	col.Put(doc)

	deleted := col.Delete("1")
	if !deleted {
		t.Error("Delete should return true")
	}
	if col.Count() != 0 {
		t.Errorf("Expected 0 documents, got %d", col.Count())
	}
}

func TestCollection_Delete_NotExists(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})

	deleted := col.Delete("nonexistent")
	if deleted {
		t.Error("Delete should return false for non-existent document")
	}
}

func TestCollection_List(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	for i := 0; i < 3; i++ {
		col.Put(Document{
			Fields: map[string]DocumentField{
				"id": {Type: DocumentFieldTypeString, Value: string(rune('a' + i))},
			},
		})
	}

	list := col.List()
	if len(list) != 3 {
		t.Errorf("Expected 3 documents, got %d", len(list))
	}
}

func TestCollection_List_Empty(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})

	list := col.List()
	if len(list) != 0 {
		t.Errorf("Expected 0 documents, got %d", len(list))
	}
}

func TestCollection_Count(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})

	if col.Count() != 0 {
		t.Errorf("Expected 0, got %d", col.Count())
	}

	col.Put(Document{
		Fields: map[string]DocumentField{
			"id": {Type: DocumentFieldTypeString, Value: "1"},
		},
	})

	if col.Count() != 1 {
		t.Errorf("Expected 1, got %d", col.Count())
	}
}

func TestCollection_GetConfig(t *testing.T) {
	cfg := &CollectionConfig{PrimaryKey: "user_id"}
	col := NewCollection(cfg)

	if col.GetConfig() != cfg {
		t.Error("GetConfig should return the config")
	}
	if col.GetConfig().PrimaryKey != "user_id" {
		t.Errorf("Expected 'user_id', got %s", col.GetConfig().PrimaryKey)
	}
}

func TestCollection_Update(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})
	col.Put(Document{
		Fields: map[string]DocumentField{
			"id":    {Type: DocumentFieldTypeString, Value: "1"},
			"count": {Type: DocumentFieldTypeNumber, Value: 10},
		},
	})

	updated := col.Update("1", func(d *Document) {
		d.Fields["count"] = DocumentField{Type: DocumentFieldTypeNumber, Value: 20}
	})

	if !updated {
		t.Error("Update should return true")
	}

	doc, _ := col.Get("1")
	if doc.Fields["count"].Value != 20 {
		t.Errorf("Expected 20, got %v", doc.Fields["count"].Value)
	}
}

func TestCollection_Update_NotExists(t *testing.T) {
	col := NewCollection(&CollectionConfig{PrimaryKey: "id"})

	updated := col.Update("nonexistent", func(d *Document) {
		d.Fields["test"] = DocumentField{Type: DocumentFieldTypeString, Value: "value"}
	})

	if updated {
		t.Error("Update should return false for non-existent document")
	}
}
