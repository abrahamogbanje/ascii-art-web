// Package helper holds tools to help our main program run.
package helper

import (
	"html/template" // Used to display data on a webpage.
	"net/http"      // Used to handle web requests and responses.
)

// Data is a container to hold the user's text and the finished ASCII art.
type Data struct {
	Result string // This holds the finished ASCII art.
	Text   string // This holds the original text typed by the user.
}

// AsciiArtHandler handles web requests to make ASCII art.
func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	// Check how the webpage sent the data.
	switch r.Method {
	// Only run if the webpage sent a POST request.
	case "POST":
		// Get the text and banner style that the user submitted.
		text := r.FormValue("text")
		banner := r.FormValue("banner")

		// Stop and show an error if the user typed nothing.
		if text == "" {
			http.Error(w, "empty text", http.StatusBadRequest)
			return
		}

		// Stop and show an error if the banner name is wrong or missing.
		if banner == "" || (banner != "standard" && banner != "shadow" && banner != "thinkertoy") {
			http.Error(w, "banner not found", http.StatusNotFound)
			return
		}

		// Load the chosen banner font file. Stop if it fails.
		rows, err := LoadBanner(banner)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Check if the user typed any invalid characters. Stop if it finds any.
		odd, err := ValidateInput(text)
		if len(odd) > 0 && err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Split the user's text into separate words or lines.
		words := SplitInput(text)

		// Create the final ASCII art using the banner file and the text.
		result := GenerateArt(rows, words)

		// Put the final art and original text into our Data container.
		Res := Data{
			Result: result,
			Text:   text,
		}

		// Open the HTML template file. Stop if the file cannot be opened.
		t, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		// Send the webpage back to the user with the ASCII art inside it.
		t.Execute(w, Res)

	// If the webpage used any method other than POST, block it.
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
