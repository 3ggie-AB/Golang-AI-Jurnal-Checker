package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type WebSimilarityResult struct {
	MatchedQueries int
	TotalQueries   int
	RiskLevel      string
	Details        []string
}

func CheckWebSimilarity(sentences []string) (*WebSimilarityResult, error) {
	apiKey := os.Getenv("SERPAPI_KEY")
	fmt.Println("SERPAPI_KEY :", apiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("SERPAPI_KEY not set")
	}

	client := &http.Client{Timeout: 10 * time.Second}

	matches := 0
	details := []string{}

	for _, sentence := range sentences {
		query := url.QueryEscape(sentence)

		apiURL := fmt.Sprintf(
			"https://serpapi.com/search.json?q=%s&engine=google&num=1&api_key=%s",
			query,
			apiKey,
		)

		resp, err := client.Get(apiURL)
		if err != nil {
			continue
		}

		var result map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if organic, ok := result["organic_results"].([]interface{}); ok && len(organic) > 0 {
			item := organic[0].(map[string]interface{})
			snippet, _ := item["snippet"].(string)

			if snippet != "" && SimilarText(sentence, snippet) > 0.7 {
				matches++
				details = append(details, sentence)
			}
		}

		time.Sleep(700 * time.Millisecond) // rate-limit safe
	}

	risk := "Low"
	ratio := float64(matches) / float64(len(sentences))

	switch {
	case ratio > 0.6:
		risk = "High"
	case ratio > 0.3:
		risk = "Medium"
	}

	return &WebSimilarityResult{
		MatchedQueries: matches,
		TotalQueries:   len(sentences),
		RiskLevel:      risk,
		Details:        details,
	}, nil
}

func SimilarText(a, b string) float64 {
	aWords := strings.Fields(strings.ToLower(a))
	bWords := strings.Fields(strings.ToLower(b))

	match := 0
	for _, w := range aWords {
		for _, bw := range bWords {
			if w == bw {
				match++
				break
			}
		}
	}

	return float64(match) / float64(len(aWords))
}

func ExtractLongSentences(text string) []string {
	sentences := strings.Split(text, ".")
	var result []string

	for _, s := range sentences {
		if len(strings.Fields(s)) > 15 {
			result = append(result, strings.TrimSpace(s))
		}
		if len(result) >= 7 {
			break
		}
	}
	return result
}
