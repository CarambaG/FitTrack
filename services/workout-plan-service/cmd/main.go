package main

import (
	"log"

	"fittrack/services/workout-plan-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
