package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kartik/taskflow/internal/handlers"
	"github.com/kartik/taskflow/internal/middleware"
)

func SetupRoutes(
	app *fiber.App,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	projectHandler *handlers.ProjectHandler,
	taskHandler *handlers.TaskHandler,
) {
	api := app.Group("/api/v1")

	// Public routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)

	// Protected routes
	protected := api.Group("", middleware.AuthMiddleware())

	// User routes
	users := protected.Group("/users")
	users.Get("/me", userHandler.GetProfile)
	users.Patch("/me", userHandler.UpdateProfile)

	// Project routes
	projects := protected.Group("/projects")
	projects.Post("/", projectHandler.Create)
	projects.Get("/", projectHandler.List)
	projects.Get("/:id", projectHandler.Get)
	projects.Patch("/:id", projectHandler.Update)
	projects.Delete("/:id", projectHandler.Delete)
	projects.Get("/:id/stats", projectHandler.GetStats)

	// Task routes (nested under projects for creation and listing)
	projects.Post("/:id/tasks", taskHandler.Create)
	projects.Get("/:id/tasks", taskHandler.ListByProject)

	// Task routes (direct access by task ID)
	tasks := protected.Group("/tasks")
	tasks.Patch("/:id", taskHandler.Update)
	tasks.Delete("/:id", taskHandler.Delete)
}
