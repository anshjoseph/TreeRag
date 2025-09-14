package libs

import (
	"errors"
	"math"
)

// CosineSimilarity computes the cosine similarity between two float32 slices
func CosineSimilarity(a, b []float32) (float32, error) {
	if len(a) != len(b) {
		return 0, errors.New("vectors must have the same length")
	}

	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0, errors.New("zero vector provided")
	}

	return float32(dot / (math.Sqrt(normA) * math.Sqrt(normB))), nil
}
