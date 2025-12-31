package controllers

import (
	"net/http"
	"pinjam_aset_kampus/config"
	"pinjam_aset_kampus/models"
	"time"

	"github.com/gin-gonic/gin"
)

// A. HALAMAN RIWAYAT (MANAJEMEN - Ada Tombol Aksi)
func IndexLoans(c *gin.Context) {
	var loans []models.Loan
	config.DB.Preload("User").Preload("Item").Order("created_at desc").Find(&loans)

	// Cek status terlambat untuk setiap peminjaman
	now := time.Now()
	for i := range loans {
		// Bandingkan dengan tanggal saja (abaikan waktu)
		dueDate := loans[i].DueDate
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		if loans[i].Status == "dipinjam" && today.After(dueDate) {
			loans[i].Status = "terlambat"
		}
	}

	// Ambil parameter success untuk notifikasi
	success := c.Query("success")

	c.HTML(http.StatusOK, "admin/loans.html", gin.H{
		"Loans":   loans,
		"Success": success,
	})
}

// B. HALAMAN LAPORAN (ANALISA - Filter User & Bulan)
func IndexReports(c *gin.Context) {
	var loans []models.Loan
	var users []models.User

	// Query Dasar
	query := config.DB.Preload("User").Preload("Item").Order("created_at desc")

	// 1. Filter: Per Mahasiswa
	userID := c.Query("user_id")
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	// 2. Filter: Per Bulan
	month := c.Query("month")
	if month != "" {
		// PostgreSQL syntax untuk ambil bulan dari tanggal
		query = query.Where("TO_CHAR(borrow_date, 'YYYY-MM') = ?", month)
	}

	query.Find(&loans)

	// Cek status untuk setiap peminjaman
	now := time.Now()
	for i := range loans {
		// Jika sudah dikembalikan tapi terlambat, ubah status jadi "terlambat"
		if loans[i].ReturnDate != nil && loans[i].ReturnDate.After(loans[i].DueDate) {
			loans[i].Status = "terlambat"
		}
		// Jika masih dipinjam dan sudah melewati due date, status "terlambat"
		if loans[i].Status == "dipinjam" && now.After(loans[i].DueDate) {
			loans[i].Status = "terlambat"
		}
	}

	// Ambil data user untuk dropdown filter
	config.DB.Where("role = ?", "user").Find(&users)

	c.HTML(http.StatusOK, "admin/reports.html", gin.H{
		"Loans":         loans,
		"Users":         users,
		"SelectedUser":  userID,
		"SelectedMonth": month,
	})
}