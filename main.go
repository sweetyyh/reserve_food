package main

import (
	"log"

	"yierbubu_project/router"
)

func main() {
	r := router.SetupRouter()

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
