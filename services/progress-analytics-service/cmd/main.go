package main

import (
	"log"

	"fittrack/services/progress-analytics-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
