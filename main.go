package main

import (
	"log"

	"basic-crud-golang-with-fiber-framework/config"
	"basic-crud-golang-with-fiber-framework/database"
	"basic-crud-golang-with-fiber-framework/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func main() {
	cfg := config.LoadConfig()

	database.ConnectDB(cfg)
	database.AutoMigrate()

	engine := html.New("./views", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})
	routes.SetupRoutes(app, cfg)

	log.Printf("server running on port %s", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
