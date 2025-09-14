package dto

// DocumentDTO defines the request payload for creating/updating a document
type DocumentDTO struct {
	Title   string `json:"title" validate:"required"`
	Author  string `json:"author"`
	Source  string `json:"source"`
	Tags    string `json:"tags"`
	Content string `json:"content" validate:"required"`
}
