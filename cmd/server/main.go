package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/yakkeita/go-rest-api/internal/handler"
	"github.com/yakkeita/go-rest-api/internal/store"
)

func main() {
	router := gin.Default()

	taskStore := store.NewInMemoryTaskStore()
	taskHandler := handler.NewTaskHandler(taskStore)

	taskHandler.RegisterRoutes(router)

	log.Println("🚀 Serveur démarré sur http://localhost:8080")
	router.Run(":8080")
}
