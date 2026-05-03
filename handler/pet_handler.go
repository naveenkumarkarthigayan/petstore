package handler

import (
	"net/http"
	"strconv"

	"ecom-ai/models"
	"ecom-ai/service"

	"github.com/gin-gonic/gin"
)

// PetHandler handles pet HTTP requests
type PetHandler struct {
	petService *service.PetService
}

// NewPetHandler creates a new pet handler
func NewPetHandler(petService *service.PetService) *PetHandler {
	return &PetHandler{
		petService: petService,
	}
}

// GetPetByID handles GET /pet/{petId}
func (h *PetHandler) GetPetByID(c *gin.Context) {
	petIDStr := c.Param("petId")
	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID supplied"})
		return
	}

	pet, err := h.petService.GetPetByID(petID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pet not found"})
		return
	}

	c.JSON(http.StatusOK, pet)
}

// UpdatePetWithForm handles POST /pet/{petId}
func (h *PetHandler) UpdatePetWithForm(c *gin.Context) {
	petIDStr := c.Param("petId")
	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID supplied"})
		return
	}

	name := c.PostForm("name")
	status := c.PostForm("status")

	err = h.petService.UpdatePetWithForm(petID, name, status)
	if err != nil {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "Invalid input"})
		return
	}

	c.Status(http.StatusOK)
}

// DeletePet handles DELETE /pet/{petId}
func (h *PetHandler) DeletePet(c *gin.Context) {
	petIDStr := c.Param("petId")
	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID supplied"})
		return
	}

	err = h.petService.DeletePet(petID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pet not found"})
		return
	}

	c.Status(http.StatusOK)
}

// UploadFile handles POST /pet/{petId}/uploadImage
func (h *PetHandler) UploadFile(c *gin.Context) {
	petIDStr := c.Param("petId")
	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID supplied"})
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file"})
		return
	}
	defer file.Close()

	// Read file content (mock)
	fileContent := make([]byte, 1024)
	file.Read(fileContent)

	additionalMetadata := c.PostForm("additionalMetadata")

	response, err := h.petService.UploadFile(petID, additionalMetadata, fileContent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Upload failed"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// AddPet handles POST /pet
func (h *PetHandler) AddPet(c *gin.Context) {
	var pet models.Pet
	if err := c.ShouldBindJSON(&pet); err != nil {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "Invalid input"})
		return
	}

	result, err := h.petService.AddPet(&pet)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add pet"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// UpdatePet handles PUT /pet
func (h *PetHandler) UpdatePet(c *gin.Context) {
	var pet models.Pet
	if err := c.ShouldBindJSON(&pet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID supplied"})
		return
	}

	result, err := h.petService.UpdatePet(&pet)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pet not found"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// FindPetsByStatus handles GET /pet/findByStatus
func (h *PetHandler) FindPetsByStatus(c *gin.Context) {
	status := c.QueryArray("status")
	if len(status) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status value"})
		return
	}

	pets, err := h.petService.FindPetsByStatus(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to find pets"})
		return
	}

	c.JSON(http.StatusOK, pets)
}

// FindPetsByTags handles GET /pet/findByTags
func (h *PetHandler) FindPetsByTags(c *gin.Context) {
	tags := c.QueryArray("tags")
	if len(tags) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tag value"})
		return
	}

	pets, err := h.petService.FindPetsByTags(tags)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to find pets"})
		return
	}

	c.JSON(http.StatusOK, pets)
}
