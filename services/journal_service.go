package services

import (
	"fmt"
	"strings"
	"journal-checker/jobs"
)

func ProcessJournal(jobID string) {
	// 1️⃣ Ambil job context
	jobs.Store.RLock()
	job, ok := jobs.Store.Data[jobID]
	jobs.Store.RUnlock()
	if !ok {
		return
	}

	update(jobID, jobs.Running, "Step 0 Selesai. Berhasil Upload File dan Validasi Tipe Dokumen.", 5)
	filePath := job.Input.FilePath

	// Step-1: Validate File & Word Count
	result, err := ValidateFile(filePath)
	if err != nil {
		update(jobID, jobs.Failed, "Gagal membaca file: "+err.Error(), 100)
		return
	}
	if !result.Valid {
		update(jobID, jobs.Failed, result.Message, 100)
		return
	}
	update(jobID, jobs.Running, fmt.Sprintf("Step 1 selesai. Dokumen valid (%d kata).", result.WordCount), 15)

	// Step-2: Academic Structure Check
	if result.StructureScore <= 20 {
		update(jobID, jobs.Failed, "Step 2 Gagal. Struktur sangat jelek, perbaiki jurnal dulu.", 100)
		return
	}
	update(jobID, jobs.Running, fmt.Sprintf("Step 2 selesai. Struktur %d Poin, cukup lanjut ke penilaian.", result.StructureScore), 25)

	fullText := result.FullText

	// Step-3: Text Presence & Language
	textAnalysis := AnalyzeText(fullText)
	if !textAnalysis.HasText {
		update(jobID, jobs.Failed, "Step 3 gagal. Dokumen tidak mengandung teks yang cukup.", 100)
		return
	}
	if textAnalysis.NoiseRatio > 0.4 {
		update(jobID, jobs.Running, "Step 3: Teks banyak noise, analisis lanjut bisa kurang akurat.", 30)
	}
	update(jobID, jobs.Running, fmt.Sprintf("Step 3 selesai. Bahasa: %s, Noise: %.2f%%", textAnalysis.Language, textAnalysis.NoiseRatio*100), 35)

	// Step-4: Quality Basic
	quality := AnalyzeQuality(fullText)
	if quality.Score < 40 {
		update(jobID, jobs.Failed, "Step 4 gagal. Kualitas penulisan rendah: "+strings.Join(quality.Warnings, "; "), 100)
		return
	}
	update(jobID, jobs.Running, fmt.Sprintf("Step 4 selesai. Skor Kualitas: %d (%s)", quality.Score, quality.Readability), 45)

	// Step-5: Quality / Coherence Signal (Advanced)
	qualityAdv := AnalyzeQuality(fullText)
	warnMsg := ""
	if len(qualityAdv.Warnings) > 0 {
		warnMsg = " ⚠️ " + strings.Join(qualityAdv.Warnings, "; ")
	}
	update(jobID, jobs.Running, fmt.Sprintf(
		"Step 5 selesai. Skor: %d (%s), Avg Sentence: %.1f kata, Lexical Diversity: %.2f.%s",
		qualityAdv.Score, qualityAdv.Readability, qualityAdv.AvgSentence, qualityAdv.LexicalRatio, warnMsg), 55)

	// Step-6: Citation Pattern Check
	citations := AnalyzeCitations(fullText)
	msgCite := fmt.Sprintf(
		"Step 6 selesai. Total Sitasi: %d, Unique: %d, Pola Repetitif: %d, Density: %.2f, Risiko: %s. %s",
		citations.TotalCitations, citations.UniqueCitations, citations.RepeatedPatterns,
		citations.CitationDensity, citations.SequenceRisk, citations.Message,
	)
	update(jobID, jobs.Running, msgCite, 65)

	// Step-7: Web Similarity Check
	sentences := ExtractLongSentences(fullText) // ambil 7 kalimat panjang
	webResult, err := CheckWebSimilarity(sentences)
	if err != nil {
		update(
			jobID,
			jobs.Failed,
			"Step 7 gagal cek web similarity: "+err.Error(),
			100,
		)
	} else {
		update(
			jobID,
			jobs.Running,
			fmt.Sprintf(
				"Step 7 selesai. Similarity Risk: %s (%d/%d kalimat terdeteksi di web)",
				webResult.RiskLevel,
				webResult.MatchedQueries,
				webResult.TotalQueries,
			),
			80,
		)
	}

	// Step-8: Kesimpulan & Saran AI via GROQ
	Step8_AI_Summary(jobID, result, textAnalysis, qualityAdv, citations, webResult)

}

// ---------- STEP 8: GROQ AI SUMMARY ----------
func Step8_AI_Summary(jobID string, result *ValidationResult, analysis TextAnalysisResult, quality QualityResult, citations CitationAnalysis, webResult *WebSimilarityResult) {
	prompt := fmt.Sprintf(`
Analisis jurnal:
- Struktur: %d Poin
- Bahasa: %s, Noise %.2f%%
- Kualitas: %d (%s), Avg Sentence %.1f, Lexical Diversity %.2f
- Sitasi: Total %d, Unique %d, Pola Repetitif %d, Density %.2f, Risiko %s
- Web similarity: %v


Tugas AI:
Buat kesimpulan singkat dan saran perbaikan untuk penulis berdasarkan **data di atas**. Jangan menambahkan isi jurnal secara literal.
Format:
Kesimpulan: ...
Saran: ...
`, result.StructureScore,
		analysis.Language, analysis.NoiseRatio*100,
		quality.Score, quality.Readability, quality.AvgSentence, quality.LexicalRatio,
		citations.TotalCitations, citations.UniqueCitations, citations.RepeatedPatterns, citations.CitationDensity, citations.SequenceRisk,
		webResult,
	)

	response, err := GetGroqAIResponse(prompt)
	if err != nil {
		update(jobID, jobs.Running, "Step 8 gagal generate kesimpulan AI: "+err.Error(), 95)
		return
	}

	update(jobID, jobs.Running, "Step 8 selesai: Kesimpulan & Saran AI\n"+response, 95)
	update(jobID, jobs.Success, "Semua Step Selesai, Silahkan Klik Button Hasil untuk Melihat Analisa.", 100)
}

func update(id string, status jobs.Status, msg string, prog int64) {
	jobs.Store.Lock()
	job, ok := jobs.Store.Data[id]
	jobs.Store.Unlock()

	if !ok {
		return
	}

	job.Status = status
	job.Message = msg
	job.Progress = prog

	select {
	case job.Updates <- *job:
	default:
	}
}

func extractSection(sections map[string]string, key string) string {
	if val, ok := sections[key]; ok {
		return val
	}
	return ""
}

func getReferenceText() string {
	return "This is a reference abstract or conclusion used for semantic comparison."
}

func extractSectionFromText(text, startHeading, endHeading string) string {
	text = strings.ToLower(text)
	startIdx := strings.Index(text, strings.ToLower(startHeading))
	if startIdx == -1 {
		return ""
	}
	startIdx += len(startHeading)

	endIdx := len(text)
	if endHeading != "" {
		if idx := strings.Index(text[startIdx:], strings.ToLower(endHeading)); idx != -1 {
			endIdx = startIdx + idx
		}
	}

	return strings.TrimSpace(text[startIdx:endIdx])
}
