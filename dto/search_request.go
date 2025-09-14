package dto

type SearchRequestDTO struct {
	Query     string  `json:"query" validate:"required"`
	Threshold float32 `json:"threshold"` // e.g., 0.35
}
