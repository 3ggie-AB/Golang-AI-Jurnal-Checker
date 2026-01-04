package services

import (
	"regexp"
	"strings"
)

type CitationAnalysis struct {
	TotalCitations   int
	UniqueCitations  int
	RepeatedPatterns int
	CitationDensity  float64
	SequenceRisk     string
	Message          string
}

func AnalyzeCitations(text string) CitationAnalysis {
	citations := extractCitations(text)
	total := len(citations)

	uniqueMap := map[string]int{}
	for _, c := range citations {
		uniqueMap[c]++
	}

	repeated := 0
	for _, count := range uniqueMap {
		if count > 3 {
			repeated++
		}
	}

	density := float64(total) / float64(len(strings.Fields(text))+1)

	risk := "Low"
	msg := "Pola sitasi terlihat normal."

	if repeated > 3 || density > 0.05 {
		risk = "Medium"
		msg = "Terdapat pola sitasi berulang yang perlu diperiksa."
	}

	if repeated > 6 || density > 0.08 {
		risk = "High"
		msg = "Pola sitasi sangat repetitif, indikasi reuse template atau self-plagiarism."
	}

	return CitationAnalysis{
		TotalCitations:   total,
		UniqueCitations: len(uniqueMap),
		RepeatedPatterns: repeated,
		CitationDensity:  density,
		SequenceRisk:     risk,
		Message:          msg,
	}
}

func extractCitations(text string) []string {
	var results []string

	// Numeric citation: [1], [2]
	reNumeric := regexp.MustCompile(`\[\d+\]`)
	results = append(results, reNumeric.FindAllString(text, -1)...)

	// Author-year citation: (Smith, 2020)
	reAuthor := regexp.MustCompile(`\([A-Z][a-z]+,\s?\d{4}\)`)
	results = append(results, reAuthor.FindAllString(text, -1)...)

	return results
}

func scoreSectionLength(sections map[string]string) float64 {
	totalLen := 0
	count := 0
	for _, text := range sections {
		if text == "" {
			continue
		}
		totalLen += len(strings.Fields(text))
		count++
	}
	if count == 0 {
		return 0.5
	}
	avg := float64(totalLen) / float64(count)
	// normalisasi antara 0-1 (anggap 300 kata ideal per section)
	score := avg / 300
	if score > 1 {
		score = 1
	}
	return score
}
