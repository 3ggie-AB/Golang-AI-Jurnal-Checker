package services

import "math"

type StructuralAnalysis struct {
	SectionOrderScore  float64
	SectionLengthScore float64
	ParagraphVariety   float64
	TemplateRisk       string
}

func AnalyzeStructure(sections map[string]string) StructuralAnalysis {
	orderScore := scoreSectionOrder(sections)
	lengthScore := scoreSectionLength(sections)
	varietyScore := scoreParagraphVariety(sections)

	risk := "Low"
	if orderScore < 0.5 && varietyScore < 0.4 {
		risk = "High"
	} else if orderScore < 0.7 || varietyScore < 0.6 {
		risk = "Medium"
	}

	return StructuralAnalysis{
		SectionOrderScore:  orderScore,
		SectionLengthScore: lengthScore,
		ParagraphVariety:   varietyScore,
		TemplateRisk:       risk,
	}
}

func scoreSectionOrder(sections map[string]string) float64 {
	expected := []string{
		"abstrak",
		"pendahuluan",
		"metode",
		"hasil",
		"kesimpulan",
	}

	score := 0
	for _, sec := range expected {
		if sections[sec] != "" {
			score++
		}
	}

	return float64(score) / float64(len(expected))
}

func scoreParagraphVariety(sections map[string]string) float64 {
	totalVar := 0.0
	count := 0

	for _, text := range sections {
		paras := splitParagraphs(text)
		if len(paras) < 2 {
			continue
		}

		lengths := []float64{}
		for _, p := range paras {
			lengths = append(lengths, float64(len(p)))
		}

		std := stdDeviation(lengths)
		if std > 50 {
			totalVar += 1
		}
		count++
	}

	if count == 0 {
		return 0.5
	}

	return totalVar / float64(count)
}

func stdDeviation(nums []float64) float64 {
	mean := 0.0
	for _, n := range nums {
		mean += n
	}
	mean /= float64(len(nums))

	var sum float64
	for _, n := range nums {
		sum += math.Pow(n-mean, 2)
	}

	return math.Sqrt(sum / float64(len(nums)))
}
