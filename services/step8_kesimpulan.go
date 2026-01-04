package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type GroqChatRequest struct {
	Model               string            `json:"model"`
	Messages            []GroqChatMessage `json:"messages"`
	Temperature         float64           `json:"temperature,omitempty"`
	MaxCompletionTokens int               `json:"max_completion_tokens,omitempty"`
	TopP                float64           `json:"top_p,omitempty"`
	Stream              bool              `json:"stream,omitempty"`
	ReasoningEffort     string            `json:"reasoning_effort,omitempty"`
	Stop                interface{}       `json:"stop,omitempty"`
}

type GroqChatMessage struct {
	Role    string `json:"role"`    // "user" / "system"
	Content string `json:"content"` // text
}

type GroqChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"` // <-- INI teks aslinya
		} `json:"message"`
	} `json:"choices"`
}

func GetGroqAIResponse(prompt string) (string, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("GROQ_API_KEY not set")
	}

	reqBody := GroqChatRequest{
		Model: "openai/gpt-oss-120b",
		Messages: []GroqChatMessage{
			{Role: "user", Content: prompt},
		},
		Temperature:         1,
		MaxCompletionTokens: 8192,
		TopP:                1,
		Stream:              false,
		ReasoningEffort:     "medium",
	}

	data, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	fmt.Println("Raw GROQ Response: ", string(bodyBytes)) // 🔹 buat debug

	var groqResp GroqChatResponse
	if err := json.Unmarshal(bodyBytes, &groqResp); err != nil {
		return "", err
	}

	// Ambil konten dari choices[0].message.content
	if len(groqResp.Choices) > 0 {
		return groqResp.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("response tidak mengandung output_text")
}
