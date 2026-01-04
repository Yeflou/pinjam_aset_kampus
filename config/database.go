package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// Try to load .env file, but don't fail if it doesn't exist
	_ = godotenv.Load()

	// Check if we should use SQLite (for development) or PostgreSQL
	dbType := os.Getenv("DB_TYPE")
	if dbType == "" {
		dbType = "sqlite" // Default to SQLite for easier development
	}

	var database *gorm.DB
	var err error

	if dbType == "sqlite" {
		// Use SQLite for development
		database, err = gorm.Open(sqlite.Open("pinjam_aset.db"), &gorm.Config{})
		if err != nil {
			panic("Gagal koneksi ke SQLite database!")
		}
		fmt.Println("🚀 Koneksi ke SQLite Database Berhasil!")
	} else {
		// Use PostgreSQL for production
		// 2. Ambil data dari .env
		dbHost := os.Getenv("DB_HOST")
		dbUser := os.Getenv("DB_USER")
		dbPass := os.Getenv("DB_PASSWORD")
		dbName := os.Getenv("DB_NAME")
		dbPort := os.Getenv("DB_PORT")

		// 3. Susun string koneksi (DSN)
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
			dbHost, dbUser, dbPass, dbName, dbPort)

		// 4. Buka koneksi ke PostgreSQL
		database, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("Gagal koneksi ke PostgreSQL database!")
		}
		fmt.Println("🚀 Koneksi ke PostgreSQL Database Berhasil!")
	}

	// 5. Simpan koneksi ke variabel global DB
	DB = database
}