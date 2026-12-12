package utils

import (
	"os"
	"strings"
)

// ReadFile reads the content of a file and returns it as a string
// It trims trailing newlines which are common in AoC inputs but often unwanted
func ReadFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(content)), nil
}
