package helper

import (
	"html/template"
	"net/http"
)

// HomeHandler handles loading the main homepage when a user visits the site.
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Check how the webpage requested the data.
	switch r.Method {
	// Only run if the user is visiting the page normally using GET.
	case "GET":
		// Stop and show a 404 error if the user typed a wrong URL path.
		if r.URL.Path != "/" {
			http.Error(w, "page not found", http.StatusNotFound)
			return
		}

		// Open the HTML template file. Stop if the file cannot be opened.
		t, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		// Send the empty main page template back to the user's browser.
		t.Execute(w, nil)

	// If the user tries to use any method other than GET, block it.
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
