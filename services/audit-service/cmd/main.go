package main

import (
	"log"

	"fittrack/services/audit-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
