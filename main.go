package main

import (
	"log"
	"net/http"
	"os"
	"todoAPI/db"
	"todoAPI/routes"

	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
)

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	database := db.Connect()
	db.PrepDB(database)

	r := gin.Default()

	r.GET("/health-check", healthCheck)

	routes.RegisterRoutes(r, database)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
