package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/charithKalhara/hospital-management-restapi/config"
	"github.com/charithKalhara/hospital-management-restapi/internal/database"
	"github.com/charithKalhara/hospital-management-restapi/internal/routes"
)

// @title Hospital Management API
// @version 1.0
// @description REST API for hospital management system built with Fiber
// @termsOfService http://example.com/terms/
// @contact.name API Support
// @contact.email support@example.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter the token with the `Bearer ` prefix, e.g. `Bearer {token}`
// @schemes http

func main() {
    cfg := config.Load()

    // Database
    if _, err := database.Connect(cfg); err != nil {
        log.Fatalf("database connection failed: %v", err)
    }

    app := fiber.New()
    app.Use(recover.New())
    app.Use(logger.New())

    routes.Register(app, cfg)

    addr := fmt.Sprintf(":%s", cfg.Port)
    log.Printf("Starting %s on %s in %s mode", cfg.AppName, addr, cfg.Env)
    if err := app.Listen(addr); err != nil {
        log.Fatalf("server error: %v", err)
    }
}


