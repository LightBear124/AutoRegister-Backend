package main

import (
	"log"

	"webapp/internal/api"
)

func main() {
	if err := api.StartServer(); err != nil {
		log.Fatal(err)
	}
}
