package controllers

import (
	"encoding/json"
	"log"
	"net/http"

	"kbtree/dto"
	"kbtree/libs"
	"kbtree/repository"
	"kbtree/services"
)

// SearchTree handles a basic vector search
func SearchTree(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request: POST /api/v1/search")

	var req dto.SearchRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("Invalid request payload:", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.Threshold <= 0 {
		req.Threshold = 0.35
	}
	log.Printf("Query: %s | Threshold: %f\n", req.Query, req.Threshold)

	nodes := services.Search(req.Query, req.Threshold)
	log.Printf("Found %d nodes matching query\n", len(nodes))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(nodes); err != nil {
		log.Println("Error encoding nodes:", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// SearchAIResponseDTO defines the response for AI-enhanced search
type SearchAIResponseDTO struct {
	Answer string            `json:"answer"`
	Nodes  []repository.Node `json:"nodes"` // optional: simplified node info
}

// SearchTreeAI handles AI-enhanced query over nodes
func SearchTreeAI(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request: POST /api/v1/search/ai")

	var req dto.SearchRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("Invalid request payload:", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.Threshold <= 0 {
		req.Threshold = 0.35
	}
	log.Printf("Query: %s | Threshold: %f\n", req.Query, req.Threshold)

	nodes := services.Search(req.Query, req.Threshold)
	log.Printf("Found %d nodes matching query\n", len(nodes))

	// Concatenate context from all nodes
	context := ""
	for _, node := range nodes {
		context += node.Content + "\n"
	}

	messages := []libs.Message{
		{
			Role: "system",
			Content: `You are a question-answering AI. Answer the user's question 
			using only the provided CONTEXT: ` + context,
		},
		{
			Role:    "user",
			Content: "QUESTION: " + req.Query,
		},
	}

	// Call AI/chat API
	res, err := libs.CallChatAPI(messages, 0.5, 1024)
	if err != nil {
		log.Println("Error calling AI API:", err)
		http.Error(w, "Failed to get response from AI: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("AI response generated successfully")

	response := SearchAIResponseDTO{
		Answer: res.Choices[0].Message.Content,
		Nodes:  nodes,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Error encoding AI response:", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
