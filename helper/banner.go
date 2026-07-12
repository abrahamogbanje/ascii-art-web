package helper

import (
	"errors"
	"os"
)

// LoadBanner opens and reads the template file for the chosen ASCII art style.
func LoadBanner(fileName string) ([]string, error) {
	// Read the entire text file from the "banner/" folder.
	fontFile, err := os.ReadFile("banner/" + fileName + ".txt")
	if err != nil {
		// Stop and return the error if the file cannot be opened.
		return nil, err
	}
	
	// Stop and return an error if the file is completely blank.
	if len(fontFile) == 0 {
		return nil, errors.New("empty banner file")
	}
	
	// Break the file text down into individual lines.
	fontFileLines := SplitInput(string(fontFile))
	
	// Check if the file has exactly 856 lines. If not, the file is broken.
	if len(fontFileLines) != 856 {
		return nil, errors.New("invalid file content")
	}
	
	// Return the list of lines if everything looks good.
	return fontFileLines, nil
}