package services

import (
	"math"
	"strings"
	"regexp"
)

type SemanticResult struct {
	Similarity float64
	Risk       string
	Message    string
}

func SemanticSimilarity(textA, textB string) SemanticResult {
	vecA := termFrequency(textA)
	vecB := termFrequency(textB)

	score := cosineSimilarity(vecA, vecB)

	risk := "Low"
	msg := "Kemiripan semantik rendah."

	if score > 0.6 {
		risk = "Medium"
		msg = "Terdapat kemiripan ide yang cukup signifikan."
	}

	if score > 0.8 {
		risk = "High"
		msg = "Kemiripan ide sangat tinggi, indikasi parafrase kuat."
	}

	return SemanticResult{
		Similarity: score,
		Risk:       risk,
		Message:    msg,
	}
}

func normalizeText(text string) string {
	text = strings.ToLower(text)
	reSymbols := regexp.MustCompile(`[^a-z\s]+`)
	text = reSymbols.ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	return text
}

func termFrequency(text string) map[string]float64 {
	tf := make(map[string]float64)
	words := strings.Fields(normalizeText(text))

	for _, w := range words {
		tf[w]++
	}

	for k := range tf {
		tf[k] /= float64(len(words))
	}

	return tf
}

func cosineSimilarity(a, b map[string]float64) float64 {
	var dot, magA, magB float64

	for k, v := range a {
		dot += v * b[k]
		magA += v * v
	}

	for _, v := range b {
		magB += v * v
	}

	if magA == 0 || magB == 0 {
		return 0
	}

	return dot / (math.Sqrt(magA) * math.Sqrt(magB))
}
