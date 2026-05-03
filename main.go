package main

import (
	"log"

	"ecom-ai/handler"
)

func main() {
	r := handler.SetupRouter()

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
