package controllers

import (
	"encoding/json"
	"log"
	"net/http"

	"kbtree/dto"
	"kbtree/services"
	"strconv"

	"github.com/gorilla/mux"
)

// GetAllDocs handles GET /docs and returns all documents in JSON
func GetAllDocs(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request: GET /api/v1/docs")

	docs, err := services.ListDocuments()
	if err != nil {
		log.Println("Error fetching documents:", err)
		http.Error(w, "Failed to fetch documents", http.StatusInternalServerError)
		return
	}

	log.Printf("Returning %d documents\n", len(docs))
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(docs); err != nil {
		log.Println("Error encoding documents:", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func GetDoc(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	log.Println("Received request: GET /api/v1/docs/", idStr)

	parsedID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Println("Invalid document ID:", idStr)
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}
	id := uint(parsedID)

	doc, err := services.GetDocumentByID(id)
	if err != nil {
		log.Println("Document not found:", id)
		http.Error(w, "Document Not Found", http.StatusNotFound)
		return
	}

	log.Println("Returning document ID:", id)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(doc); err != nil {
		log.Println("Error encoding document:", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func DeleteDoc(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	log.Println("Received request: DELETE /api/v1/docs/", idStr)

	parsedID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Println("Invalid document ID:", idStr)
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}
	id := uint(parsedID)

	err1 := services.DeleteDocument(id)
	if err1 != nil {
		log.Println("Error deleting document ID:", id, "Error:", err1)
		http.Error(w, err1.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Document deleted successfully ID:", id)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Document deleted successfully"})
}

func CreateDoc(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request: POST /api/v1/docs")

	var req dto.DocumentDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("Invalid request payload:", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	doc := services.AddDocument(req.Title, req.Author, req.Source, req.Tags, req.Content)
	log.Println("Document created successfully ID:", doc.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Document added successfully"})
}
