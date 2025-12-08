package main

import (
	"fmt"

	"lesson_03/documentstore"
)

func main() {
	fmt.Println("=== Document Store Test Scenarios ===")

	fmt.Println("\n--- Test 1: Put and Get document ---")
	doc1 := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "user-1",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "John Doe",
			},
			"age": {
				Type:  documentstore.DocumentFieldTypeNumber,
				Value: 30,
			},
		},
	}
	documentstore.Put(doc1)

	retrieved, found := documentstore.Get("user-1")
	fmt.Printf("Get 'user-1': found=%v\n", found)
	if found {
		fmt.Printf("  name: %v\n", retrieved.Fields["name"].Value)
		fmt.Printf("  age: %v\n", retrieved.Fields["age"].Value)
	}

	fmt.Println("\n--- Test 2: Get non-existent document ---")
	_, found = documentstore.Get("non-existent")
	fmt.Printf("Get 'non-existent': found=%v\n", found)

	fmt.Println("\n--- Test 3: Put document without key field ---")
	docNoKey := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "No Key Doc",
			},
		},
	}
	documentstore.Put(docNoKey)
	fmt.Println("Put document without key field (should be ignored)")
	fmt.Printf("List count after invalid put: %d\n", len(documentstore.List()))

	fmt.Println("\n--- Test 4: Put document with non-string key ---")
	docBadKey := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key": {
				Type:  documentstore.DocumentFieldTypeNumber,
				Value: 123,
			},
		},
	}
	documentstore.Put(docBadKey)
	fmt.Println("Put document with number key (should be ignored)")
	fmt.Printf("List count after invalid put: %d\n", len(documentstore.List()))

	fmt.Println("\n--- Test 5: Add more documents and List ---")
	doc2 := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "user-2",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "Jane Smith",
			},
			"active": {
				Type:  documentstore.DocumentFieldTypeBool,
				Value: true,
			},
		},
	}
	doc3 := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "user-3",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "Bob Wilson",
			},
			"tags": {
				Type:  documentstore.DocumentFieldTypeArray,
				Value: []string{"admin", "developer"},
			},
		},
	}
	documentstore.Put(doc2)
	documentstore.Put(doc3)

	allDocs := documentstore.List()
	fmt.Printf("Total documents: %d\n", len(allDocs))
	for _, d := range allDocs {
		fmt.Printf("  - key: %v\n", d.Fields["key"].Value)
	}

	fmt.Println("\n--- Test 6: Delete existing document ---")
	deleted := documentstore.Delete("user-2")
	fmt.Printf("Delete 'user-2': success=%v\n", deleted)
	fmt.Printf("List count after delete: %d\n", len(documentstore.List()))

	fmt.Println("\n--- Test 7: Delete non-existent document ---")
	deleted = documentstore.Delete("non-existent")
	fmt.Printf("Delete 'non-existent': success=%v\n", deleted)

	fmt.Println("\n--- Test 8: Update existing document ---")
	doc1Updated := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "user-1",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "John Doe Updated",
			},
			"age": {
				Type:  documentstore.DocumentFieldTypeNumber,
				Value: 31,
			},
		},
	}
	documentstore.Put(doc1Updated)
	retrieved, _ = documentstore.Get("user-1")
	fmt.Printf("Updated 'user-1' name: %v\n", retrieved.Fields["name"].Value)
	fmt.Printf("Updated 'user-1' age: %v\n", retrieved.Fields["age"].Value)

	fmt.Println("\n--- Test 9: Document with nested object ---")
	docNested := &documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"key": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "config-1",
			},
			"settings": {
				Type: documentstore.DocumentFieldTypeObject,
				Value: map[string]interface{}{
					"theme":    "dark",
					"language": "ua",
				},
			},
		},
	}
	documentstore.Put(docNested)
	retrieved, found = documentstore.Get("config-1")
	fmt.Printf("Get 'config-1': found=%v\n", found)
	if found {
		fmt.Printf("  settings: %v\n", retrieved.Fields["settings"].Value)
	}

	fmt.Println("\n--- Final state ---")
	finalDocs := documentstore.List()
	fmt.Printf("Total documents in store: %d\n", len(finalDocs))
}
