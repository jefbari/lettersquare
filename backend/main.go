package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

// App nyimpen semua yang dibutuhin handler
type App struct {
	DB          *gorm.DB
	UploadDir   string
	FrontendDir string
	TMDB        *tmdbClient
}

const (
	dataDir   = "data"
	backupDir = "backups" // sengaja di luar data, supaya nggak ikut hilang kalau data kehapus
)

func main() {
	if _, err := os.Stat("../index.html"); err != nil {
		log.Fatal("index.html nggak ketemu. Jalanin `go run .` dari dalam folder backend")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// go run . backup, atau go run . restore nama-backup
	if len(os.Args) > 1 && (os.Args[1] == "backup" || os.Args[1] == "restore") {
		if err := runBackupCommand(os.Args[1:], port); err != nil {
			log.Fatal(err)
		}
		return
	}

	backup, err := backupBeforeUpgrade(dataDir, backupDir)
	if err != nil {
		log.Fatal("gagal nyiapin database: ", err)
	}
	if backup != "" {
		log.Println("Struktur database berubah. Data lama udah dibackup ke backups/" + backup)
	}

	uploadDir := filepath.Join(dataDir, "uploads")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		log.Fatal(err)
	}

	db, err := openDB(filepath.Join(dataDir, dbFile))
	if err != nil {
		log.Fatal("gagal buka database: ", err)
	}

	// go run . admin email@lo.com
	if len(os.Args) == 3 && os.Args[1] == "admin" {
		makeAdmin(db, os.Args[2])
		return
	}

	// go run . unblock email@orang.com
	if len(os.Args) == 3 && os.Args[1] == "unblock" {
		if err := unblockEmail(db, os.Args[2]); err != nil {
			log.Fatal(err)
		}
		log.Println("Beres, akun itu bisa login lagi")
		return
	}

	// Go bersih-bersih memori lebih rajin kalau mendekati batas ini, supaya muat di server 512 MB
	debug.SetMemoryLimit(300 << 20)

	app := &App{DB: db, UploadDir: uploadDir, FrontendDir: "..", TMDB: newTMDB()}
	go func() {
		for {
			app.refreshMovies(context.Background())
			time.Sleep(24 * time.Hour)
		}
	}()
	log.Println("Heckle jalan di http://localhost:" + port)
	log.Fatal(newServer("localhost:"+port, app.routes()).ListenAndServe())
}

// newServer mutusin koneksi yang kelamaan. Tanpa batas ini, orang bisa buka banyak
// koneksi setengah jadi dan ngabisin tempat buat pengunjung lain.
func newServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second, // cukup buat upload foto 10 MB dari HP
		WriteTimeout:      90 * time.Second, // dihitung sejak request masuk, jadi harus lebih lama dari ReadTimeout
		IdleTimeout:       2 * time.Minute,
	}
}

func runBackupCommand(args []string, port string) error {
	if args[0] == "backup" {
		name, err := createBackup(dataDir, backupDir, "")
		if err != nil {
			return err
		}
		log.Println("Beres, backup disimpan di backups/" + name)
		return nil
	}

	if len(args) != 2 {
		names, err := listBackups(backupDir)
		if err != nil {
			return err
		}
		log.Println("Cara pakai: go run . restore nama-backup")
		for _, name := range names {
			log.Println("  " + name)
		}
		return nil
	}

	if serverRunning(port) {
		return errors.New("server masih nyala di port " + port + ". Matiin dulu, baru restore")
	}
	old, err := restoreBackup(dataDir, backupDir, args[1])
	if err != nil {
		return err
	}
	log.Println("Beres, data udah balik ke " + args[1] + ". Semua orang perlu login lagi")
	if old != "" {
		log.Println("Data sebelumnya disimpan di backups/" + old)
	}
	return nil
}

// makeAdmin cuma bisa dijalanin dari terminal, jadi orang di web nggak bisa
// ngangkat dirinya sendiri jadi admin
func makeAdmin(db *gorm.DB, email string) {
	result := db.Model(&User{}).Where("email = ?", normalizeEmail(email)).Update("is_admin", true)
	if result.Error != nil {
		log.Fatal(result.Error)
	}
	if result.RowsAffected == 0 {
		log.Fatal("email itu belum terdaftar, bikin akunnya dulu di web")
	}
	log.Println("Beres, akun itu sekarang admin. Refresh browser lo")
}

func (app *App) routes() *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.IPExtractor = echo.ExtractIPDirect()

	e.Use(middleware.Recover())
	e.Use(middleware.Secure())
	e.Use(middleware.BodyLimit("11M"))
	// Teks dikompres sebelum dikirim. Gambar nggak, karena udah kecil dari sananya.
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		MinLength: 1024,
		Skipper: func(c echo.Context) bool {
			path := c.Request().URL.Path
			return strings.HasPrefix(path, "/uploads/") || strings.HasPrefix(path, "/icons/")
		},
	}))
	// Tolak request yang dikirim dari website lain (mencegah CSRF)
	e.Use(echo.WrapMiddleware(http.NewCrossOriginProtection().Handler))

	// Maksimal 10 percobaan beruntun, supaya password nggak gampang ditebak-tebak
	limiter := middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{Rate: 0.2, Burst: 10},
		),
		DenyHandler: func(c echo.Context, id string, err error) error {
			return fail(c, http.StatusTooManyRequests, "too_many_tries")
		},
	})

	postLimiter := limitPerUser(1.0/30, 10) // 10 review beruntun, lalu satu tiap 30 detik
	searchLimiter := limitPerUser(1, 20)    // supaya jatah TMDB nggak dihabisin satu orang

	api := e.Group("/api")
	api.POST("/register", app.register, limiter)
	api.POST("/login", app.login, limiter)
	api.POST("/logout", app.logout)
	api.POST("/logout-all", app.logoutAll, app.requireLogin)
	api.GET("/me", app.me, app.requireLogin)
	api.PUT("/profile", app.updateProfile, limiter, app.requireLogin, filesOnDisk)

	api.GET("/home", app.home)
	api.GET("/movies/:id", app.showMovie)
	api.GET("/movies/:id/reviews", app.movieReviews)
	api.GET("/movies/:id/lookup", app.lookupMovie, app.requireLogin, searchLimiter)
	api.POST("/reviews", app.createReview, app.requireLogin, postLimiter)
	api.GET("/movies/search", app.searchMovies, app.requireLogin, searchLimiter)
	api.PUT("/reviews/:id", app.editReview, app.requireLogin, limitPerUser(1.0/10, 20))
	api.DELETE("/reviews/:id", app.deleteReview, app.requireLogin)
	api.PUT("/reviews/:id/author/block", app.blockAuthor, app.requireLogin, app.requireAdmin)
	api.DELETE("/reviews/:id/author/block", app.unblockAuthor, app.requireLogin, app.requireAdmin)
	api.PUT("/reviews/:id/like", app.likeReview, app.requireLogin)
	api.DELETE("/reviews/:id/like", app.unlikeReview, app.requireLogin)

	api.GET("/oscar", app.listOscar)
	api.POST("/oscar", app.createPin, app.requireLogin, app.requireAdmin)
	api.DELETE("/oscar/:id", app.deletePin, app.requireLogin, app.requireAdmin)

	e.GET("/uploads/:name", func(c echo.Context) error {
		return c.File(filepath.Join(app.UploadDir, filepath.Base(c.Param("name"))))
	})

	// File frontend didaftarin satu-satu. Jangan sajikan satu folder penuh,
	// nanti .git dan database ikut bisa dibuka orang.
	e.GET("/", app.frontendFile("index.html"))
	for _, name := range []string{"index.html", "final_project.js", "final_project.css", "notes.js", "pages.js", "movie_picker.js", "movie_page.js", "home.js", "usher_words.js", "tmdb-logo.svg", "manifest.json"} {
		e.GET("/"+name, app.frontendFile(name))
	}
	for _, name := range []string{"heckle-32.png", "heckle-180.png", "heckle-192.png", "heckle-512.png", "usher-32.png", "usher-192.png"} {
		e.GET("/icons/"+name, app.frontendFile("icons/"+name))
	}

	return e
}

// filesOnDisk nyimpen file upload di disk sementara, bukan di memori.
// Jadi upload yang lagi antre nggak ngabisin memori server.
func filesOnDisk(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if err := c.Request().ParseMultipartForm(1 << 20); err != nil {
			return fail(c, http.StatusBadRequest, "invalid_data")
		}
		return next(c)
	}
}

// limitPerUser ngebatasin per akun: burst kali beruntun, lalu rate kali per detik.
// Dipasang setelah requireLogin.
func limitPerUser(perSecond rate.Limit, burst int) echo.MiddlewareFunc {
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{Rate: perSecond, Burst: burst, ExpiresIn: 10 * time.Minute},
		),
		IdentifierExtractor: func(c echo.Context) (string, error) {
			return strconv.Itoa(int(c.Get("user").(*User).ID)), nil
		},
		DenyHandler: func(c echo.Context, id string, err error) error {
			return fail(c, http.StatusTooManyRequests, "too_many_tries")
		},
	})
}

func (app *App) frontendFile(name string) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Browser selalu cek versi terbaru, jadi hasil edit langsung kelihatan
		c.Response().Header().Set("Cache-Control", "no-cache")
		return c.File(filepath.Join(app.FrontendDir, name))
	}
}
