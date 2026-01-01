package api

import "github.com/gofiber/fiber/v2"

func startServer() {
	// server starting logic will go here
	server := fiber.New()
	server.Listen("localhost:9000")
}
