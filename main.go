package main

import (
	"fmt"
	"net/http"
	"todoAPI/db"
	"todoAPI/routes"

	"github.com/gin-gonic/gin"
)

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func main() {

	database := db.Connect()
	db.PrepDB(database)

	r := gin.Default()

	r.GET("/health-check", healthCheck)

	routes.RegisterRoutes(r, database)

	addr := "localhost:8080"
	fmt.Printf("Health check: http://%s/health-check\n", addr)
	r.Run(addr)
}
