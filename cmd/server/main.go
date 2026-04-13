package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/kartik/taskflow/internal/config"
	"github.com/kartik/taskflow/internal/database"
	"github.com/kartik/taskflow/internal/handlers"
	"github.com/kartik/taskflow/internal/middleware"
	"github.com/kartik/taskflow/internal/repository"
	"github.com/kartik/taskflow/internal/router"
	"github.com/kartik/taskflow/internal/services"
)

func main() {
	// Configure slog
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	// Load configuration
	config.LoadConfig()

	// Connect to database
	database.Connect()

	// Initialize repositories
	userRepo := repository.NewUserRepository(database.DB)
	projectRepo := repository.NewProjectRepository(database.DB)
	taskRepo := repository.NewTaskRepository(database.DB)

	// Initialize services
	authService := services.NewAuthService(userRepo)
	userService := services.NewUserService(userRepo)
	projectService := services.NewProjectService(projectRepo, taskRepo)
	taskService := services.NewTaskService(taskRepo, projectRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	projectHandler := handlers.NewProjectHandler(projectService)
	taskHandler := handlers.NewTaskHandler(taskService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "TaskFlow API v1.0",
		ErrorHandler: customErrorHandler,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	app.Use(middleware.LoggerMiddleware())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "TaskFlow API",
		})
	})

	// Setup routes
	router.SetupRoutes(app, authHandler, userHandler, projectHandler, taskHandler)

	// Start server
	port := config.AppConfig.ServerPort
	slog.Info("TaskFlow API server starting", "port", port)
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := err.Error()
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		if code == fiber.StatusNotFound {
			message = "not found"
		}
	}
	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}
