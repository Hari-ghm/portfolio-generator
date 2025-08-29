package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"ai-portfolio/api" // Make sure this import path matches your module
)

func main() {
	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	// Serve frontend
	http.Handle("/", http.FileServer(http.Dir("./static")))
	
	// Serve uploaded files
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))
	
	// Serve generated portfolio
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Use the API handler for uploads
	http.HandleFunc("/upload", api.UploadHandler)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}