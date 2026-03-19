package routes

import (
	"basic-crud-golang-with-fiber-framework/config"
	"basic-crud-golang-with-fiber-framework/handlers"
	"basic-crud-golang-with-fiber-framework/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, cfg config.Config) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	authHandler := handlers.NewAuthHandler(cfg)

	api := app.Group("/api/v1")
	auth := api.Group("/auth")
	auth.Post("/signup", authHandler.SignUp)
	auth.Post("/login", authHandler.Login)
	auth.Post("/logout", middleware.Protected(cfg), authHandler.Logout)

	protected := api.Group("/", middleware.Protected(cfg))
	protected.Get("/dashboard", handlers.Dashboard)

	tasks := protected.Group("/tasks")
	tasks.Post("/", handlers.CreateTask)
	tasks.Get("/", handlers.ListTasks)
	tasks.Get("/:id", handlers.GetTask)
	tasks.Put("/:id", handlers.UpdateTask)
	tasks.Delete("/:id", handlers.DeleteTask)
}
