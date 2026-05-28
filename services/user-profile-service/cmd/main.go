package main

import (
	"log"

	"fittrack/services/user-profile-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
