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

	// HTML views (simple UI)
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/dashboard")
	})
	app.Get("/signup", handlers.SignupPage)
	app.Post("/signup", handlers.SignupPageSubmit(authHandler))
	app.Get("/login", handlers.LoginPage)
	app.Post("/login", handlers.LoginPageSubmit(authHandler))
	app.Post("/logout", middleware.Protected(cfg), handlers.LogoutPage(authHandler))
	app.Get("/dashboard", middleware.Protected(cfg), handlers.DashboardPage)
	app.Get("/tasks", middleware.Protected(cfg), handlers.TasksPage)
	app.Post("/tasks", middleware.Protected(cfg), handlers.TasksCreateFromForm)
	app.Post("/tasks/:id/toggle", middleware.Protected(cfg), handlers.TasksToggleDone)
	app.Post("/tasks/:id/delete", middleware.Protected(cfg), handlers.TasksDeleteFromForm)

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
