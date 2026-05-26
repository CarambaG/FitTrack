package main

import (
	"log"

	"fittrack/services/auth-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
