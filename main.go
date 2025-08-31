package main

import (
	"flag"
	"html/template"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"
)

// Song holds the structured data from the form.
type Song struct {
	Title  string
	Artist string
	Lyrics string
}

// templateData holds all the data for our HTML template.
type templateData struct {
	SongData    Song
	ColumnClass string
}

var (
	formTemplate   *template.Template
	layoutTemplate *template.Template
)

func main() {
	// Define and parse the port command-line flag.
	port := flag.String("port", "8080", "Port for the web server to listen on.")
	flag.Parse()

	// Parse all templates on startup.
	formTemplate = template.Must(template.ParseFiles("templates/form.html"))
	layoutTemplate = template.Must(template.ParseFiles("templates/layout.html"))

	// Setup HTTP handlers
	http.HandleFunc("/", handleForm)
	http.HandleFunc("/print", handlePrint)

	// Start the server
	log.Printf("Server starting... Please open http://localhost:%s in your browser.", *port)
	err := http.ListenAndServe(":"+*port, nil)
	if err != nil {
		log.Fatalf("Server start failed: %v", err)
	}
}

func handleForm(w http.ResponseWriter, r *http.Request) {
	// Serve the form page for GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Execute the template, writing to the response writer
	err := formTemplate.Execute(w, nil)
	if err != nil {
		log.Printf("Failed to render form template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func handlePrint(w http.ResponseWriter, r *http.Request) {
	// Handle the form submission for POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the form data
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	// Create the Song struct from form values, with line-by-line trimming.
	rawLyrics := r.FormValue("lyrics")
	lines := strings.Split(rawLyrics, "\n")
	var cleanedLines []string
	for _, line := range lines {
		cleanedLines = append(cleanedLines, strings.TrimSpace(line))
	}
	song := Song{
		Title:  r.FormValue("title"),
		Artist: r.FormValue("artist"),
		Lyrics: strings.Join(cleanedLines, "\n"),
	}

	// --- Layout Logic ---
	const charThreshold = 350
	const lineThreshold = 30

	runeCount := utf8.RuneCountInString(song.Lyrics)
	lineCount := strings.Count(song.Lyrics, "\n") + 1
	log.Printf("Received lyrics '%s': %d chars, %d lines", song.Title, runeCount, lineCount)

	layoutClass := ""
	if runeCount > charThreshold || lineCount > lineThreshold {
		layoutClass = "two-column"
		log.Println("Decision: Using two-column layout")
	} else {
		log.Println("Decision: Using single-column layout")
	}

	// Prepare data for the template
	data := templateData{
		SongData:    song,
		ColumnClass: layoutClass,
	}

	// Execute the print layout template
	err := layoutTemplate.Execute(w, data)
	if err != nil {
		log.Printf("Failed to render print template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
