package main

import (
	"log"

	"yierbubu_project/router"
	"yierbubu_project/store"
)

func main() {
	if err := store.Init(); err != nil {
		log.Fatalf("database failed to initialize: %v", err)
	}

	r := router.SetupRouter()

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
