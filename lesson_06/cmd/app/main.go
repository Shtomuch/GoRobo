package main

import (
	"fmt"
	"log"

	"lesson_06/documentstore"
)

func main() {
	store := documentstore.NewStore()

	_, users := store.CreateCollection("users", &documentstore.CollectionConfig{
		PrimaryKey: "id",
	})

	users.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"id":   {Type: documentstore.DocumentFieldTypeString, Value: "1"},
			"name": {Type: documentstore.DocumentFieldTypeString, Value: "John"},
			"age":  {Type: documentstore.DocumentFieldTypeNumber, Value: 30},
		},
	})

	users.Put(documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"id":   {Type: documentstore.DocumentFieldTypeString, Value: "2"},
			"name": {Type: documentstore.DocumentFieldTypeString, Value: "Jane"},
			"age":  {Type: documentstore.DocumentFieldTypeNumber, Value: 25},
		},
	})

	dump, err := store.Dump()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Store dump: %s\n", string(dump))

	err = store.DumpToFile("store.json")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Store saved to store.json")

	restoredStore, err := documentstore.NewStoreFromFile("store.json")
	if err != nil {
		log.Fatal(err)
	}

	restoredUsers, _ := restoredStore.GetCollection("users")
	fmt.Printf("Restored users count: %d\n", len(restoredUsers.List()))

	users.Delete("1")

	store.DeleteCollection("users")
}
