package main

import (
	"fmt"

	"lesson_04/documentstore"
)

func main() {
	fmt.Println("=== Document Store with Collections Test ===")

	store := documentstore.NewStore()

	fmt.Println("\n--- Test 1: Create collection ---")
	created, usersCollection := store.CreateCollection("users", &documentstore.CollectionConfig{
		PrimaryKey: "id",
	})
	fmt.Printf("Create 'users' collection: success=%v\n", created)

	fmt.Println("\n--- Test 2: Try to create duplicate collection ---")
	created, _ = store.CreateCollection("users", &documentstore.CollectionConfig{
		PrimaryKey: "id",
	})
	fmt.Printf("Create duplicate 'users' collection: success=%v\n", created)

	fmt.Println("\n--- Test 3: Put documents into collection ---")
	usersCollection.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"id": {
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
	})
	usersCollection.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"id": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "user-2",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "Jane Smith",
			},
			"age": {
				Type:  documentstore.DocumentFieldTypeNumber,
				Value: 25,
			},
		},
	})
	fmt.Printf("Documents in 'users' collection: %d\n", len(usersCollection.List()))

	fmt.Println("\n--- Test 4: Get document from collection ---")
	doc, found := usersCollection.Get("user-1")
	fmt.Printf("Get 'user-1': found=%v\n", found)
	if found {
		fmt.Printf("  name: %v\n", doc.Fields["name"].Value)
		fmt.Printf("  age: %v\n", doc.Fields["age"].Value)
	}

	fmt.Println("\n--- Test 5: Put document without primary key ---")
	usersCollection.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "No ID User",
			},
		},
	})
	fmt.Printf("Documents after invalid put: %d\n", len(usersCollection.List()))

	fmt.Println("\n--- Test 6: Create another collection with different primary key ---")
	created, productsCollection := store.CreateCollection("products", &documentstore.CollectionConfig{
		PrimaryKey: "sku",
	})
	fmt.Printf("Create 'products' collection: success=%v\n", created)

	productsCollection.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"sku": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "PROD-001",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "Laptop",
			},
			"price": {
				Type:  documentstore.DocumentFieldTypeNumber,
				Value: 999.99,
			},
		},
	})
	productsCollection.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"sku": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "PROD-002",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "Mouse",
			},
			"price": {
				Type:  documentstore.DocumentFieldTypeNumber,
				Value: 29.99,
			},
		},
	})
	fmt.Printf("Documents in 'products' collection: %d\n", len(productsCollection.List()))

	fmt.Println("\n--- Test 7: Get collection from store ---")
	retrievedCollection, found := store.GetCollection("users")
	fmt.Printf("Get 'users' collection: found=%v\n", found)
	if found {
		fmt.Printf("  Documents count: %d\n", len(retrievedCollection.List()))
	}

	_, found = store.GetCollection("non-existent")
	fmt.Printf("Get 'non-existent' collection: found=%v\n", found)

	fmt.Println("\n--- Test 8: Delete document from collection ---")
	deleted := usersCollection.Delete("user-2")
	fmt.Printf("Delete 'user-2': success=%v\n", deleted)
	fmt.Printf("Documents after delete: %d\n", len(usersCollection.List()))

	fmt.Println("\n--- Test 9: Delete non-existent document ---")
	deleted = usersCollection.Delete("non-existent")
	fmt.Printf("Delete 'non-existent': success=%v\n", deleted)

	fmt.Println("\n--- Test 10: Update document ---")
	usersCollection.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"id": {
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
	})
	doc, _ = usersCollection.Get("user-1")
	fmt.Printf("Updated name: %v\n", doc.Fields["name"].Value)
	fmt.Printf("Updated age: %v\n", doc.Fields["age"].Value)

	fmt.Println("\n--- Test 11: Delete collection ---")
	deleted = store.DeleteCollection("products")
	fmt.Printf("Delete 'products' collection: success=%v\n", deleted)

	_, found = store.GetCollection("products")
	fmt.Printf("Get 'products' after delete: found=%v\n", found)

	fmt.Println("\n--- Test 12: Delete non-existent collection ---")
	deleted = store.DeleteCollection("non-existent")
	fmt.Printf("Delete 'non-existent' collection: success=%v\n", deleted)

	fmt.Println("\n--- Test 13: List all documents in collection ---")
	usersCollection.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"id": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "user-3",
			},
			"name": {
				Type:  documentstore.DocumentFieldTypeString,
				Value: "Bob Wilson",
			},
			"active": {
				Type:  documentstore.DocumentFieldTypeBool,
				Value: true,
			},
		},
	})
	fmt.Println("All users:")
	for _, d := range usersCollection.List() {
		fmt.Printf("  - id: %v, name: %v\n", d.Fields["id"].Value, d.Fields["name"].Value)
	}

	fmt.Println("\n--- Final state ---")
	fmt.Printf("Users collection documents: %d\n", len(usersCollection.List()))
}
