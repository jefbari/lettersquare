package main

import (
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Name         string `gorm:"not null"`
	Email        string `gorm:"not null;uniqueIndex"`
	PasswordHash string `gorm:"not null"`
	PhotoName    string `gorm:"not null;default:''"`
	IsAdmin      bool   `gorm:"not null;default:false"`
	IsBlocked    bool   `gorm:"not null;default:false"` // diblokir admin, nggak bisa login
	CreatedAt    time.Time
}

// Session nyatet siapa yang lagi login
type Session struct {
	TokenHash string `gorm:"primaryKey"`
	UserID    uint   `gorm:"not null;index"`
	User      User
	ExpiresAt time.Time `gorm:"not null"`
}

// Movie nyimpen data film dari TMDB. ID-nya sama dengan ID di TMDB.
type Movie struct {
	ID         uint      `gorm:"primaryKey;autoIncrement:false"`
	Title      string    `gorm:"not null"`
	Year       string    `gorm:"not null;default:''"`
	PosterPath string    `gorm:"not null;default:''"`
	FetchedAt  time.Time `gorm:"not null"`
}

// Satu user cuma punya satu review per film. Yang jaga database-nya langsung,
// jadi tetap aman walau tombolnya kepencet dua kali. Review lama (MovieID 0) nggak kena.
type Review struct {
	ID        uint `gorm:"primaryKey"`
	MovieID   uint `gorm:"not null;default:0;uniqueIndex:idx_reviews_user_movie,priority:2,where:movie_id > 0;index:idx_reviews_movie"` // 0 = review lama, judul dan posternya dari user
	UserID    uint `gorm:"not null;index;uniqueIndex:idx_reviews_user_movie,priority:1,where:movie_id > 0"`
	User      User
	Title     string `gorm:"not null"`
	Content   string `gorm:"not null"`
	Rating    int    `gorm:"not null;default:0"` // 1 sampai 5. 0 = review lama, belum ada rating
	ImageName string `gorm:"not null"`
	CreatedAt time.Time
	EditedAt  *time.Time // kosong kalau belum pernah diedit
}

// Like: satu user cuma bisa like satu review sekali
type Like struct {
	UserID   uint   `gorm:"primaryKey;autoIncrement:false"`
	ReviewID uint   `gorm:"primaryKey;autoIncrement:false;index"`
	User     User   `gorm:"constraint:OnDelete:CASCADE"`
	Review   Review `gorm:"constraint:OnDelete:CASCADE"` // review dihapus, like ikut kehapus
}

// Pin adalah film yang ditaruh manual sama admin di Red Carpet
type Pin struct {
	ID        uint   `gorm:"primaryKey"`
	MovieID   uint   `gorm:"not null;default:0"` // 0 = pilihan lama, judul dan posternya dari admin
	Title     string `gorm:"not null"`
	TitleKey  string `gorm:"not null;uniqueIndex"`
	ImageName string `gorm:"not null;default:''"`
	CreatedAt time.Time
}

// openDB buka database dan nyamain strukturnya dengan model di atas
func openDB(path string) (*gorm.DB, error) {
	db, err := connectDB(path)
	if err != nil {
		return nil, err
	}
	return db, migrate(db)
}

func migrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{}, &Session{}, &Movie{}, &Review{}, &Like{}, &Pin{})
}

// newDBLogger nyatet query yang gagal atau lambat tanpa isi datanya.
// Bawaan GORM ikut nyatet nilainya, termasuk email dan hash password.
func newDBLogger(writer logger.Writer) logger.Interface {
	return logger.New(writer, logger.Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true, // data nggak ketemu itu wajar, bukan error
		ParameterizedQueries:      true,
	})
}

func connectDB(path string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(path+"?_foreign_keys=on"), &gorm.Config{TranslateError: true, Logger: newDBLogger(log.Default())})
	if err != nil {
		return nil, err
	}

	// SQLite cuma bisa ditulis satu koneksi dalam satu waktu
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)

	return db, nil
}

func closeDB(db *gorm.DB) {
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.Close()
	}
}
