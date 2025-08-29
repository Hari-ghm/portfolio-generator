package api

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"ai-portfolio/services"
)

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse uploaded file
	file, header, err := r.FormFile("resume")
	if err != nil {
		http.Error(w, "Failed to read uploaded file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Save uploaded file temporarily
	tmpFile := "uploads/" + header.Filename
	os.MkdirAll("uploads", os.ModePerm)

	dst, err := os.Create(tmpFile)
	if err != nil {
		http.Error(w, "Could not save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	// Extract text from PDF
	resumeText, err := services.ParseResume(tmpFile)
	if err != nil {
		http.Error(w, "Failed to parse resume", http.StatusInternalServerError)
		return
	}

	// Send text to Gemini
	portfolioHTML, err := services.GeneratePortfolio(resumeText)
	if err != nil {
		http.Error(w, "AI generation failed", http.StatusInternalServerError)
		return
	}

	// Save HTML portfolio in static folder
	os.MkdirAll("static", os.ModePerm)
	err = os.WriteFile("static/portfolio.html", []byte(portfolioHTML), 0644)
	if err != nil {
		http.Error(w, "Could not save portfolio", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "Portfolio created! Open: /static/portfolio.html")
}
