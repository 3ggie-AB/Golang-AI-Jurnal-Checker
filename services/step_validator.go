package services

import (
	"strings"
	"fmt"
)

type ValidationResult struct {
	Valid       bool
	Message     string
	FullText    string
	WordCount   int
	StructureScore int
	FileType    string
	Sections    map[string]bool
}

func ValidateFile(path string) (*ValidationResult, error) {
	text, err := ExtractText(path)
	if err != nil {
		return nil, err
	}

	words := len(strings.Fields(text))
	fmt.Println("Panjang Kata Dokumen : ", words)
	if words < 300 {
		return &ValidationResult{
			FullText: text,
			Valid:   false,
			Message: "Dokumen terlalu pendek atau tidak memiliki isi teks yang cukup.",
			StructureScore: 0,
		}, nil
	}

	sections := DetectStructure(text)
	score := 0

	if sections["abstrak"]     { score += 20 }
	if sections["pendahuluan"] { score += 15 }
	if sections["metode"]      { score += 20 }
	if sections["hasil"]       { score += 20 }
	if sections["kesimpulan"]  { score += 15 }
	if sections["pustaka"]     { score += 10 }

	
	if score < 40 {
		return &ValidationResult{
			Valid: true,
			FullText: text,
			WordCount: words,
			Message: "Struktur dokumen sangat minim. Hasil analisis lanjutan mungkin kurang akurat.",
			StructureScore: score,
			Sections: sections,
		}, nil
	}

	return &ValidationResult{
		Valid:     true,
		FullText: text,
		WordCount: words,
		StructureScore: score,
		Sections:  sections,
	}, nil
}
