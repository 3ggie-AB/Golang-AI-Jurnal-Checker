package control

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"journal-checker/helpers"
	"journal-checker/jobs"
	"journal-checker/services"
)

func CheckJournal(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Kamu belum upload file apa pun. Pilih file jurnal dulu ya ✨",
		})
	}

	// 🔒 size validation
	maxSize := helpers.MaxFileSize()
	if file.Size > maxSize {
		maxMB := maxSize / (1024 * 1024)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": fmt.Sprintf(
				"Ukuran file terlalu besar. Maksimal %d MB ya. Coba Upload File lain yang Lebih Kecil",
				maxMB,
			),
		})
	}

	// 🔒 extension validation
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !helpers.AllowedExtensions()[ext] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Format file tidak didukung. Format File Harus PDF, DOC, atau DOCX. Jadi Upload File Lain Aja.",
		})
	}

	// 🔒 sanitize filename
	
	jobID := uuid.NewString()
	filename := jobID + ext
	path := filepath.Join("uploads", filename)

	if err := c.SaveFile(file, path); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Terjadi kesalahan saat menyimpan file. Coba upload ulang ya.",
		})
	}

	jobs.Store.Lock()
	jobs.Store.Data[jobID] = &jobs.Job{
		ID:      jobID,
		Status:  jobs.Pending,
		Message: "Menunggu proses...",
		Progress: 20,
		Input: jobs.JobInput{
			FilePath: path,
			FileType: "pdf",
		},
		Updates:  make(chan jobs.Job, 5),
	}
	jobs.Store.Unlock()

	go services.ProcessJournal(jobID)

	return c.JSON(fiber.Map{
		"success": true,
		"job_id":  jobID,
		"message": "File berhasil diunggah. Siap di Analisa Cuy ✨",
		"url":     c.Protocol() + "://" + c.Hostname() + "/uploads/" + filename,
	})
}
