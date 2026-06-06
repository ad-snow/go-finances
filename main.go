package main

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB
var ctx context.Context

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	ctx = context.Background()

	// Migrate the schema
	db.AutoMigrate(&BudgetItem{})

	router := gin.Default()

	router.StaticFile("/", "./static/html/index.html")
	router.Static("/static", "./static")

	router.POST("/api/v1/budget-items", createBudgetItem)
	router.GET("/api/v1/budget-items", getBudgetItems)
	router.GET("/api/v1/budget-items/:id", getBudgetItem)
	router.PATCH("/api/v1/budget-items/:id", updateBudgetItem)
	router.DELETE("/api/v1/budget-items/:id", deleteBudgetItem)

	router.Run()
}
