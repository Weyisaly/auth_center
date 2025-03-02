package main

import (
	admin "auth_center/admin"
	"auth_center/database"
	user "auth_center/user"
	"github.com/gin-gonic/gin"
	"log"
	"os"
)

func main() {
	database.InitDatabase()

	mode := os.Getenv("GIN_MODE")
	if mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	setupRoutes(router)
	router.Static("/uploads", "./uploads")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Serwer şu portda başlaýar: %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Serweri başlatmak şowsuz boldy: %v", err)
	}
}

func setupRoutes(router *gin.Engine) {
	admin.AdminRoutes(router)

	user.UserRoutes(router)

	log.Println("Web hyzmatlary üstünlikli konfigurasiýa edildi!")
}
