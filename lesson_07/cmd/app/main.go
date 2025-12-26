package main

import (
	"fmt"

	"lesson_07/internal/document_store"
)

func main() {
	store := document_store.NewStore()

	_, users := store.CreateCollection("users", &document_store.CollectionConfig{
		PrimaryKey: "id",
	})

	users.Put(document_store.Document{
		Fields: map[string]document_store.DocumentField{
			"id":   {Type: document_store.DocumentFieldTypeString, Value: "1"},
			"name": {Type: document_store.DocumentFieldTypeString, Value: "John"},
			"age":  {Type: document_store.DocumentFieldTypeNumber, Value: 30},
		},
	})

	fmt.Printf("Users count: %d\n", users.Count())

	doc, exists := users.Get("1")
	if exists {
		fmt.Printf("User: %v\n", doc.Fields["name"].Value)
	}
}
