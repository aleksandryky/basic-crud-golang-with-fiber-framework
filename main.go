package main

import (
	"log"

	"basic-crud-golang-with-fiber-framework/config"
	"basic-crud-golang-with-fiber-framework/database"
	"basic-crud-golang-with-fiber-framework/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg := config.LoadConfig()

	database.ConnectDB(cfg)
	database.AutoMigrate()

	app := fiber.New()
	routes.SetupRoutes(app, cfg)

	log.Printf("server running on port %s", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
