package users

import (
	"errors"
	"fmt"

	"lesson_05/documentstore"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidUserID   = errors.New("invalid user ID")
	ErrInvalidUserData = errors.New("invalid user data")
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age,omitempty"`
}

type Service struct {
	coll *documentstore.Collection
}

func NewService(coll *documentstore.Collection) *Service {
	return &Service{
		coll: coll,
	}
}

func (s *Service) CreateUser(id, name string, age int) (*User, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: id cannot be empty", ErrInvalidUserID)
	}

	if name == "" {
		return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalidUserData)
	}

	if age < 0 {
		return nil, fmt.Errorf("%w: age cannot be negative", ErrInvalidUserData)
	}

	user := &User{
		ID:   id,
		Name: name,
		Age:  age,
	}

	doc, err := documentstore.MarshalDocument(user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if err := s.coll.Put(*doc); err != nil {
		return nil, fmt.Errorf("failed to store user: %w", err)
	}

	return user, nil
}

func (s *Service) ListUsers() ([]User, error) {
	docs := s.coll.List()

	users := make([]User, 0, len(docs))
	for _, doc := range docs {
		var user User
		if err := documentstore.UnmarshalDocument(&doc, &user); err != nil {
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

func (s *Service) GetUser(userID string) (*User, error) {
	if userID == "" {
		return nil, fmt.Errorf("%w: id cannot be empty", ErrInvalidUserID)
	}

	doc, err := s.coll.Get(userID)
	if err != nil {
		if errors.Is(err, documentstore.ErrDocumentNotFound) {
			return nil, fmt.Errorf("%w: id=%s", ErrUserNotFound, userID)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	var user User
	if err := documentstore.UnmarshalDocument(doc, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

func (s *Service) UpdateUser(id, name string, age int) (*User, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: id cannot be empty", ErrInvalidUserID)
	}

	_, err := s.coll.Get(id)
	if err != nil {
		if errors.Is(err, documentstore.ErrDocumentNotFound) {
			return nil, fmt.Errorf("%w: id=%s", ErrUserNotFound, id)
		}
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}

	user := &User{
		ID:   id,
		Name: name,
		Age:  age,
	}

	doc, err := documentstore.MarshalDocument(user)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal user: %w", err)
	}

	if err := s.coll.Put(*doc); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

func (s *Service) DeleteUser(userID string) error {
	if userID == "" {
		return fmt.Errorf("%w: id cannot be empty", ErrInvalidUserID)
	}

	err := s.coll.Delete(userID)
	if err != nil {
		if errors.Is(err, documentstore.ErrDocumentNotFound) {
			return fmt.Errorf("%w: id=%s", ErrUserNotFound, userID)
		}
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (s *Service) UserExists(userID string) bool {
	if userID == "" {
		return false
	}

	_, err := s.coll.Get(userID)
	return err == nil
}

func (s *Service) CountUsers() int {
	return s.coll.Count()
}
