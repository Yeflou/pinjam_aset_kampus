package main

import (
	"pinjam_aset_kampus/controllers"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Koneksi Database - only if not just serving landing page
	// For development, we'll skip database connection for now
	// config.ConnectDatabase()

	// 2. Init Router Gin
	r := gin.Default()

	// 3. Load semua file HTML dari folder views
	r.LoadHTMLGlob("views/**/*.html")

	// 4. Serve static files (CSS, JS, images)
	r.Static("/static", "./static")

	// --- A. ROUTE PUBLIK (Tanpa Login) ---

	// Landing page
	r.GET("/", controllers.ShowLandingPage)

	// Halaman Auth
	r.GET("/login", controllers.ShowLoginPage)
	r.POST("/login", controllers.Login)

	r.GET("/register", controllers.ShowRegisterPage)
	r.POST("/register", controllers.Register)

	r.GET("/logout", controllers.Logout)

	// Database-dependent routes are commented out for landing page demo
	/*
	// [TESTING ONLY] Route buat admin & user cepat (Hapus kalau sudah production)
	r.GET("/buat-akun-test", func(c *gin.Context) {
		// Bikin Admin
		hashAdmin, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		config.DB.Create(&models.User{Name: "Super Admin", Email: "super@admin.com", Password: string(hashAdmin), Role: "admin"})

		// Bikin Mahasiswa
		hashMhs, _ := bcrypt.GenerateFromPassword([]byte("mhs123"), bcrypt.DefaultCost)
		config.DB.Create(&models.User{Name: "Budi Santoso", Email: "budi@mhs.ac.id", Password: string(hashMhs), Role: "user"})

		c.String(200, "Akun Admin (super@admin.com / admin123) & User (budi@mhs.ac.id / mhs123) berhasil dibuat!")
	})

	// [TESTING ONLY] Route untuk membuat data peminjaman terlambat
	r.GET("/test-late-loan", func(c *gin.Context) {
		// Buat data peminjaman yang sudah terlambat (DueDate kemarin)
		yesterday := time.Now().AddDate(0, 0, -1)

		// Cari user dan item yang ada
		var user models.User
		var item models.Item

		config.DB.Where("role = ?", "user").First(&user)
		config.DB.Where("stock > ?", 0).First(&item)

		if user.ID == 0 || item.ID == 0 {
			c.String(400, "Tidak ada user atau item untuk testing. Jalankan /buat-akun-test terlebih dahulu")
			return
		}

		// Buat peminjaman dengan DueDate kemarin
		lateLoan := models.Loan{
			UserID:     user.ID,
			ItemID:     item.ID,
			BorrowDate: time.Now().AddDate(0, 0, -3), // 3 hari yang lalu
			DueDate:    yesterday,                      // Kemarin harus dikembalikan
			Status:     "dipinjam",
			Notes:      "Testing terlambat",
		}

		config.DB.Create(&lateLoan)

		// Kurangi stok
		item.Stock = item.Stock - 1
		config.DB.Save(&item)

		c.String(200, "Data peminjaman terlambat berhasil dibuat! ID: %d, DueDate: %s", lateLoan.ID, yesterday.Format("02 Jan 2006"))
	})

	// --- B. ROUTE ADMIN ---
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware("admin"))
	{
		admin.GET("/dashboard", controllers.DashboardAdmin)

		admin.GET("/items", controllers.IndexItems)
		admin.GET("/items/add", controllers.CreateItem)
		admin.POST("/items", controllers.StoreItem)

		// TAMBAHKAN INI:
		admin.GET("/loans", controllers.IndexLoans)

		admin.GET("/reports", controllers.IndexReports)
		admin.POST("/return", controllers.ReturnLoan)
		admin.POST("/remind", controllers.SendReminder)

		admin.GET("/items/edit", controllers.EditItem)     // Form Edit
		admin.POST("/items/update", controllers.UpdateItem) // Proses Update
		admin.POST("/items/delete", controllers.DeleteItem) // Proses Hapus// <--- Halaman Laporan
	}

	// --- C. ROUTE USER (Wajib Login sebagai User) ---
	user := r.Group("/user")
	user.Use(middleware.AuthMiddleware("user"))
	{
		user.GET("/dashboard", controllers.DashboardUser)

		// TAMBAHKAN INI:
		user.GET("/pinjam", controllers.CreateLoan)  // Form Pinjam
		user.POST("/pinjam", controllers.StoreLoan)  // Proses Pinjam
		user.GET("/history", controllers.HistoryLoan) // Riwayat
	}
	*/
	// 4. Jalankan Server
	r.Run(":8080")
}
