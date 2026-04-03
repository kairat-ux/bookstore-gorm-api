package main

import (
	"bookstore/database"
	"bookstore/handlers"
	"bookstore/models"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	if err := database.DB.AutoMigrate(&models.Author{}, &models.Category{}, &models.Book{}); err != nil {
		log.Fatal("Migration failed:", err)
	}
	log.Println("Database migration completed!")

	r := gin.Default()

	authors := r.Group("/authors")
	{
		authors.GET("", handlers.GetAuthors)
		authors.POST("", handlers.CreateAuthor)
		authors.GET("/:id", handlers.GetAuthor)
		authors.PUT("/:id", handlers.UpdateAuthor)
		authors.DELETE("/:id", handlers.DeleteAuthor)
	}

	categories := r.Group("/categories")
	{
		categories.GET("", handlers.GetCategories)
		categories.POST("", handlers.CreateCategory)
		categories.GET("/:id", handlers.GetCategory)
	}

	books := r.Group("/books")
	{
		books.GET("", handlers.GetBooks)
		books.POST("", handlers.CreateBook)
		books.GET("/:id", handlers.GetBook)
		books.PUT("/:id", handlers.UpdateBook)
		books.DELETE("/:id", handlers.DeleteBook)
	}

	log.Println("Server starting on :8080...")
	r.Run(":8080")
}
