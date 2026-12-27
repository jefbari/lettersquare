package main

import (
	"os"
	"path/filepath"
	"testing"
)

// newDataDir bikin folder data berisi satu user, satu review, satu session, dan satu gambar
func newDataDir(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	dataDir, backupDir := filepath.Join(root, "data"), filepath.Join(root, "backups")
	noError(t, os.MkdirAll(filepath.Join(dataDir, "uploads"), 0o755))
	noError(t, os.WriteFile(filepath.Join(dataDir, "uploads", "poster.jpg"), []byte("isi poster"), 0o644))

	db, err := openDB(filepath.Join(dataDir, dbFile))
	noError(t, err)
	defer closeDB(db)
	noError(t, db.Create(&User{ID: 1, Name: "Budi", Email: "budi@example.com", PasswordHash: "x"}).Error)
	noError(t, db.Create(&Review{UserID: 1, Title: "Kill Bill", Content: "Keren", Rating: 4, ImageName: "poster.jpg"}).Error)
	noError(t, db.Create(&Session{TokenHash: "token", UserID: 1}).Error)
	return dataDir, backupDir
}

func noError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func runSQL(t *testing.T, dataDir, sql string) {
	t.Helper()
	db, err := connectDB(filepath.Join(dataDir, dbFile))
	noError(t, err)
	defer closeDB(db)
	noError(t, db.Exec(sql).Error)
}

func countRows(t *testing.T, dataDir, table string) int64 {
	t.Helper()
	db, err := connectDB(filepath.Join(dataDir, dbFile))
	noError(t, err)
	defer closeDB(db)
	var count int64
	noError(t, db.Table(table).Count(&count).Error)
	return count
}

func TestBackupAndRestore(t *testing.T) {
	dataDir, backupDir := newDataDir(t)
	name, err := createBackup(dataDir, backupDir, "")
	noError(t, err)

	// Anggap datanya kehapus
	runSQL(t, dataDir, "DELETE FROM reviews")
	noError(t, os.Remove(filepath.Join(dataDir, "uploads", "poster.jpg")))

	old, err := restoreBackup(dataDir, backupDir, name)
	noError(t, err)

	if countRows(t, dataDir, "reviews") != 1 || countRows(t, dataDir, "users") != 1 {
		t.Fatal("review atau user nggak balik")
	}
	if countRows(t, dataDir, "sessions") != 0 {
		t.Fatal("session lama harusnya nggak ikut balik")
	}
	picture, err := os.ReadFile(filepath.Join(dataDir, "uploads", "poster.jpg"))
	if err != nil || string(picture) != "isi poster" {
		t.Fatalf("gambar nggak balik: %q, %v", picture, err)
	}
	// Data sebelum restore masih ada
	if countRows(t, filepath.Join(backupDir, old), "reviews") != 0 {
		t.Fatal("data sebelum restore nggak kesimpen")
	}
}

func TestRestoreBadBackupKeepsData(t *testing.T) {
	dataDir, backupDir := newDataDir(t)
	broken := filepath.Join(backupDir, "2026-01-01_00-00-00")
	noError(t, os.MkdirAll(broken, 0o700))
	noError(t, os.WriteFile(filepath.Join(broken, dbFile), []byte("ini bukan database"), 0o600))

	for _, name := range []string{"nggak-ada", "2026-01-01_00-00-00"} {
		if _, err := restoreBackup(dataDir, backupDir, name); err == nil {
			t.Fatalf("restore %q harusnya gagal", name)
		}
	}
	if countRows(t, dataDir, "reviews") != 1 {
		t.Fatal("data ikut berubah padahal restore gagal")
	}
}

func TestBackupBeforeUpgrade(t *testing.T) {
	dataDir, backupDir := newDataDir(t)
	name, err := backupBeforeUpgrade(dataDir, backupDir)
	if err != nil || name != "" {
		t.Fatalf("struktur nggak berubah, harusnya nggak ada backup: %q, %v", name, err)
	}

	// Database lama yang udah berisi, sebelum ada kolom rating
	runSQL(t, dataDir, "ALTER TABLE reviews DROP COLUMN rating")
	name, err = backupBeforeUpgrade(dataDir, backupDir)
	if err != nil || name == "" {
		t.Fatalf("harusnya ada backup sebelum upgrade: %q, %v", name, err)
	}
	if countRows(t, filepath.Join(backupDir, name), "reviews") != 1 {
		t.Fatal("isi backup nggak lengkap")
	}

	db, err := openDB(filepath.Join(dataDir, dbFile))
	noError(t, err)
	defer closeDB(db)
	var review Review
	noError(t, db.First(&review).Error)
	if review.Title != "Kill Bill" || review.Rating != 0 {
		t.Fatalf("review lama berubah: %+v", review)
	}
}

func TestFailedUpgradeKeepsDatabase(t *testing.T) {
	dataDir, backupDir := newDataDir(t)
	// Dua pin dengan TitleKey sama bikin index unik gagal dibuat
	runSQL(t, dataDir, "DROP INDEX idx_pins_title_key")
	runSQL(t, dataDir, "INSERT INTO pins (title, title_key) VALUES ('Dune', 'dune'), ('Dune', 'dune')")

	if _, err := backupBeforeUpgrade(dataDir, backupDir); err == nil {
		t.Fatal("upgrade harusnya gagal")
	}
	if countRows(t, dataDir, "pins") != 2 || countRows(t, dataDir, "reviews") != 1 {
		t.Fatal("database asli ikut berubah")
	}
}
