package main

import (
	"fmt"
	"log"

	"lesson_05/documentstore"
	"lesson_05/users"
)

func main() {
	fmt.Println("=== Lesson 05: Document Store with Marshal/Unmarshal and Users Service ===")

	// Create store
	store := documentstore.NewStore()

	// Test 1: Create users collection
	fmt.Println("--- Test 1: Create Users Collection ---")
	usersCollection, err := store.CreateCollection("users", &documentstore.CollectionConfig{
		PrimaryKey: "id",
	})
	if err != nil {
		log.Fatalf("Failed to create users collection: %v", err)
	}
	fmt.Println("✓ Users collection created successfully")

	// Test 2: Initialize users service
	fmt.Println("\n--- Test 2: Initialize Users Service ---")
	userService := users.NewService(usersCollection)
	fmt.Println("✓ Users service initialized")

	// Test 3: Create users
	fmt.Println("\n--- Test 3: Create Users ---")
	user1, err := userService.CreateUser("user-1", "John Doe", 30)
	if err != nil {
		log.Fatalf("Failed to create user 1: %v", err)
	}
	fmt.Printf("✓ Created user: %+v\n", user1)

	user2, err := userService.CreateUser("user-2", "Jane Smith", 25)
	if err != nil {
		log.Fatalf("Failed to create user 2: %v", err)
	}
	fmt.Printf("✓ Created user: %+v\n", user2)

	user3, err := userService.CreateUser("user-3", "Bob Wilson", 35)
	if err != nil {
		log.Fatalf("Failed to create user 3: %v", err)
	}
	fmt.Printf("✓ Created user: %+v\n", user3)

	// Test 4: Get user by ID
	fmt.Println("\n--- Test 4: Get User by ID ---")
	retrievedUser, err := userService.GetUser("user-1")
	if err != nil {
		log.Fatalf("Failed to get user: %v", err)
	}
	fmt.Printf("✓ Retrieved user: %+v\n", retrievedUser)

	// Test 5: List all users
	fmt.Println("\n--- Test 5: List All Users ---")
	allUsers, err := userService.ListUsers()
	if err != nil {
		log.Fatalf("Failed to list users: %v", err)
	}
	fmt.Printf("✓ Total users: %d\n", len(allUsers))
	for _, u := range allUsers {
		fmt.Printf("  - %s: %s (age: %d)\n", u.ID, u.Name, u.Age)
	}

	// Test 6: Update user
	fmt.Println("\n--- Test 6: Update User ---")
	updatedUser, err := userService.UpdateUser("user-1", "John Doe Updated", 31)
	if err != nil {
		log.Fatalf("Failed to update user: %v", err)
	}
	fmt.Printf("✓ Updated user: %+v\n", updatedUser)

	// Verify update
	verifyUser, _ := userService.GetUser("user-1")
	fmt.Printf("✓ Verified user after update: %+v\n", verifyUser)

	// Test 7: Check if user exists
	fmt.Println("\n--- Test 7: Check User Existence ---")
	exists := userService.UserExists("user-1")
	fmt.Printf("✓ User 'user-1' exists: %v\n", exists)
	exists = userService.UserExists("user-999")
	fmt.Printf("✓ User 'user-999' exists: %v\n", exists)

	// Test 8: Delete user
	fmt.Println("\n--- Test 8: Delete User ---")
	err = userService.DeleteUser("user-2")
	if err != nil {
		log.Fatalf("Failed to delete user: %v", err)
	}
	fmt.Println("✓ Deleted user 'user-2'")

	// Verify deletion
	_, err = userService.GetUser("user-2")
	if err != nil {
		fmt.Printf("✓ Verified deletion: %v\n", err)
	}

	// Test 9: Count users
	fmt.Println("\n--- Test 9: Count Users ---")
	count := userService.CountUsers()
	fmt.Printf("✓ Total users after deletion: %d\n", count)

	// Test 10: Error handling - Invalid operations
	fmt.Println("\n--- Test 10: Error Handling ---")

	// Try to create user with empty ID
	_, err = userService.CreateUser("", "Invalid User", 20)
	if err != nil {
		fmt.Printf("✓ Expected error for empty ID: %v\n", err)
	}

	// Try to create user with negative age
	_, err = userService.CreateUser("user-invalid", "Invalid User", -5)
	if err != nil {
		fmt.Printf("✓ Expected error for negative age: %v\n", err)
	}

	// Try to get non-existent user
	_, err = userService.GetUser("non-existent")
	if err != nil {
		fmt.Printf("✓ Expected error for non-existent user: %v\n", err)
	}

	// Try to delete non-existent user
	err = userService.DeleteUser("non-existent")
	if err != nil {
		fmt.Printf("✓ Expected error for deleting non-existent user: %v\n", err)
	}

	// Test 11: Marshal/Unmarshal demonstration
	fmt.Println("\n--- Test 11: Marshal/Unmarshal Demonstration ---")

	type CustomUser struct {
		ID       string `json:"id"`
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Active   bool   `json:"active"`
	}

	customUser := CustomUser{
		ID:       "custom-1",
		FullName: "Alice Johnson",
		Email:    "alice@example.com",
		Active:   true,
	}

	// Marshal custom struct to document
	doc, err := documentstore.MarshalDocument(customUser)
	if err != nil {
		log.Fatalf("Failed to marshal custom user: %v", err)
	}
	fmt.Printf("✓ Marshaled custom user to document:\n")
	for key, field := range doc.Fields {
		fmt.Printf("  %s: %v (type: %s)\n", key, field.Value, field.Type)
	}

	// Unmarshal document back to struct
	var unmarshaledUser CustomUser
	err = documentstore.UnmarshalDocument(doc, &unmarshaledUser)
	if err != nil {
		log.Fatalf("Failed to unmarshal document: %v", err)
	}
	fmt.Printf("✓ Unmarshaled document to struct: %+v\n", unmarshaledUser)

	// Test 12: Store operations with error handling
	fmt.Println("\n--- Test 12: Store Error Handling ---")

	// Try to create duplicate collection
	_, err = store.CreateCollection("users", &documentstore.CollectionConfig{PrimaryKey: "id"})
	if err != nil {
		fmt.Printf("✓ Expected error for duplicate collection: %v\n", err)
	}

	// Try to get non-existent collection
	_, err = store.GetCollection("non-existent")
	if err != nil {
		fmt.Printf("✓ Expected error for non-existent collection: %v\n", err)
	}

	// Try to delete non-existent collection
	err = store.DeleteCollection("non-existent")
	if err != nil {
		fmt.Printf("✓ Expected error for deleting non-existent collection: %v\n", err)
	}

	// Test 13: Collection operations with error handling
	fmt.Println("\n--- Test 13: Collection Error Handling ---")

	// Try to put document without primary key
	invalidDoc := documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"name": {Type: documentstore.DocumentFieldTypeString, Value: "No ID"},
		},
	}
	err = usersCollection.Put(invalidDoc)
	if err != nil {
		fmt.Printf("✓ Expected error for missing primary key: %v\n", err)
	}

	// Try to put document with non-string primary key
	invalidDoc2 := documentstore.Document{
		Fields: map[string]documentstore.DocumentField{
			"id":   {Type: documentstore.DocumentFieldTypeNumber, Value: 123},
			"name": {Type: documentstore.DocumentFieldTypeString, Value: "Invalid"},
		},
	}
	err = usersCollection.Put(invalidDoc2)
	if err != nil {
		fmt.Printf("✓ Expected error for non-string primary key: %v\n", err)
	}

	// Final summary
	fmt.Println("\n--- Final Summary ---")
	fmt.Printf("✓ Total collections in store: %d\n", store.CollectionCount())
	fmt.Printf("✓ Total users in users collection: %d\n", userService.CountUsers())
	fmt.Printf("✓ Collection names: %v\n", store.ListCollections())

	finalUsers, _ := userService.ListUsers()
	fmt.Println("✓ Final users list:")
	for _, u := range finalUsers {
		fmt.Printf("  - %s: %s (age: %d)\n", u.ID, u.Name, u.Age)
	}

	fmt.Println("\n=== All tests completed successfully! ===")
}