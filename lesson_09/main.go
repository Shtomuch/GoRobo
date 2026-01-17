package main

import (
	"fmt"
	"lesson_09/documentstore"
	"math/rand"
	"sync"
)

func main() {
	store := documentstore.NewStore()
	collection, _ := store.CreateCollection("users", &documentstore.CollectionConfig{
		PrimaryKey: "id",
	})

	collection.CreateIndex("name")

	var wg sync.WaitGroup
	wg.Add(1000)

	for i := 0; i < 1000; i++ {
		go func(id int) {
			defer wg.Done()

			docID := fmt.Sprintf("user_%d", id)
			doc := documentstore.Document{
				Fields: map[string]documentstore.DocumentField{
					"id":   {Type: documentstore.DocumentFieldTypeString, Value: docID},
					"name": {Type: documentstore.DocumentFieldTypeString, Value: fmt.Sprintf("User %d", id)},
					"age":  {Type: documentstore.DocumentFieldTypeNumber, Value: float64(20 + rand.Intn(50))},
				},
			}

			collection.Put(doc)

			collection.Get(docID)

			if id%3 == 0 {
				collection.Delete(docID)
			}

			minVal := "User 1"
			collection.Query("name", documentstore.QueryParams{
				MinValue: &minVal,
			})
		}(i)
	}

	wg.Wait()

	fmt.Printf("Final document count: %d\n", collection.Count())

	minVal := "User 1"
	maxVal := "User 2"
	results, _ := collection.Query("name", documentstore.QueryParams{
		MinValue: &minVal,
		MaxValue: &maxVal,
		Desc:     false,
	})
	fmt.Printf("Query results (name between 'User 1' and 'User 2'): %d documents\n", len(results))

	store.Dump("store_dump.json")
	fmt.Println("Store dumped to store_dump.json")

	newStore := documentstore.NewStore()
	newStore.Restore("store_dump.json")
	newCol, _ := newStore.GetCollection("users")
	fmt.Printf("Restored document count: %d\n", newCol.Count())
}
