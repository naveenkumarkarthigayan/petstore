package handler

import (
	"ecom-ai/service"

	"github.com/gin-gonic/gin"
)

// SetupRouter sets up all API routes
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Initialize services
	petService := service.NewPetService()
	storeService := service.NewStoreService()
	userService := service.NewUserService()

	// Initialize handlers
	petHandler := NewPetHandler(petService)
	storeHandler := NewStoreHandler(storeService)
	userHandler := NewUserHandler(userService)

	// Pet routes
	petGroup := r.Group("/pet")
	{
		petGroup.GET("/:petId", petHandler.GetPetByID)
		petGroup.POST("/:petId", petHandler.UpdatePetWithForm)
		petGroup.DELETE("/:petId", petHandler.DeletePet)
		petGroup.POST("/:petId/uploadImage", petHandler.UploadFile)
		petGroup.POST("", petHandler.AddPet)
		petGroup.PUT("", petHandler.UpdatePet)
		petGroup.GET("/findByStatus", petHandler.FindPetsByStatus)
		petGroup.GET("/findByTags", petHandler.FindPetsByTags)
	}

	// Store routes
	storeGroup := r.Group("/store")
	{
		storeGroup.GET("/order/:orderId", storeHandler.GetOrderByID)
		storeGroup.DELETE("/order/:orderId", storeHandler.DeleteOrder)
		storeGroup.GET("/inventory", storeHandler.GetInventory)
		storeGroup.POST("/order", storeHandler.PlaceOrder)
	}

	// User routes
	userGroup := r.Group("/user")
	{
		userGroup.GET("/:username", userHandler.GetUserByName)
		userGroup.PUT("/:username", userHandler.UpdateUser)
		userGroup.DELETE("/:username", userHandler.DeleteUser)
		userGroup.POST("", userHandler.CreateUser)
		userGroup.GET("/login", userHandler.LoginUser)
		userGroup.GET("/logout", userHandler.LogoutUser)
		userGroup.POST("/createWithArray", userHandler.CreateUsersWithArray)
		userGroup.POST("/createWithList", userHandler.CreateUsersWithList)
	}

	return r
}
