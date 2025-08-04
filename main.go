package main

import (
	"StairlingTest/handlers"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/ingest", handlers.IngestHandler)
	http.HandleFunc("/balances", handlers.BalanceHandler)
	http.HandleFunc("/rides", handlers.HandleRides)

	log.Println("StairlingTest API http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
