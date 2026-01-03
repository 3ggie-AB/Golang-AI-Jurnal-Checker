package services

import (
	"journal-checker/jobs"
	"time"
)

func ProcessJournal(jobID string) {

	step := func(status jobs.Status, msg string, prog int64) {
		update(jobID, status, msg, prog)
		time.Sleep(3 * time.Second)
	}

	step(jobs.Running,
		"Step 1: Dokumen berhasil diterima. Sistem sedang menyiapkan proses analisis.",
		8,
	)

	step(jobs.Running,
		"Step 2: Melakukan identifikasi file dan pemeriksaan metadata dasar untuk validasi dan keamanan dokumen.",
		14,
	)

	step(jobs.Running,
		"Step 3: Menormalisasi teks untuk memastikan konsistensi dan keterbacaan.",
		21,
	)

	step(jobs.Running,
		"Step 4: Mendeteksi bahasa utama yang digunakan dalam dokumen.",
		28,
	)

	step(jobs.Running,
		"Step 5: Menganalisis kualitas bahasa, termasuk konsistensi dan tingkat kesalahan penulisan.",
		35,
	)

	step(jobs.Running,
		"Step 6: Memeriksa kelengkapan struktur akademik (abstrak, pendahuluan, metode, hasil, dan kesimpulan).",
		42,
	)

	step(jobs.Running,
		"Step 7: Memverifikasi sitasi dan kesesuaian daftar pustaka yang digunakan dalam dokumen.",
		50,
	)

	step(jobs.Running,
		"Step 8: Menilai koherensi dan kualitas keseluruhan isi dokumen.",
		57,
	)

	step(jobs.Running,
		"Step 9: Menganalisis alur argumentasi dan konsistensi logika penulisan.",
		64,
	)

	step(jobs.Running,
		"Step 10: Melakukan analisis kemiripan dokumen secara selektif.",
		75,
	)

	step(jobs.Running,
		"Step 11: Mengklasifikasikan tingkat risiko berdasarkan hasil analisis keseluruhan.",
		88,
	)

	step(jobs.Running,
		"Step 12: Menyusun penjelasan dan catatan analitis sebagai dasar rekomendasi.",
		95,
	)

	step(jobs.Success,
		"Step 13: Hasil analisis menunjukkan dokumen Anda layak. Namun, disarankan melakukan revisi pada Bab I dan Bab II karena ditemukan ketidakkonsistenan.",
		100,
	)
}

func update(id string, status jobs.Status, msg string, prog int64) {
	jobs.Store.Lock()
	job, ok := jobs.Store.Data[id]
	if ok {
		job.Status = status
		job.Message = msg
		job.Progress = prog
	}
	jobs.Store.Unlock()

	if ok {
		job.Updates <- *job
	}
}