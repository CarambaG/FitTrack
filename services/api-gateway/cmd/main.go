package main

import (
	"log"

	"fittrack/services/api-gateway/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
