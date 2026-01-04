package main

import (
	"log"
	"journal-checker/control"
	"github.com/gofiber/websocket/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
    "github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
    if err != nil {
        log.Println("Warning: .env file not found")
    }

	engine := html.New("./views", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})
	app.Static("/public", "./public")
	app.Static("/uploads", "./uploads")
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Render("upload", fiber.Map{
			"Message": "",
		})
	})
	
	api := app.Group("/api")
	api.Post("/check-journal", control.CheckJournal)
	
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws/:job_id", websocket.New(control.JournalWS))
	log.Fatal(app.Listen(":3000"))
}
