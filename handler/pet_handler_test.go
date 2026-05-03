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

func TestPetHandler_GetPetByID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create mock service
	mockService := &service.PetService{}

	// Create handler
	handler := NewPetHandler(mockService)

	// Create router
	r := gin.Default()
	r.GET("/pet/:petId", handler.GetPetByID)

	// Create request
	req, _ := http.NewRequest("GET", "/pet/123", nil)
	w := httptest.NewRecorder()

	// Perform request
	r.ServeHTTP(w, req)

	// Assert response
	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Pet
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, int64(123), response.ID)
	assert.Equal(t, "Mock Pet", response.Name)
}

func TestPetHandler_UpdatePetWithForm(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.PetService{}
	handler := NewPetHandler(mockService)

	r := gin.Default()
	r.POST("/pet/:petId", handler.UpdatePetWithForm)

	formData := "name=Fluffy&status=sold"
	req, _ := http.NewRequest("POST", "/pet/123", bytes.NewBufferString(formData))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPetHandler_AddPet(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.PetService{}
	handler := NewPetHandler(mockService)

	r := gin.Default()
	r.POST("/pet", handler.AddPet)

	pet := models.Pet{
		Name:      "Test Pet",
		PhotoUrls: []string{"http://example.com/test.jpg"},
	}

	jsonData, _ := json.Marshal(pet)
	req, _ := http.NewRequest("POST", "/pet", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Pet
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Test Pet", response.Name)
}

func TestPetHandler_FindPetsByStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.PetService{}
	handler := NewPetHandler(mockService)

	r := gin.Default()
	r.GET("/pet/findByStatus", handler.FindPetsByStatus)

	req, _ := http.NewRequest("GET", "/pet/findByStatus?status=available&status=sold", nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []models.Pet
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Greater(t, len(response), 0)
}
