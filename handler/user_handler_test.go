package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecom-ai/models"
	"ecom-ai/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestUserHandler_GetUserByName(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.UserService{}
	handler := NewUserHandler(mockService)

	r := gin.Default()
	r.GET("/user/:username", handler.GetUserByName)

	req, _ := http.NewRequest("GET", "/user/testuser", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.User
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "testuser", response.Username)
}

func TestUserHandler_CreateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.UserService{}
	handler := NewUserHandler(mockService)

	r := gin.Default()
	r.POST("/user", handler.CreateUser)

	user := models.User{
		Username:  "testuser",
		FirstName: "Test",
		LastName:  "User",
		Email:     "test@example.com",
	}

	jsonData, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", "/user", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "successful operation", response["message"])
}

func TestUserHandler_LoginUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.UserService{}
	handler := NewUserHandler(mockService)

	r := gin.Default()
	r.GET("/user/login", handler.LoginUser)

	req, _ := http.NewRequest("GET", "/user/login?username=testuser&password=password", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "mock_session_token", response)

	// Check headers
	assert.Equal(t, "2026-05-03T12:00:00Z", w.Header().Get("X-Expires-After"))
	assert.Equal(t, "100", w.Header().Get("X-Rate-Limit"))
}

func TestUserHandler_CreateUsersWithArray(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.UserService{}
	handler := NewUserHandler(mockService)

	r := gin.Default()
	r.POST("/user/createWithArray", handler.CreateUsersWithArray)

	users := []models.User{
		{Username: "user1", FirstName: "John"},
		{Username: "user2", FirstName: "Jane"},
	}

	jsonData, _ := json.Marshal(users)
	req, _ := http.NewRequest("POST", "/user/createWithArray", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "successful operation", response["message"])
}
