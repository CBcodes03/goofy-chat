package main

import (
	"chatsystem/database"
	"chatsystem/handlers"
	"chatsystem/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Initialize DB (from your second main file)
	dsn := "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable"
	db, err := InitDB(dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// 2. Initialize Handler with the DB
	hub := handlers.NewHub()
	h := &handlers.Handler{DB: db, Hub: hub}

	r := gin.Default()

	// 3. Use the methods from the struct instance
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", h.Profile)
		protected.GET("/conversations", h.LoadChats)
		protected.GET("/messages", h.LoadMessages)
		protected.GET("/search", h.SearchUser)
		protected.GET("/ws", h.WebSocketHandler)
	}

	r.Run(":8080")
}
