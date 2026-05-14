package main

import (
	"backend/config"
	"backend/models"
	"backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDB()

	config.DB.AutoMigrate(&models.Profile{})

	router := gin.Default()

	router.Use(cors.Default())

	routes.SetupRoutes(router)

	router.Run(":8080")
}