package services

import (
	"strings"
	"unicode"
)

type QualityResult struct {
	Score        int
	Readability  string
	AvgSentence  float64
	LexicalRatio float64
	Warnings     []string
}

func AnalyzeQuality(text string) QualityResult {
	sentences := splitSentences(text)
	words := splitWords(text)
	paragraphs := splitParagraphs(text)

	warnings := []string{}
	score := 100

	// 1️⃣ Avg sentence length
	avgSentence := 0.0
	if len(sentences) > 0 {
		avgSentence = float64(len(words)) / float64(len(sentences))
	}

	if avgSentence < 10 {
		score -= 15
		warnings = append(warnings, "Kalimat terlalu pendek, mirip gaya non-akademik.")
	} else if avgSentence > 35 {
		score -= 10
		warnings = append(warnings, "Kalimat terlalu panjang dan sulit dibaca.")
	}

	// 2️⃣ Lexical diversity
	unique := map[string]bool{}
	for _, w := range words {
		unique[w] = true
	}
	lexRatio := float64(len(unique)) / float64(len(words))

	if lexRatio < 0.35 {
		score -= 20
		warnings = append(warnings, "Kosakata terlalu repetitif.")
	}

	// 3️⃣ Paragraph coherence
	shortPara := 0
	for _, p := range paragraphs {
		if len(splitWords(p)) < 40 {
			shortPara++
		}
	}

	if shortPara > len(paragraphs)/2 {
		score -= 15
		warnings = append(warnings, "Banyak paragraf terlalu pendek.")
	}

	// 4️⃣ Bullet abuse
	bulletCount := strings.Count(text, "\n- ") + strings.Count(text, "\n• ")
	if bulletCount > 10 {
		score -= 10
		warnings = append(warnings, "Terlalu banyak bullet point.")
	}

	if score < 0 {
		score = 0
	}

	readability := "high"
	if score < 60 {
		readability = "low"
	} else if score < 80 {
		readability = "medium"
	}

	return QualityResult{
		Score:        score,
		Readability:  readability,
		AvgSentence:  avgSentence,
		LexicalRatio: lexRatio,
		Warnings:     warnings,
	}
}

func splitSentences(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == '.' || r == '!' || r == '?'
	})
}

func splitWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
}

func splitParagraphs(text string) []string {
	return strings.Split(text, "\n\n")
}
