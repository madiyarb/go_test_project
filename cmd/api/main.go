package main

import (
	"log"
	"net/http"

	"main/internal/app"
)

func main() {
	application, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", application.Router); err != nil {
		log.Fatal(err)
	}
}
