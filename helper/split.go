package helper

import "strings"

// SplitInput cuts a block of text into a list of separate lines.
func SplitInput(input string) []string {
	// Standardise Windows-style line breaks (\r\n) into simple line breaks (\n).
	input = strings.ReplaceAll(input, "\r\n", "\n")
	
	// Cut the text everywhere there is a line break and return it as a list.
	return strings.Split(input, "\n")
}