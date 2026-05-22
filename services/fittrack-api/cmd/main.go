package main

import (
	"fittrack-api/internal/app"
	"log"
)

func main() {
	err := app.Run()
	if err != nil {
		log.Fatalf("Run error: %a", err)
	}
}
