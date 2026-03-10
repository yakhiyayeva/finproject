package main

import (
	"finproject/internal/db"
	"finproject/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db.Connect()
	defer db.DB.Close()

	r := gin.Default()
	routes.SetupRoutes(r)

	r.Run(":8080") // Server at http://localhost:8080
}
