package services

import "strings"

func DetectStructure(text string) map[string]bool {
	text = strings.ToLower(text)

	check := func(keys ...string) bool {
		for _, k := range keys {
			if strings.Contains(text, k) {
				return true
			}
		}
		return false
	}

	return map[string]bool{
		"abstrak":     check("abstrak", "abstract"),
		"pendahuluan": check("pendahuluan", "introduction"),
		"metode":      check("metode", "methodology", "methods"),
		"hasil":       check("hasil", "results", "discussion"),
		"kesimpulan":  check("kesimpulan", "conclusion"),
		"pustaka":     check("daftar pustaka", "references"),
	}
}
