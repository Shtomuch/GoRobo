package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client
var db *mongo.Database

func main() {
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "documentstore"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	db = client.Database(dbName)

	http.HandleFunc("/put_document", handlePutDocument)
	http.HandleFunc("/get_document", handleGetDocument)
	http.HandleFunc("/list_documents", handleListDocuments)
	http.HandleFunc("/delete_document", handleDeleteDocument)
	http.HandleFunc("/create_collection", handleCreateCollection)
	http.HandleFunc("/list_collections", handleListCollections)
	http.HandleFunc("/delete_collection", handleDeleteCollection)
	http.HandleFunc("/create_index", handleCreateIndex)
	http.HandleFunc("/delete_index", handleDeleteIndex)

	log.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

type Response struct {
	OK    bool        `json:"ok"`
	Error string      `json:"error,omitempty"`
	Data  interface{} `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, resp Response) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func handlePutDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string                 `json:"collection_name"`
		Document       map[string]interface{} `json:"document"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	coll := db.Collection(req.CollectionName)

	id, ok := req.Document["_id"]
	if !ok {
		writeJSON(w, Response{OK: false, Error: "document must have _id field"})
		return
	}

	filter := bson.M{"_id": id}
	update := bson.M{"$set": req.Document}
	opts := options.Update().SetUpsert(true)

	_, err := coll.UpdateOne(context.Background(), filter, update, opts)
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true})
}

func handleGetDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string `json:"collection_name"`
		DocumentID     string `json:"document_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	coll := db.Collection(req.CollectionName)

	var result bson.M
	err := coll.FindOne(context.Background(), bson.M{"_id": req.DocumentID}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			writeJSON(w, Response{OK: false, Error: "document not found"})
			return
		}
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true, Data: result})
}

func handleListDocuments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string `json:"collection_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	coll := db.Collection(req.CollectionName)

	cursor, err := coll.Find(context.Background(), bson.M{})
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}
	defer cursor.Close(context.Background())

	var results []bson.M
	if err := cursor.All(context.Background(), &results); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true, Data: results})
}

func handleDeleteDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string `json:"collection_name"`
		DocumentID     string `json:"document_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	coll := db.Collection(req.CollectionName)

	result, err := coll.DeleteOne(context.Background(), bson.M{"_id": req.DocumentID})
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	if result.DeletedCount == 0 {
		writeJSON(w, Response{OK: false, Error: "document not found"})
		return
	}

	writeJSON(w, Response{OK: true})
}

func handleCreateCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string `json:"collection_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	err := db.CreateCollection(context.Background(), req.CollectionName)
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true})
}

func handleListCollections(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	collections, err := db.ListCollectionNames(context.Background(), bson.M{})
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true, Data: collections})
}

func handleDeleteCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string `json:"collection_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	err := db.Collection(req.CollectionName).Drop(context.Background())
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true})
}

func handleCreateIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string `json:"collection_name"`
		FieldName      string `json:"field_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	coll := db.Collection(req.CollectionName)
	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: req.FieldName, Value: 1}},
	}

	_, err := coll.Indexes().CreateOne(context.Background(), indexModel)
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true})
}

func handleDeleteIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, Response{OK: false, Error: "method not allowed"})
		return
	}

	var req struct {
		CollectionName string `json:"collection_name"`
		FieldName      string `json:"field_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	coll := db.Collection(req.CollectionName)
	indexName := req.FieldName + "_1"

	_, err := coll.Indexes().DropOne(context.Background(), indexName)
	if err != nil {
		writeJSON(w, Response{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, Response{OK: true})
}
