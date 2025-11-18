package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// Order struct
type Order struct {
	ID     string `json:"id"`
	Item   string `json:"item"`
	Amount int    `json:"amount"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000" // default port
	}

	http.HandleFunc("/", mainPath)
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/order", orderHandler)

	log.Printf("Server started at :%s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func mainPath(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	now := time.Now()                    // current date/time
	datetime := now.Format(time.RFC3339) // ตัวอย่าง: 2025-11-19T22:15:00+07:00

	json.NewEncoder(w).Encode(map[string]string{
		"message":  "Api started successfully!",
		"datetime": datetime,
	})
}
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Hello from Go!",
	})
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var order Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	// ตัวอย่าง response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "Order received",
		"id":     order.ID,
		"item":   order.Item,
	})
}
