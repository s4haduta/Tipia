package main

import (
	"log"
	"github.com/example/saweriax/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
