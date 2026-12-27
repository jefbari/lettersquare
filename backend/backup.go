package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"
)

const dbFile = "lettersquare.db"

// createBackup nyalin database dan gambar ke folder baru, lalu ngasih tau namanya.
// Aman dijalanin waktu server lagi nyala.
func createBackup(dataDir, backupDir, label string) (string, error) {
	dbPath := filepath.Join(dataDir, dbFile)
	if _, err := os.Stat(dbPath); err != nil {
		return "", fmt.Errorf("database nggak ketemu: %w", err)
	}
	// 0700: cuma pemilik laptop yang bisa buka, karena isinya data user
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return "", err
	}

	// Disalin ke folder sementara dulu. Kalau gagal di tengah jalan,
	// backup setengah jadi nggak ketuker sama backup yang utuh.
	temp, err := os.MkdirTemp(backupDir, ".sementara-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)

	if err := copyDB(dbPath, filepath.Join(temp, dbFile)); err != nil {
		return "", err
	}
	if err := copyUploads(dataDir, temp); err != nil {
		return "", err
	}

	name := time.Now().Format("2006-01-02_15-04-05") + label
	return name, os.Rename(temp, filepath.Join(backupDir, name))
}

// restoreBackup ngeganti data sekarang dengan isi backup.
// Data yang diganti nggak dihapus, tapi dipindah ke folder backup juga.
func restoreBackup(dataDir, backupDir, name string) (string, error) {
	source := filepath.Join(backupDir, filepath.Base(name))
	if _, err := os.Stat(filepath.Join(source, dbFile)); err != nil {
		return "", fmt.Errorf("backup %q nggak ketemu: %w", name, err)
	}

	temp, err := os.MkdirTemp(filepath.Dir(dataDir), ".restore-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)

	// Backup-nya cuma dibaca. Yang dicek dan diubah itu salinannya.
	if err := copyDB(filepath.Join(source, dbFile), filepath.Join(temp, dbFile)); err != nil {
		return "", err
	}
	if err := copyUploads(source, temp); err != nil {
		return "", err
	}
	if err := prepareRestored(filepath.Join(temp, dbFile)); err != nil {
		return "", err
	}

	// Data lama baru dipindah setelah penggantinya siap
	oldName := ""
	if _, err := os.Stat(dataDir); err == nil {
		oldName = time.Now().Format("2006-01-02_15-04-05") + "-sebelum-restore"
		if err := os.Rename(dataDir, filepath.Join(backupDir, oldName)); err != nil {
			return "", err
		}
	}
	if err := os.Rename(temp, dataDir); err != nil {
		if oldName != "" {
			err = errors.Join(err, os.Rename(filepath.Join(backupDir, oldName), dataDir))
		}
		return "", err
	}
	return oldName, nil
}

// prepareRestored mastiin database-nya nggak rusak, lalu ngehapus semua session.
// Tanpa ini, orang yang udah logout bisa kelogin lagi pakai session lama.
func prepareRestored(path string) error {
	db, err := connectDB(path)
	if err != nil {
		return err
	}
	defer closeDB(db)

	var result string
	if err := db.Raw("PRAGMA integrity_check").Scan(&result).Error; err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("database di backup rusak: %s", result)
	}
	return db.Exec("DELETE FROM sessions").Error
}

// backupBeforeUpgrade nyoba perubahan struktur di salinan database dulu.
// Kalau gagal, database asli nggak kesentuh. Kalau strukturnya bakal berubah,
// data dibackup dulu. Hasilnya nama backup, atau "" kalau nggak ada yang berubah.
func backupBeforeUpgrade(dataDir, backupDir string) (string, error) {
	dbPath := filepath.Join(dataDir, dbFile)
	if _, err := os.Stat(dbPath); errors.Is(err, os.ErrNotExist) {
		return "", nil // baru pertama kali jalan, belum ada data
	}

	temp, err := os.MkdirTemp("", "lettersquare-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)

	trialPath := filepath.Join(temp, dbFile)
	if err := copyDB(dbPath, trialPath); err != nil {
		return "", err
	}
	trial, err := connectDB(trialPath)
	if err != nil {
		return "", err
	}
	defer closeDB(trial)

	before, err := schema(trial)
	if err != nil {
		return "", err
	}
	if err := migrate(trial); err != nil {
		return "", fmt.Errorf("struktur baru nggak cocok sama data lama, database asli nggak diubah: %w", err)
	}
	after, err := schema(trial)
	if err != nil || before == after {
		return "", err
	}
	return createBackup(dataDir, backupDir, "-sebelum-upgrade")
}

// schema ngasih struktur semua tabel dalam satu teks, supaya gampang dibandingin
func schema(db *gorm.DB) (string, error) {
	var parts []string
	err := db.Raw("SELECT name || ': ' || COALESCE(sql, '') FROM sqlite_master ORDER BY name").Scan(&parts).Error
	return fmt.Sprint(parts), err
}

// copyDB pakai VACUUM INTO, bukan nyalin file biasa. Kalau file-nya disalin
// pas server lagi nulis, hasilnya bisa rusak.
func copyDB(from, to string) error {
	db, err := connectDB(from)
	if err != nil {
		return err
	}
	defer closeDB(db)
	return db.Exec("VACUUM INTO ?", to).Error
}

func copyUploads(from, to string) error {
	target := filepath.Join(to, "uploads")
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	source := filepath.Join(from, "uploads")
	if _, err := os.Stat(source); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return os.CopyFS(target, os.DirFS(source))
}

func listBackups(backupDir string) ([]string, error) {
	// Folder sementara diawali titik, jadi nggak ikut kebaca
	paths, err := filepath.Glob(filepath.Join(backupDir, "[0-9]*", dbFile))
	names := []string{}
	for _, path := range paths {
		names = append(names, filepath.Base(filepath.Dir(path)))
	}
	return names, err
}

// serverRunning nyoba make port-nya. Kalau nggak bisa, berarti lagi dipakai.
func serverRunning(port string) bool {
	listener, err := net.Listen("tcp", "localhost:"+port)
	if err != nil {
		return true
	}
	listener.Close()
	return false
}
