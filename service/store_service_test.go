package service

import (
	"testing"

	"ecom-ai/models"
)

func TestStoreService_GetOrderByID(t *testing.T) {
	service := NewStoreService()

	order, err := service.GetOrderByID(1)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if order == nil {
		t.Error("Expected order to be returned")
	}

	if order.ID != 1 {
		t.Errorf("Expected order ID to be 1, got %d", order.ID)
	}

	if order.Status != "placed" {
		t.Errorf("Expected order status to be 'placed', got %s", order.Status)
	}
}

func TestStoreService_DeleteOrder(t *testing.T) {
	service := NewStoreService()

	err := service.DeleteOrder(1)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestStoreService_GetInventory(t *testing.T) {
	service := NewStoreService()

	inventory, err := service.GetInventory()

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if inventory == nil {
		t.Error("Expected inventory to be returned")
	}

	if len(inventory) == 0 {
		t.Error("Expected inventory to have entries")
	}

	if inventory["available"] != 10 {
		t.Errorf("Expected available count to be 10, got %d", inventory["available"])
	}
}

func TestStoreService_PlaceOrder(t *testing.T) {
	service := NewStoreService()

	inputOrder := &models.Order{
		PetID:    123,
		Quantity: 2,
		Status:   "approved",
		Complete: false,
	}

	order, err := service.PlaceOrder(inputOrder)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if order == nil {
		t.Error("Expected order to be returned")
	}

	if order.PetID != 123 {
		t.Errorf("Expected order pet ID to be 123, got %d", order.PetID)
	}
}
