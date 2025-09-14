package utils

import "strings"

// TextSplitter splits text into chunks with optional overlap.
// If chunkSize <= 0, it defaults to 512.
// If overlap < 0, it defaults to 0.
// overlap must be smaller than chunkSize to avoid infinite loops.
func TextSplitter(text string, chunkSize, overlap int) []string {
	if chunkSize <= 0 {
		chunkSize = 512
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= chunkSize {
		overlap = chunkSize - 1
	}

	var chunks []string
	content := strings.TrimSpace(text)
	runes := []rune(content)

	for start := 0; start < len(runes); start += chunkSize - overlap {
		end := start + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[start:end]))

		if end == len(runes) {
			break
		}
	}

	return chunks
}
