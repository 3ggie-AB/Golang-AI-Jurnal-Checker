package helpers

import (
	"os"
	"strconv"
	"strings"
)

func MaxFileSize() int64 {
	mb, err := strconv.Atoi(os.Getenv("MAX_FILE_SIZE_MB"))
	if err != nil || mb <= 0 {
		mb = 10 // default fallback
	}
	return int64(mb) * 1024 * 1024
}

func AllowedExtensions() map[string]bool {
	raw := os.Getenv("ALLOWED_FILE_EXT")
	if raw == "" {
		raw = "pdf,doc,docx"
	}

	exts := strings.Split(raw, ",")
	result := make(map[string]bool)

	for _, ext := range exts {
		result["."+strings.ToLower(strings.TrimSpace(ext))] = true
	}

	return result
}
