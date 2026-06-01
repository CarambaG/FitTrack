package main

import (
	"log"

	"fittrack/services/workout-tracking-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
