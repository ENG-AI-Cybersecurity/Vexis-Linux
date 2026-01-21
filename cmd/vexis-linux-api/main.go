package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("VEXIS REST API Server")

	http.HandleFunc("/api/labs", handleLabs)
	http.HandleFunc("/api/distros", handleDistros)

	log.Println("Starting API server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func handleLabs(w http.ResponseWriter, r *http.Request) {
	// TODO: Connect to daemon via IPC
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"labs":[]}`))
}

func handleDistros(w http.ResponseWriter, r *http.Request) {
	// TODO: Connect to daemon via IPC
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"distros":[]}`))
}
