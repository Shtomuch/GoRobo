package users

import (
	"errors"
	"testing"

	"lesson_05/documentstore"
)

func setupService(t *testing.T) *Service {
	t.Helper()
	coll, err := documentstore.NewStore().CreateCollection("users", &documentstore.CollectionConfig{
		PrimaryKey: "id",
	})
	if err != nil {
		t.Fatalf("Failed to create collection: %v", err)
	}
	return NewService(coll)
}

func TestCreateUser_Success(t *testing.T) {
	service := setupService(t)

	user, err := service.CreateUser("user-1", "John Doe", 30)
	if err != nil {
		t.Fatalf("CreateUser() error = %v, want nil", err)
	}

	if user.ID != "user-1" {
		t.Errorf("user.ID = %v, want user-1", user.ID)
	}
	if user.Name != "John Doe" {
		t.Errorf("user.Name = %v, want John Doe", user.Name)
	}
	if user.Age != 30 {
		t.Errorf("user.Age = %v, want 30", user.Age)
	}
}

func TestCreateUser_EmptyID(t *testing.T) {
	service := setupService(t)

	_, err := service.CreateUser("", "John", 30)
	if !errors.Is(err, ErrInvalidUserID) {
		t.Errorf("error = %v, want %v", err, ErrInvalidUserID)
	}
}

func TestCreateUser_EmptyName(t *testing.T) {
	service := setupService(t)

	_, err := service.CreateUser("user-1", "", 30)
	if !errors.Is(err, ErrInvalidUserData) {
		t.Errorf("error = %v, want %v", err, ErrInvalidUserData)
	}
}

func TestCreateUser_NegativeAge(t *testing.T) {
	service := setupService(t)

	_, err := service.CreateUser("user-1", "John", -5)
	if !errors.Is(err, ErrInvalidUserData) {
		t.Errorf("error = %v, want %v", err, ErrInvalidUserData)
	}
}

func TestGetUser_Success(t *testing.T) {
	service := setupService(t)

	_, err := service.CreateUser("user-1", "John Doe", 30)
	if err != nil {
		t.Fatalf("CreateUser() failed: %v", err)
	}

	user, err := service.GetUser("user-1")
	if err != nil {
		t.Fatalf("GetUser() error = %v, want nil", err)
	}

	if user.ID != "user-1" {
		t.Errorf("user.ID = %v, want user-1", user.ID)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	service := setupService(t)

	_, err := service.GetUser("nonexistent")
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestListUsers(t *testing.T) {
	service := setupService(t)

	_, _ = service.CreateUser("user-1", "John", 30)
	_, _ = service.CreateUser("user-2", "Jane", 25)

	users, err := service.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers() error = %v", err)
	}

	if len(users) != 2 {
		t.Errorf("len(users) = %v, want 2", len(users))
	}
}

func TestUpdateUser_Success(t *testing.T) {
	service := setupService(t)

	_, _ = service.CreateUser("user-1", "John", 30)

	updated, err := service.UpdateUser("user-1", "John Updated", 31)
	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}

	if updated.Name != "John Updated" {
		t.Errorf("updated.Name = %v, want John Updated", updated.Name)
	}
	if updated.Age != 31 {
		t.Errorf("updated.Age = %v, want 31", updated.Age)
	}
}

func TestUpdateUser_NotFound(t *testing.T) {
	service := setupService(t)

	_, err := service.UpdateUser("nonexistent", "Name", 30)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestDeleteUser_Success(t *testing.T) {
	service := setupService(t)

	_, _ = service.CreateUser("user-1", "John", 30)

	err := service.DeleteUser("user-1")
	if err != nil {
		t.Fatalf("DeleteUser() error = %v", err)
	}

	_, err = service.GetUser("user-1")
	if !errors.Is(err, ErrUserNotFound) {
		t.Error("Expected user to be deleted")
	}
}

func TestDeleteUser_NotFound(t *testing.T) {
	service := setupService(t)

	err := service.DeleteUser("nonexistent")
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("error = %v, want %v", err, ErrUserNotFound)
	}
}

func TestUserExists(t *testing.T) {
	service := setupService(t)

	_, _ = service.CreateUser("user-1", "John", 30)

	if !service.UserExists("user-1") {
		t.Error("Expected user to exist")
	}

	if service.UserExists("nonexistent") {
		t.Error("Expected user to not exist")
	}
}

func TestCountUsers(t *testing.T) {
	service := setupService(t)

	if service.CountUsers() != 0 {
		t.Errorf("CountUsers() = %v, want 0", service.CountUsers())
	}

	_, _ = service.CreateUser("user-1", "John", 30)
	_, _ = service.CreateUser("user-2", "Jane", 25)

	if service.CountUsers() != 2 {
		t.Errorf("CountUsers() = %v, want 2", service.CountUsers())
	}
}
