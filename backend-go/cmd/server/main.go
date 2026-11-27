package main

import (
	"log"

	"github.com/jpunique/clare-vogue/backend/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
