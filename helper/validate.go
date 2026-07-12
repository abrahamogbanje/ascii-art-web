package helper

import "fmt"

// ValidateInput checks if the user typed characters that our font files cannot print.
func ValidateInput(input string) ([]rune, error) {
	// A list to collect any invalid characters found in the text.
	odds := []rune{}
	
	// Loop through every character in the user's input.
	for _, char := range input {
		// Keep line breaks, but look for characters outside the normal keyboard range (space to ~).
		if char != '\n' && char != '\r' && (char < ' ' || char > '~') {
			// Save the bad character to our list and move to the next one.
			odds = append(odds, char)
			continue
		}
	}
	
	// If we found any bad characters, stop and return them along with an error message.
	if len(odds) > 0 {
		return odds, fmt.Errorf("unsupported character: %c", odds)
	}
	
	// Return nothing if all characters are valid and safe to use.
	return nil, nil
}