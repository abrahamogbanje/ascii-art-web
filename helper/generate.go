package helper

import (
	"strings"
)

// GenerateArt converts the user's text into final ASCII art drawings.
func GenerateArt(fontFileLines []string, words []string) string {
	// A fast tool used to build the final output string piece by piece.
	var result strings.Builder

	// Loop through each word or line of text from the user input.
	for index, word := range words {
		// If a line is blank, skip past it.
		if word == "" {
			continue
		}

		// Each ASCII character is exactly 8 rows tall. Loop through each row.
		for i := 1; i < 9; i++ {
			// Loop through every letter in the current word.
			for _, char := range word {
				// Calculate the exact line in the file where this row of the letter lives.
				// It uses the letter's number value minus 32 to find its place.
				result.WriteString(fontFileLines[i+(int(char-32)*9)])
			}

			// Move to the next row line down, unless it is the last row.
			if i < 8 {
				result.WriteString("\n")
			}
		}

		// Add a line break if there are still more words left to process.
		if index < len(words)-1 {
			result.WriteString("\n")
		}
	}

	// Return all the built text as a single finished string.
	return result.String()
}
