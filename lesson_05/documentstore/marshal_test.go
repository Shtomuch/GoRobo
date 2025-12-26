package documentstore

import (
	"errors"
	"testing"
)

func TestMarshalDocument_Success(t *testing.T) {
	type TestStruct struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	input := TestStruct{
		ID:   "test-1",
		Name: "Test User",
		Age:  25,
	}

	doc, err := MarshalDocument(input)
	if err != nil {
		t.Fatalf("MarshalDocument() error = %v, want nil", err)
	}

	if doc == nil {
		t.Fatal("MarshalDocument() returned nil document")
	}

	if doc.Fields["id"].Value != "test-1" {
		t.Errorf("doc.Fields[id].Value = %v, want test-1", doc.Fields["id"].Value)
	}

	if doc.Fields["name"].Value != "Test User" {
		t.Errorf("doc.Fields[name].Value = %v, want Test User", doc.Fields["name"].Value)
	}
}

func TestMarshalDocument_NilInput(t *testing.T) {
	_, err := MarshalDocument(nil)
	if err == nil {
		t.Error("MarshalDocument(nil) error = nil, want error")
	}

	if !errors.Is(err, ErrMarshalFailed) {
		t.Errorf("error = %v, want %v", err, ErrMarshalFailed)
	}
}

func TestUnmarshalDocument_Success(t *testing.T) {
	type TestStruct struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	doc := &Document{
		Fields: map[string]DocumentField{
			"id":   {Type: DocumentFieldTypeString, Value: "test-1"},
			"name": {Type: DocumentFieldTypeString, Value: "Test User"},
		},
	}

	var result TestStruct
	err := UnmarshalDocument(doc, &result)
	if err != nil {
		t.Fatalf("UnmarshalDocument() error = %v, want nil", err)
	}

	if result.ID != "test-1" {
		t.Errorf("result.ID = %v, want test-1", result.ID)
	}

	if result.Name != "Test User" {
		t.Errorf("result.Name = %v, want Test User", result.Name)
	}
}

func TestUnmarshalDocument_NilDoc(t *testing.T) {
	var result struct{}
	err := UnmarshalDocument(nil, &result)
	if !errors.Is(err, ErrNilDocument) {
		t.Errorf("error = %v, want %v", err, ErrNilDocument)
	}
}

func TestUnmarshalDocument_NilOutput(t *testing.T) {
	doc := &Document{Fields: make(map[string]DocumentField)}
	err := UnmarshalDocument(doc, nil)
	if !errors.Is(err, ErrNilOutput) {
		t.Errorf("error = %v, want %v", err, ErrNilOutput)
	}
}

func TestUnmarshalDocument_NotPointer(t *testing.T) {
	doc := &Document{Fields: make(map[string]DocumentField)}
	var result struct{}
	err := UnmarshalDocument(doc, result)
	if !errors.Is(err, ErrOutputNotPointer) {
		t.Errorf("error = %v, want %v", err, ErrOutputNotPointer)
	}
}

func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	type User struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Age    int    `json:"age"`
		Active bool   `json:"active"`
	}

	original := User{
		ID:     "user-1",
		Name:   "John Doe",
		Age:    30,
		Active: true,
	}

	doc, err := MarshalDocument(original)
	if err != nil {
		t.Fatalf("MarshalDocument() error = %v", err)
	}

	var result User
	err = UnmarshalDocument(doc, &result)
	if err != nil {
		t.Fatalf("UnmarshalDocument() error = %v", err)
	}

	if result.ID != original.ID {
		t.Errorf("ID mismatch: got %v, want %v", result.ID, original.ID)
	}
	if result.Name != original.Name {
		t.Errorf("Name mismatch: got %v, want %v", result.Name, original.Name)
	}
	if result.Age != original.Age {
		t.Errorf("Age mismatch: got %v, want %v", result.Age, original.Age)
	}
	if result.Active != original.Active {
		t.Errorf("Active mismatch: got %v, want %v", result.Active, original.Active)
	}
}
