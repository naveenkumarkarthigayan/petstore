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

func TestStoreHandler_GetOrderByID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.StoreService{}
	handler := NewStoreHandler(mockService)

	r := gin.Default()
	r.GET("/store/order/:orderId", handler.GetOrderByID)

	req, _ := http.NewRequest("GET", "/store/order/1", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Order
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), response.ID)
}

func TestStoreHandler_GetInventory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.StoreService{}
	handler := NewStoreHandler(mockService)

	r := gin.Default()
	r.GET("/store/inventory", handler.GetInventory)

	req, _ := http.NewRequest("GET", "/store/inventory", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]int32
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Greater(t, len(response), 0)
}

func TestStoreHandler_PlaceOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := &service.StoreService{}
	handler := NewStoreHandler(mockService)

	r := gin.Default()
	r.POST("/store/order", handler.PlaceOrder)

	order := models.Order{
		PetID:    123,
		Quantity: 2,
		Status:   "placed",
		Complete: false,
	}

	jsonData, _ := json.Marshal(order)
	req, _ := http.NewRequest("POST", "/store/order", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.Order
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, int64(123), response.PetID)
}
