package libs

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// Embedding request struct
type EmbeddingRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

// Embedding response struct
type EmbeddingResponse struct {
	Object string `json:"object"`
	Data   []struct {
		Object    string    `json:"object"`
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
}

// CallEmbeddingAPI sends text to the embeddings endpoint
func CallEmbeddingAPI(input string) (*EmbeddingResponse, error) {
	url := "http://127.0.0.1:1234/v1/embeddings"

	reqBody := EmbeddingRequest{
		Model: "text-embedding-all-minilm-l6-v2-embedding",
		Input: input,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var embedResp EmbeddingResponse
	if err := json.Unmarshal(body, &embedResp); err != nil {
		return nil, err
	}

	return &embedResp, nil
}
