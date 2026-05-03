package handler

import (
	"net/http"

	"ecom-ai/models"
	"ecom-ai/service"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user HTTP requests
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetUserByName handles GET /user/{username}
func (h *UserHandler) GetUserByName(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid username supplied"})
		return
	}

	user, err := h.userService.GetUserByName(username)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdateUser handles PUT /user/{username}
func (h *UserHandler) UpdateUser(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid username supplied"})
		return
	}

	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user supplied"})
		return
	}

	err := h.userService.UpdateUser(username, &user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.Status(http.StatusOK)
}

// DeleteUser handles DELETE /user/{username}
func (h *UserHandler) DeleteUser(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid username supplied"})
		return
	}

	err := h.userService.DeleteUser(username)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.Status(http.StatusOK)
}

// CreateUser handles POST /user
func (h *UserHandler) CreateUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user"})
		return
	}

	err := h.userService.CreateUser(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "successful operation"})
}

// LoginUser handles GET /user/login
func (h *UserHandler) LoginUser(c *gin.Context) {
	username := c.Query("username")
	password := c.Query("password")

	if username == "" || password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid username/password supplied"})
		return
	}

	token, err := h.userService.LoginUser(username, password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid username/password supplied"})
		return
	}

	c.Header("X-Expires-After", "2026-05-03T12:00:00Z")
	c.Header("X-Rate-Limit", "100")
	c.JSON(http.StatusOK, token)
}

// LogoutUser handles GET /user/logout
func (h *UserHandler) LogoutUser(c *gin.Context) {
	err := h.userService.LogoutUser()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Logout failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "successful operation"})
}

// CreateUsersWithArray handles POST /user/createWithArray
func (h *UserHandler) CreateUsersWithArray(c *gin.Context) {
	var users []models.User
	if err := c.ShouldBindJSON(&users); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user array"})
		return
	}

	err := h.userService.CreateUsersWithArray(users)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "successful operation"})
}

// CreateUsersWithList handles POST /user/createWithList
func (h *UserHandler) CreateUsersWithList(c *gin.Context) {
	var users []models.User
	if err := c.ShouldBindJSON(&users); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user list"})
		return
	}

	err := h.userService.CreateUsersWithList(users)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "successful operation"})
}
