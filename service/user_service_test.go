package service

import (
	"testing"

	"ecom-ai/models"
)

func TestUserService_GetUserByName(t *testing.T) {
	service := NewUserService()

	user, err := service.GetUserByName("testuser")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user == nil {
		t.Error("Expected user to be returned")
	}

	if user.Username != "testuser" {
		t.Errorf("Expected username to be 'testuser', got %s", user.Username)
	}

	if user.FirstName != "Mock" {
		t.Errorf("Expected first name to be 'Mock', got %s", user.FirstName)
	}
}

func TestUserService_UpdateUser(t *testing.T) {
	service := NewUserService()

	user := &models.User{
		Username:  "testuser",
		FirstName: "Updated",
	}

	err := service.UpdateUser("testuser", user)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestUserService_DeleteUser(t *testing.T) {
	service := NewUserService()

	err := service.DeleteUser("testuser")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestUserService_CreateUser(t *testing.T) {
	service := NewUserService()

	user := &models.User{
		Username:  "testuser",
		FirstName: "Test",
		LastName:  "User",
	}

	err := service.CreateUser(user)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestUserService_LoginUser(t *testing.T) {
	service := NewUserService()

	token, err := service.LoginUser("testuser", "password")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if token == "" {
		t.Error("Expected token to be returned")
	}

	if token != "mock_session_token" {
		t.Errorf("Expected token to be 'mock_session_token', got %s", token)
	}
}

func TestUserService_LogoutUser(t *testing.T) {
	service := NewUserService()

	err := service.LogoutUser()

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestUserService_CreateUsersWithArray(t *testing.T) {
	service := NewUserService()

	users := []models.User{
		{Username: "user1", FirstName: "John"},
		{Username: "user2", FirstName: "Jane"},
	}

	err := service.CreateUsersWithArray(users)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestUserService_CreateUsersWithList(t *testing.T) {
	service := NewUserService()

	users := []models.User{
		{Username: "user1", FirstName: "John"},
		{Username: "user2", FirstName: "Jane"},
	}

	err := service.CreateUsersWithList(users)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}
