package document_store

import (
	"os"
	"testing"
)

func TestNewStore(t *testing.T) {
	store := NewStore()
	if store == nil {
		t.Fatal("NewStore returned nil")
	}
	if store.collections == nil {
		t.Error("Collections map is nil")
	}
	if store.CollectionCount() != 0 {
		t.Errorf("Expected 0 collections, got %d", store.CollectionCount())
	}
}

func TestStore_CreateCollection(t *testing.T) {
	store := NewStore()
	cfg := &CollectionConfig{PrimaryKey: "id"}

	created, col := store.CreateCollection("users", cfg)
	if !created {
		t.Error("CreateCollection should return true")
	}
	if col == nil {
		t.Fatal("Collection is nil")
	}
	if store.CollectionCount() != 1 {
		t.Errorf("Expected 1 collection, got %d", store.CollectionCount())
	}
}

func TestStore_CreateCollection_Duplicate(t *testing.T) {
	store := NewStore()
	cfg := &CollectionConfig{PrimaryKey: "id"}

	store.CreateCollection("users", cfg)
	created, col := store.CreateCollection("users", cfg)

	if created {
		t.Error("CreateCollection should return false for duplicate")
	}
	if col != nil {
		t.Error("Collection should be nil for duplicate")
	}
}

func TestStore_GetCollection(t *testing.T) {
	store := NewStore()
	cfg := &CollectionConfig{PrimaryKey: "id"}
	store.CreateCollection("users", cfg)

	col, exists := store.GetCollection("users")
	if !exists {
		t.Error("Collection should exist")
	}
	if col == nil {
		t.Fatal("Collection is nil")
	}
	if col.GetConfig().PrimaryKey != "id" {
		t.Errorf("Expected PrimaryKey 'id', got %s", col.GetConfig().PrimaryKey)
	}
}

func TestStore_GetCollection_NotExists(t *testing.T) {
	store := NewStore()

	_, exists := store.GetCollection("nonexistent")
	if exists {
		t.Error("Collection should not exist")
	}
}

func TestStore_DeleteCollection(t *testing.T) {
	store := NewStore()
	store.CreateCollection("users", &CollectionConfig{PrimaryKey: "id"})

	deleted := store.DeleteCollection("users")
	if !deleted {
		t.Error("DeleteCollection should return true")
	}
	if store.CollectionCount() != 0 {
		t.Errorf("Expected 0 collections, got %d", store.CollectionCount())
	}
}

func TestStore_DeleteCollection_NotExists(t *testing.T) {
	store := NewStore()

	deleted := store.DeleteCollection("nonexistent")
	if deleted {
		t.Error("DeleteCollection should return false for non-existent collection")
	}
}

func TestStore_ListCollections(t *testing.T) {
	store := NewStore()
	store.CreateCollection("users", &CollectionConfig{PrimaryKey: "id"})
	store.CreateCollection("products", &CollectionConfig{PrimaryKey: "sku"})
	store.CreateCollection("orders", &CollectionConfig{PrimaryKey: "order_id"})

	list := store.ListCollections()
	if len(list) != 3 {
		t.Errorf("Expected 3 collections, got %d", len(list))
	}
}

func TestStore_CollectionCount(t *testing.T) {
	store := NewStore()

	if store.CollectionCount() != 0 {
		t.Errorf("Expected 0, got %d", store.CollectionCount())
	}

	store.CreateCollection("test", &CollectionConfig{PrimaryKey: "id"})
	if store.CollectionCount() != 1 {
		t.Errorf("Expected 1, got %d", store.CollectionCount())
	}

	store.DeleteCollection("test")
	if store.CollectionCount() != 0 {
		t.Errorf("Expected 0 after delete, got %d", store.CollectionCount())
	}
}

func TestStore_Dump(t *testing.T) {
	store := NewStore()
	_, col := store.CreateCollection("users", &CollectionConfig{PrimaryKey: "id"})
	col.Put(Document{
		Fields: map[string]DocumentField{
			"id":   {Type: DocumentFieldTypeString, Value: "1"},
			"name": {Type: DocumentFieldTypeString, Value: "John"},
		},
	})

	dump, err := store.Dump()
	if err != nil {
		t.Fatalf("Dump failed: %v", err)
	}
	if len(dump) == 0 {
		t.Error("Dump returned empty data")
	}
}

func TestNewStoreFromDump(t *testing.T) {
	original := NewStore()
	_, col := original.CreateCollection("users", &CollectionConfig{PrimaryKey: "id"})
	col.Put(Document{
		Fields: map[string]DocumentField{
			"id":   {Type: DocumentFieldTypeString, Value: "1"},
			"name": {Type: DocumentFieldTypeString, Value: "John"},
		},
	})

	dump, _ := original.Dump()
	restored, err := NewStoreFromDump(dump)

	if err != nil {
		t.Fatalf("NewStoreFromDump failed: %v", err)
	}
	if restored.CollectionCount() != 1 {
		t.Errorf("Expected 1 collection, got %d", restored.CollectionCount())
	}

	restoredCol, exists := restored.GetCollection("users")
	if !exists {
		t.Fatal("Users collection not restored")
	}
	if restoredCol.Count() != 1 {
		t.Errorf("Expected 1 document, got %d", restoredCol.Count())
	}

	doc, exists := restoredCol.Get("1")
	if !exists {
		t.Fatal("Document not restored")
	}
	if doc.Fields["name"].Value != "John" {
		t.Errorf("Expected 'John', got %v", doc.Fields["name"].Value)
	}
}

func TestNewStoreFromDump_InvalidJSON(t *testing.T) {
	_, err := NewStoreFromDump([]byte("invalid json"))
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestNewStoreFromDump_EmptyCollections(t *testing.T) {
	dump := []byte(`{"collections":{}}`)
	store, err := NewStoreFromDump(dump)

	if err != nil {
		t.Fatalf("NewStoreFromDump failed: %v", err)
	}
	if store.CollectionCount() != 0 {
		t.Errorf("Expected 0 collections, got %d", store.CollectionCount())
	}
}

func TestStore_DumpToFile(t *testing.T) {
	store := NewStore()
	store.CreateCollection("test", &CollectionConfig{PrimaryKey: "id"})

	filename := "test_store.json"
	defer os.Remove(filename)

	err := store.DumpToFile(filename)
	if err != nil {
		t.Fatalf("DumpToFile failed: %v", err)
	}

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Error("File was not created")
	}
}

func TestNewStoreFromFile(t *testing.T) {
	original := NewStore()
	_, col := original.CreateCollection("products", &CollectionConfig{PrimaryKey: "sku"})
	col.Put(Document{
		Fields: map[string]DocumentField{
			"sku":   {Type: DocumentFieldTypeString, Value: "ABC123"},
			"price": {Type: DocumentFieldTypeNumber, Value: 99.99},
		},
	})

	filename := "test_store_file.json"
	defer os.Remove(filename)

	original.DumpToFile(filename)

	restored, err := NewStoreFromFile(filename)
	if err != nil {
		t.Fatalf("NewStoreFromFile failed: %v", err)
	}

	restoredCol, exists := restored.GetCollection("products")
	if !exists {
		t.Fatal("Products collection not restored")
	}

	doc, exists := restoredCol.Get("ABC123")
	if !exists {
		t.Fatal("Document not restored")
	}
	if doc.Fields["price"].Value != 99.99 {
		t.Errorf("Expected 99.99, got %v", doc.Fields["price"].Value)
	}
}

func TestNewStoreFromFile_NotExists(t *testing.T) {
	_, err := NewStoreFromFile("nonexistent_file.json")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestStore_Integration(t *testing.T) {
	store := NewStore()

	_, users := store.CreateCollection("users", &CollectionConfig{PrimaryKey: "id"})
	_, products := store.CreateCollection("products", &CollectionConfig{PrimaryKey: "sku"})

	users.Put(Document{
		Fields: map[string]DocumentField{
			"id":    {Type: DocumentFieldTypeString, Value: "u1"},
			"name":  {Type: DocumentFieldTypeString, Value: "Alice"},
			"email": {Type: DocumentFieldTypeString, Value: "alice@example.com"},
		},
	})
	users.Put(Document{
		Fields: map[string]DocumentField{
			"id":    {Type: DocumentFieldTypeString, Value: "u2"},
			"name":  {Type: DocumentFieldTypeString, Value: "Bob"},
			"email": {Type: DocumentFieldTypeString, Value: "bob@example.com"},
		},
	})

	products.Put(Document{
		Fields: map[string]DocumentField{
			"sku":   {Type: DocumentFieldTypeString, Value: "PROD1"},
			"name":  {Type: DocumentFieldTypeString, Value: "Widget"},
			"price": {Type: DocumentFieldTypeNumber, Value: 29.99},
		},
	})

	dump, _ := store.Dump()
	restored, _ := NewStoreFromDump(dump)

	if restored.CollectionCount() != 2 {
		t.Errorf("Expected 2 collections, got %d", restored.CollectionCount())
	}

	restoredUsers, _ := restored.GetCollection("users")
	if restoredUsers.Count() != 2 {
		t.Errorf("Expected 2 users, got %d", restoredUsers.Count())
	}

	restoredProducts, _ := restored.GetCollection("products")
	if restoredProducts.Count() != 1 {
		t.Errorf("Expected 1 product, got %d", restoredProducts.Count())
	}

	restored.DeleteCollection("products")
	if restored.CollectionCount() != 1 {
		t.Errorf("Expected 1 collection after delete, got %d", restored.CollectionCount())
	}
}
