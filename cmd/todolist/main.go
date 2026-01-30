package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"database/sql"

	"ToDoList/internal/database"
	"ToDoList/internal/todo"
)

type Config struct {
	Port     string
	Database string
}

func loadConfig() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		db = "todos.db"
	}
	return Config{Port: port, Database: db}
}

func main() {
	cfg := loadConfig()
	log.Printf("Starting server on port %s with database %s", cfg.Port, cfg.Database)

	// Initialize database
	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Create tables
	if err := database.CreateTables(db); err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	// Initialize layers
	repo := todo.NewRepository(db)
	service := todo.NewService(repo)
	handler := todo.NewHandler(service)

	// Setup routes
	r := gin.New() // Use gin.New() for custom middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.POST("/todos", handler.CreateTodo)
	r.GET("/todos", handler.GetTodos)
	r.GET("/todos/:id", handler.GetTodo)
	r.PUT("/todos/:id", handler.UpdateTodo)
	r.DELETE("/todos/:id", handler.DeleteTodo)

	// Create server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests 5 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}