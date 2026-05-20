package app

import (
	"log"
	"os"

	"socio/internals/cache"
	"socio/internals/config"
	"socio/internals/database"
	"socio/internals/notifications"
	"socio/internals/server"
)

func Setup() {

	database.Connect()
	cache.Connect()
	config.Automigration()

	notifications.InitNotificationsSystem()
	notifications.Hydrate()

	server.Setup()
	app := server.New()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3015"
	}

	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}
}
