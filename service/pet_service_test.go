package service

import (
	"testing"

	"ecom-ai/models"
)

func TestPetService_GetPetByID(t *testing.T) {
	service := NewPetService()

	pet, err := service.GetPetByID(123)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if pet == nil {
		t.Error("Expected pet to be returned")
	}

	if pet.ID != 123 {
		t.Errorf("Expected pet ID to be 123, got %d", pet.ID)
	}

	if pet.Name != "Mock Pet" {
		t.Errorf("Expected pet name to be 'Mock Pet', got %s", pet.Name)
	}
}

func TestPetService_UpdatePetWithForm(t *testing.T) {
	service := NewPetService()

	err := service.UpdatePetWithForm(123, "Fluffy", "sold")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestPetService_DeletePet(t *testing.T) {
	service := NewPetService()

	err := service.DeletePet(123)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestPetService_UploadFile(t *testing.T) {
	service := NewPetService()

	response, err := service.UploadFile(123, "test metadata", []byte("test file"))

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Error("Expected response to be returned")
	}

	if response.Code != 200 {
		t.Errorf("Expected response code to be 200, got %d", response.Code)
	}
}

func TestPetService_AddPet(t *testing.T) {
	service := NewPetService()

	inputPet := &models.Pet{
		Name:      "Test Pet",
		PhotoUrls: []string{"http://example.com/test.jpg"},
	}

	pet, err := service.AddPet(inputPet)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if pet == nil {
		t.Error("Expected pet to be returned")
	}

	if pet.Name != "Test Pet" {
		t.Errorf("Expected pet name to be 'Test Pet', got %s", pet.Name)
	}
}

func TestPetService_UpdatePet(t *testing.T) {
	service := NewPetService()

	inputPet := &models.Pet{
		ID:   123,
		Name: "Updated Pet",
	}

	pet, err := service.UpdatePet(inputPet)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if pet == nil {
		t.Error("Expected pet to be returned")
	}
}

func TestPetService_FindPetsByStatus(t *testing.T) {
	service := NewPetService()

	status := []string{"available", "sold"}
	pets, err := service.FindPetsByStatus(status)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(pets) == 0 {
		t.Error("Expected pets to be returned")
	}

	if pets[0].Status != "available" {
		t.Errorf("Expected first pet status to be 'available', got %s", pets[0].Status)
	}
}

func TestPetService_FindPetsByTags(t *testing.T) {
	service := NewPetService()

	tags := []string{"tag1", "tag2"}
	pets, err := service.FindPetsByTags(tags)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(pets) == 0 {
		t.Error("Expected pets to be returned")
	}

	if len(pets[0].Tags) == 0 {
		t.Error("Expected pet to have tags")
	}
}
