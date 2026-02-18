package main

import (
	"log"

	"gofib3svelte/internal/delivery/http"
	"gofib3svelte/internal/repository"
	"gofib3svelte/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/static"
)

func main() {
	// Configuration
	jwtSecret := "secret_key_change_me" // In production use env var
	csvFile := "./items.csv"

	// Repositories
	itemRepo := repository.NewItemCSVRepository(csvFile)

	// Usecases
	authUsecase := usecase.NewAuthUsecase(jwtSecret)
	itemUsecase := usecase.NewItemUsecase(itemRepo)

	// App
	app := fiber.New()

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"}, // Svelte/Vite default
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// Static
	app.Use("/uploads", static.New("./uploads"))

	// Handlers
	http.NewAuthHandler(app, authUsecase)
	http.NewItemHandler(app, itemUsecase, jwtSecret)

	log.Fatal(app.Listen(":3000"))
}
