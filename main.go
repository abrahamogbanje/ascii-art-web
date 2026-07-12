package main

import (
	"ascii-art-web/helper"
	"fmt"
	"net/http"
	"os"
)

func main() {

	mux := http.NewServeMux()
	// Tells the server to run HomeHandler whenever someone visits the homepage ("/").
	mux.HandleFunc("/{$}", helper.HomeHandler)

	// Tells the server to run AsciiArtHandler when someone submits text to "/ascii-art".
	mux.HandleFunc("/ascii-art", helper.AsciiArtHandler)

	// Looks for a specific port number saved in the computer's system settings.
	port := os.Getenv("PORT")

	// If no port number is found in the settings, use the default port 8080.
	if port == "" {
		port = ":8080"
	}

	// Prints a message in the terminal showing that the server is starting up.
	fmt.Println("Running  http://localhost:8080/")

	// Starts the web server. This line keeps running forever unless an error occurs.
	err := http.ListenAndServe(port, mux)

	// If the server fails to start, print the error message and close the program.
	if err != nil {
		fmt.Println(err.Error())
		return
	}
}
