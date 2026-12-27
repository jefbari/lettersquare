package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func newTestApp(t *testing.T) (*App, *echo.Echo) {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	})
	app := &App{DB: db, UploadDir: t.TempDir(), FrontendDir: ".."}
	return app, app.routes()
}

func send(e *echo.Echo, method, path, contentType string, body []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func sendJSON(e *echo.Echo, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	return send(e, method, path, "application/json", []byte(body), cookie)
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, harusnya %d. Body: %s", rec.Code, status, rec.Body)
	}
}

func registerUser(t *testing.T, e *echo.Echo, email string) *http.Cookie {
	t.Helper()
	rec := sendJSON(e, "POST", "/api/register", `{"name":"Tester","email":"`+email+`","password":"password-tes"}`, nil)
	wantStatus(t, rec, http.StatusCreated)
	return rec.Result().Cookies()[0]
}

func pngImage(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// sendForm ngirim form multipart. picture boleh nil.
func sendForm(t *testing.T, e *echo.Echo, method, path string, fields map[string]string, imageField string, picture []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		form.WriteField(name, value)
	}
	if picture != nil {
		part, err := form.CreateFormFile(imageField, "../../poster.png")
		if err != nil {
			t.Fatal(err)
		}
		part.Write(picture)
	}
	form.Close()
	return send(e, method, path, form.FormDataContentType(), body.Bytes(), cookie)
}

func postMovie(t *testing.T, e *echo.Echo, title, rating string, cookie *http.Cookie) {
	t.Helper()
	fields := map[string]string{"title": title, "content": "Keren", "rating": rating}
	wantStatus(t, sendForm(t, e, "POST", "/api/reviews", fields, "image", pngImage(t, 10, 10), cookie), http.StatusCreated)
}

func postReview(t *testing.T, e *echo.Echo, picture []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return sendForm(t, e, "POST", "/api/reviews", map[string]string{"title": "Kill Bill", "content": "Keren", "rating": "4"}, "image", picture, cookie)
}

func uploads(t *testing.T, app *App) []os.DirEntry {
	t.Helper()
	files, err := os.ReadDir(app.UploadDir)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestAuth(t *testing.T) {
	app, e := newTestApp(t)
	cookie := registerUser(t, e, "Budi@Example.com")

	var user User
	app.DB.First(&user)
	if user.Email != "budi@example.com" || strings.Contains(user.PasswordHash, "password-tes") {
		t.Fatalf("data user salah: %+v", user)
	}
	if !cookie.HttpOnly {
		t.Fatal("cookie harus HttpOnly")
	}

	wantStatus(t, sendJSON(e, "POST", "/api/register", `{"name":"X","email":"budi@example.com","password":"password-tes"}`, nil), http.StatusConflict)
	wantStatus(t, sendJSON(e, "POST", "/api/register", `{"name":"X","email":"a@example.com","password":"pendek"}`, nil), http.StatusBadRequest)
	wantStatus(t, sendJSON(e, "POST", "/api/register", `{"name":"X","email":"bukan-email","password":"password-tes"}`, nil), http.StatusBadRequest)
	wantStatus(t, sendJSON(e, "POST", "/api/login", `{"email":"budi@example.com","password":"salah-dong"}`, nil), http.StatusUnauthorized)
	wantStatus(t, sendJSON(e, "POST", "/api/login", `{"email":"budi@example.com","password":"password-tes"}`, nil), http.StatusOK)

	wantStatus(t, sendJSON(e, "GET", "/api/me", "", cookie), http.StatusOK)
	wantStatus(t, sendJSON(e, "POST", "/api/logout", "", cookie), http.StatusNoContent)
	wantStatus(t, sendJSON(e, "GET", "/api/me", "", cookie), http.StatusUnauthorized)
}

func TestLoginRateLimit(t *testing.T) {
	_, e := newTestApp(t)
	for i := 0; i < 10; i++ {
		wantStatus(t, sendJSON(e, "POST", "/api/login", `{"email":"a@example.com","password":"x"}`, nil), http.StatusUnauthorized)
	}
	wantStatus(t, sendJSON(e, "POST", "/api/login", `{"email":"a@example.com","password":"x"}`, nil), http.StatusTooManyRequests)
}

func TestReviews(t *testing.T) {
	app, e := newTestApp(t)
	owner := registerUser(t, e, "owner@example.com")
	other := registerUser(t, e, "other@example.com")

	wantStatus(t, postReview(t, e, pngImage(t, 10, 10), nil), http.StatusUnauthorized)
	wantStatus(t, postReview(t, e, []byte("<script>alert(1)</script>"), owner), http.StatusBadRequest)
	wantStatus(t, postReview(t, e, make([]byte, maxUploadBytes+1), owner), http.StatusBadRequest)
	wantStatus(t, postReview(t, e, pngImage(t, 1600, 2400), owner), http.StatusCreated)

	files := uploads(t, app)
	if len(files) != 1 {
		t.Fatalf("jumlah gambar = %d, harusnya 1", len(files))
	}
	saved, err := os.Open(filepath.Join(app.UploadDir, files[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	config, format, err := image.DecodeConfig(saved)
	if err != nil || format != "jpeg" || config.Width != 533 || config.Height != 800 {
		t.Fatalf("gambar jadi %s %dx%d, error: %v", format, config.Width, config.Height, err)
	}
	wantStatus(t, sendJSON(e, "GET", "/uploads/"+files[0].Name(), "", nil), http.StatusOK)

	for _, viewer := range []struct {
		cookie *http.Cookie
		isMine bool
	}{{owner, true}, {other, false}, {nil, false}} {
		rec := sendJSON(e, "GET", "/api/reviews", "", viewer.cookie)
		wantStatus(t, rec, http.StatusOK)
		var reviews []reviewResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &reviews); err != nil {
			t.Fatal(err)
		}
		if len(reviews) != 1 || reviews[0].IsMine != viewer.isMine {
			t.Fatalf("daftar review salah: %+v", reviews)
		}
		if strings.Contains(rec.Body.String(), "@example.com") {
			t.Fatal("email penulis bocor di daftar review")
		}
	}

	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1", "", nil), http.StatusUnauthorized)
	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1", "", other), http.StatusForbidden)
	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1", "", owner), http.StatusNoContent)
	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1", "", owner), http.StatusNotFound)
	if len(uploads(t, app)) != 0 {
		t.Fatal("gambar harusnya ikut kehapus")
	}
}

func TestStaticFiles(t *testing.T) {
	_, e := newTestApp(t)
	for _, path := range []string{"/", "/final_project.js", "/final_project.css", "/notes.js", "/pages.js"} {
		wantStatus(t, sendJSON(e, "GET", path, "", nil), http.StatusOK)
	}
	for _, path := range []string{"/.git/config", "/backend/main.go", "/backend/data/lettersquare.db", "/uploads/..%2Fmain.go", "/uploads/.."} {
		wantStatus(t, sendJSON(e, "GET", path, "", nil), http.StatusNotFound)
	}
}

func TestRejectOtherWebsite(t *testing.T) {
	_, e := newTestApp(t)
	req := httptest.NewRequest("POST", "/api/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusForbidden)
}

func getOscar(t *testing.T, e *echo.Echo) []oscarMovie {
	t.Helper()
	rec := sendJSON(e, "GET", "/api/oscar", "", nil)
	wantStatus(t, rec, http.StatusOK)
	var movies []oscarMovie
	if err := json.Unmarshal(rec.Body.Bytes(), &movies); err != nil {
		t.Fatal(err)
	}
	return movies
}

func TestLikesAndOscar(t *testing.T) {
	app, e := newTestApp(t)
	budi := registerUser(t, e, "budi@example.com")
	siti := registerUser(t, e, "siti@example.com")

	postMovie(t, e, "Kill Bill", "5", budi)    // review 1
	postMovie(t, e, " kill  BILL ", "2", siti) // review 2, film yang sama
	postMovie(t, e, "Pulp Fiction", "1", budi) // review 3
	postMovie(t, e, "Pulp Fiction", "1", budi) // review 4, orang yang sama dihitung sekali
	postMovie(t, e, "Pulp Fiction", "4", budi) // review 5

	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/1/like", "", nil), http.StatusUnauthorized)
	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/99/like", "", budi), http.StatusNotFound)
	for _, cookie := range []*http.Cookie{budi, budi, siti} {
		wantStatus(t, sendJSON(e, "PUT", "/api/reviews/1/like", "", cookie), http.StatusNoContent)
	}
	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/2/like", "", siti), http.StatusNoContent)

	movies := getOscar(t, e)
	if len(movies) != 2 || titleKey(movies[0].Title) != "kill bill" || movies[0].Reviewers != 2 || movies[1].Reviewers != 1 {
		t.Fatalf("urutan trending salah: %+v", movies)
	}
	// Kill Bill: (5 + 2) / 2. Pulp Fiction: cuma rating terbaru dari budi yang dihitung
	if movies[0].Rating != 3.5 || movies[1].Rating != 4 {
		t.Fatalf("rata-rata rating salah: %v dan %v", movies[0].Rating, movies[1].Rating)
	}
	if movies[0].TopReview == nil || movies[0].TopReview.ID != 1 || movies[0].TopReview.Likes != 2 {
		t.Fatalf("review terbaik salah: %+v", movies[0].TopReview)
	}
	if movies[1].TopReview != nil {
		t.Fatal("review tanpa like nggak boleh jadi yang terbaik")
	}

	pin := func(title string, picture []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
		return sendForm(t, e, "POST", "/api/oscar", map[string]string{"title": title}, "image", picture, cookie)
	}
	wantStatus(t, pin("Parasite", pngImage(t, 10, 10), budi), http.StatusForbidden)
	makeAdmin(app.DB, "Budi@example.com")
	wantStatus(t, pin("Parasite", nil, budi), http.StatusBadRequest)
	wantStatus(t, pin("Parasite", pngImage(t, 10, 10), budi), http.StatusCreated)
	wantStatus(t, pin("parasite", pngImage(t, 10, 10), budi), http.StatusConflict)
	wantStatus(t, pin("pulp fiction", nil, budi), http.StatusCreated)

	movies = getOscar(t, e)
	if len(movies) != 3 || movies[0].Title != "pulp fiction" || movies[0].Image == "" || movies[1].Title != "Parasite" {
		t.Fatalf("pilihan admin harusnya di atas: %+v", movies)
	}
	wantStatus(t, sendJSON(e, "DELETE", "/api/oscar/1", "", siti), http.StatusForbidden)
	wantStatus(t, sendJSON(e, "DELETE", "/api/oscar/1", "", budi), http.StatusNoContent)
	if len(uploads(t, app)) != 5 {
		t.Fatal("poster pilihan admin harusnya ikut kehapus")
	}

	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1/like", "", siti), http.StatusNoContent)
	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1", "", budi), http.StatusNoContent)
	var left int64
	app.DB.Model(&Like{}).Count(&left)
	if left != 1 {
		t.Fatalf("sisa like = %d, harusnya 1", left)
	}
}

func TestProfile(t *testing.T) {
	app, e := newTestApp(t)
	laptop := registerUser(t, e, "budi@example.com")
	rec := sendJSON(e, "POST", "/api/login", `{"email":"budi@example.com","password":"password-tes"}`, nil)
	wantStatus(t, rec, http.StatusOK)
	phone := rec.Result().Cookies()[0]

	update := func(current, name, newPassword string, photo []byte) *httptest.ResponseRecorder {
		fields := map[string]string{"currentPassword": current, "name": name, "newPassword": newPassword}
		return sendForm(t, e, "PUT", "/api/profile", fields, "photo", photo, laptop)
	}

	wantStatus(t, update("salah-dong", "Baru", "", nil), http.StatusForbidden)
	wantStatus(t, update("", "Baru", "", nil), http.StatusForbidden)
	wantStatus(t, update("password-tes", "Baru", "pendek", nil), http.StatusBadRequest)
	wantStatus(t, update("password-tes", "Baru", "", pngImage(t, 900, 400)), http.StatusOK)
	wantStatus(t, update("password-tes", "Baru", "", pngImage(t, 400, 900)), http.StatusOK)

	var user User
	app.DB.First(&user)
	files := uploads(t, app)
	if user.Name != "Baru" || len(files) != 1 || files[0].Name() != user.PhotoName {
		t.Fatalf("profile salah: %+v, foto: %v", user, files)
	}

	wantStatus(t, sendJSON(e, "GET", "/api/me", "", phone), http.StatusOK)
	wantStatus(t, update("password-tes", "Baru", "password-baru", nil), http.StatusOK)
	wantStatus(t, sendJSON(e, "GET", "/api/me", "", laptop), http.StatusOK)
	wantStatus(t, sendJSON(e, "GET", "/api/me", "", phone), http.StatusUnauthorized)
	wantStatus(t, sendJSON(e, "POST", "/api/login", `{"email":"budi@example.com","password":"password-tes"}`, nil), http.StatusUnauthorized)

	wantStatus(t, sendJSON(e, "POST", "/api/logout-all", "", laptop), http.StatusNoContent)
	wantStatus(t, sendJSON(e, "GET", "/api/me", "", laptop), http.StatusUnauthorized)
}

func TestCalmMessages(t *testing.T) {
	_, e := newTestApp(t)
	req := httptest.NewRequest("GET", "/api/me", nil)
	req.Header.Set("X-Tone", "calm")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), messages["login_first"].Calm) {
		t.Fatalf("harusnya pesan versi kalem: %s", rec.Body)
	}
	for key, text := range messages {
		if text.Sharp == "" || text.Calm == "" {
			t.Fatalf("pesan %q belum lengkap", key)
		}
	}
}

func TestRatingRequired(t *testing.T) {
	_, e := newTestApp(t)
	cookie := registerUser(t, e, "budi@example.com")
	for _, rating := range []string{"", "0", "6", "-1", "3.5", "bagus"} {
		fields := map[string]string{"title": "Kill Bill", "content": "Keren", "rating": rating}
		wantStatus(t, sendForm(t, e, "POST", "/api/reviews", fields, "image", pngImage(t, 10, 10), cookie), http.StatusBadRequest)
	}
}

func TestImageLimits(t *testing.T) {
	_, e := newTestApp(t)
	cookie := registerUser(t, e, "budi@example.com")
	for _, size := range []struct{ width, height, status int }{
		{4032, 3024, http.StatusCreated},    // foto HP 12 MP
		{500, 100, http.StatusCreated},      // pas 5 banding 1
		{4000, 3500, http.StatusBadRequest}, // 14 MP
		{20, 2000, http.StatusBadRequest},   // terlalu tipis
		{2000, 20, http.StatusBadRequest},
	} {
		wantStatus(t, postReview(t, e, pngImage(t, size.width, size.height), cookie), size.status)
	}

	profile := map[string]string{"currentPassword": "password-tes", "name": "Budi"}
	wantStatus(t, sendForm(t, e, "PUT", "/api/profile", profile, "photo", pngImage(t, 20, 2000), cookie), http.StatusBadRequest)
	wantStatus(t, sendForm(t, e, "PUT", "/api/profile", profile, "photo", pngImage(t, 300, 400), cookie), http.StatusOK)
}

func TestUploadLimitPerUser(t *testing.T) {
	_, e := newTestApp(t)
	budi := registerUser(t, e, "budi@example.com")
	siti := registerUser(t, e, "siti@example.com")

	for range 10 {
		wantStatus(t, postReview(t, e, pngImage(t, 10, 10), budi), http.StatusCreated)
	}
	wantStatus(t, postReview(t, e, pngImage(t, 10, 10), budi), http.StatusTooManyRequests)
	wantStatus(t, postReview(t, e, pngImage(t, 10, 10), siti), http.StatusCreated) // akun lain nggak kena
}

func TestLogHidesUserData(t *testing.T) {
	app, e := newTestApp(t)
	var output bytes.Buffer
	app.DB.Logger = newDBLogger(log.New(&output, "", 0))

	registerUser(t, e, "budi@example.com")
	body := `{"name":"Tester","email":"budi@example.com","password":"password-tes"}`
	wantStatus(t, sendJSON(e, "POST", "/api/register", body, nil), http.StatusConflict)

	if !strings.Contains(output.String(), "INSERT INTO") {
		t.Fatalf("query yang gagal harusnya tetap kecatat: %q", output.String())
	}
	if strings.Contains(output.String(), "budi@example.com") || strings.Contains(output.String(), "$2a$") {
		t.Fatalf("data user masuk log: %s", output.String())
	}
}
