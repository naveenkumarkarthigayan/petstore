package handler

import (
	"net/http"
	"strconv"

	"ecom-ai/models"
	"ecom-ai/service"

	"github.com/gin-gonic/gin"
)

// StoreHandler handles store HTTP requests
type StoreHandler struct {
	storeService *service.StoreService
}

// NewStoreHandler creates a new store handler
func NewStoreHandler(storeService *service.StoreService) *StoreHandler {
	return &StoreHandler{
		storeService: storeService,
	}
}

// GetOrderByID handles GET /store/order/{orderId}
func (h *StoreHandler) GetOrderByID(c *gin.Context) {
	orderIDStr := c.Param("orderId")
	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil || orderID < 1 || orderID > 10 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID supplied"})
		return
	}

	order, err := h.storeService.GetOrderByID(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// DeleteOrder handles DELETE /store/order/{orderId}
func (h *StoreHandler) DeleteOrder(c *gin.Context) {
	orderIDStr := c.Param("orderId")
	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil || orderID < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID supplied"})
		return
	}

	err = h.storeService.DeleteOrder(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	c.Status(http.StatusOK)
}

// GetInventory handles GET /store/inventory
func (h *StoreHandler) GetInventory(c *gin.Context) {
	inventory, err := h.storeService.GetInventory()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get inventory"})
		return
	}

	c.JSON(http.StatusOK, inventory)
}

// PlaceOrder handles POST /store/order
func (h *StoreHandler) PlaceOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Order"})
		return
	}

	result, err := h.storeService.PlaceOrder(&order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to place order"})
		return
	}

	c.JSON(http.StatusOK, result)
}
