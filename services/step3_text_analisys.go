package services

import (
	"strings"
	"unicode"
)

type TextAnalysisResult struct {
	Language   string
	NoiseRatio float64
	HasText    bool
	Message    string
}

func AnalyzeText(text string) TextAnalysisResult {
	var letters, noise int

	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
		} else if !unicode.IsSpace(r) && !unicode.IsDigit(r) {
			noise++
		}
	}

	total := letters + noise
	noiseRatio := 0.0
	if total > 0 {
		noiseRatio = float64(noise) / float64(total)
	}

	hasText := letters > 200

	lang := detectLanguage(text)

	msg := "Teks terdeteksi normal."
	if noiseRatio > 0.4 {
		msg = "Teks mengandung banyak noise atau format rusak."
	}

	return TextAnalysisResult{
		Language:   lang,
		NoiseRatio: noiseRatio,
		HasText:    hasText,
		Message:    msg,
	}
}

func contains(list []string, word string) bool {
	for _, w := range list {
		if w == word {
			return true
		}
	}
	return false
}

func detectLanguage(text string) string {
	text = strings.ToLower(text)

	words := strings.Fields(text)

	idWords := map[string]bool{
		"yang": true, "dan": true, "dari": true, "dengan": true,
		"untuk": true, "pada": true, "adalah": true,
		"sebagai": true, "dalam": true, "penelitian": true,
	}

	enWords := map[string]bool{
		"the": true, "and": true, "of": true, "with": true,
		"for": true, "from": true, "is": true, "are": true,
		"this": true, "that": true, "research": true,
	}

	idCount := 0
	enCount := 0

	for _, w := range words {
		w = strings.Trim(w, ".,;:()[]{}\"'")

		if idWords[w] {
			idCount++
		}
		if enWords[w] {
			enCount++
		}
	}

	total := idCount + enCount
	if total == 0 {
		return "unknown"
	}

	idRatio := float64(idCount) / float64(total)
	enRatio := float64(enCount) / float64(total)

	switch {
	case enRatio >= 0.8:
		return "Inggris"
	case idRatio >= 0.8:
		return "Indonesia"
	case enRatio >= 0.6:
		return "Dominan Inggris"
	case idRatio >= 0.6:
		return "Dominan Indonesia"
	default:
		return "Mix Indonesia dan Inggris"
	}
}