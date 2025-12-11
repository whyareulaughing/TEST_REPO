package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type AIService struct {
	BaseURL string
	Client  *http.Client
}

func NewAIService(baseURL string) *AIService {
	return &AIService{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 30 * time.Second},
	}
}

type AIRequest struct {
	Data string `json:"data"`
}

type AIResponse struct {
	Content  string `json:"content"`
	Finished bool   `json:"finished"`
}

func (s *AIService) ChatPrompt(promptData string) (*AIResponse, error) {
	reqBody := AIRequest{Data: promptData}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := s.Client.Post(s.BaseURL+"/prompt", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("AI Service returned status: %d", resp.StatusCode)
	}

	var aiResp AIResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		return nil, err
	}

	return &aiResp, nil
}
