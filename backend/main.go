package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"
)

// App nyimpen semua yang dibutuhin handler
type App struct {
	DB          *gorm.DB
	UploadDir   string
	FrontendDir string
}

func main() {
	if _, err := os.Stat("../index.html"); err != nil {
		log.Fatal("index.html nggak ketemu. Jalanin `go run .` dari dalam folder backend")
	}

	uploadDir := filepath.Join("data", "uploads")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		log.Fatal(err)
	}

	db, err := openDB(filepath.Join("data", "lettersquare.db"))
	if err != nil {
		log.Fatal("gagal buka database: ", err)
	}

	// go run . admin email@lo.com
	if len(os.Args) == 3 && os.Args[1] == "admin" {
		makeAdmin(db, os.Args[2])
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	app := &App{DB: db, UploadDir: uploadDir, FrontendDir: ".."}
	log.Println("LetterSquare jalan di http://localhost:" + port)
	log.Fatal(app.routes().Start("localhost:" + port))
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

	api := e.Group("/api")
	api.POST("/register", app.register, limiter)
	api.POST("/login", app.login, limiter)
	api.POST("/logout", app.logout)
	api.POST("/logout-all", app.logoutAll, app.requireLogin)
	api.GET("/me", app.me, app.requireLogin)
	api.PUT("/profile", app.updateProfile, limiter, app.requireLogin)

	api.GET("/reviews", app.listReviews)
	api.POST("/reviews", app.createReview, app.requireLogin)
	api.DELETE("/reviews/:id", app.deleteReview, app.requireLogin)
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
	for _, name := range []string{"index.html", "final_project.js", "final_project.css", "notes.js", "pages.js", "logo.jpeg"} {
		e.GET("/"+name, app.frontendFile(name))
	}

	return e
}

func (app *App) frontendFile(name string) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Browser selalu cek versi terbaru, jadi hasil edit langsung kelihatan
		c.Response().Header().Set("Cache-Control", "no-cache")
		return c.File(filepath.Join(app.FrontendDir, name))
	}
}
