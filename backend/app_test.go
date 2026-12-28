package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	app := &App{DB: db, UploadDir: t.TempDir(), FrontendDir: "..", TMDB: fakeTMDB(t)}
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

const apiKeyTes = "0123456789abcdef0123456789abcdef"

// fakeTMDB pura-pura jadi TMDB, jadi tes jalan tanpa token dan tanpa internet
func fakeTMDB(t *testing.T) *tmdbClient {
	t.Helper()
	movies := map[string]string{
		"24":  `{"id":24,"title":"Kill Bill: Vol. 1","release_date":"2003-10-10","poster_path":"/killbill.jpg"}`,
		"680": `{"id":680,"title":"Pulp Fiction","release_date":"1994-09-10","poster_path":"/pulp.jpg"}`,
		"496": `{"id":496,"title":"Parasite","release_date":"","poster_path":null}`,
		"666": `{"id":666,"title":"Jahat","release_date":"2020-01-01","poster_path":"/x\" onerror=\"alert(1).jpg"}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-tes" && r.URL.Query().Get("api_key") != apiKeyTes {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/search/movie" {
			io.WriteString(w, `{"results":[`+movies["24"]+`,`+movies["496"]+`,`+movies["666"]+`]}`)
			return
		}
		movie, found := movies[strings.TrimPrefix(r.URL.Path, "/movie/")]
		if !found {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		io.WriteString(w, movie)
	}))
	t.Cleanup(server.Close)
	return &tmdbClient{BaseURL: server.URL, Token: func() string { return "token-tes" }, HTTP: server.Client()}
}

func postReview(t *testing.T, e *echo.Echo, movieID, rating string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return sendForm(t, e, "POST", "/api/reviews", map[string]string{"movieId": movieID, "content": "Keren", "rating": rating}, "", nil, cookie)
}

func getMovie(t *testing.T, e *echo.Echo, path string, cookie *http.Cookie) movieDetail {
	t.Helper()
	rec := sendJSON(e, "GET", "/api/movies/"+path, "", cookie)
	wantStatus(t, rec, http.StatusOK)
	var movie movieDetail
	noError(t, json.Unmarshal(rec.Body.Bytes(), &movie))
	return movie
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

	wantStatus(t, postReview(t, e, "24", "4", nil), http.StatusUnauthorized)
	for _, movieID := range []string{"", "0", "-1", "abc", "999", "99999999999"} {
		wantStatus(t, postReview(t, e, movieID, "4", owner), http.StatusBadRequest)
	}

	wantStatus(t, postReview(t, e, "24", "4", owner), http.StatusCreated)

	for _, viewer := range []struct {
		cookie *http.Cookie
		isMine bool
	}{{owner, true}, {other, false}, {nil, false}} {
		rec := sendJSON(e, "GET", "/api/movies/24", "", viewer.cookie)
		if strings.Contains(rec.Body.String(), "@example.com") {
			t.Fatal("email penulis bocor di halaman film")
		}
		movie := getMovie(t, e, "24", viewer.cookie)
		if len(movie.Reviews) != 1 || movie.Reviews[0].IsMine != viewer.isMine || (movie.Mine != nil) != viewer.isMine {
			t.Fatalf("daftar review salah: %+v", movie)
		}
	}

	// Poster review lama masih file sendiri, dan harus ikut kehapus
	noError(t, os.WriteFile(filepath.Join(app.UploadDir, "lama.jpg"), []byte("x"), 0o644))
	noError(t, app.DB.Model(&Review{}).Where("id = 1").Update("image_name", "lama.jpg").Error)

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
	for _, path := range []string{"/", "/final_project.js", "/final_project.css", "/notes.js", "/pages.js", "/movie_picker.js", "/movie_page.js", "/home.js", "/usher_words.js", "/tmdb-logo.svg", "/manifest.json", "/icons/heckle-32.png", "/icons/usher-192.png"} {
		wantStatus(t, sendJSON(e, "GET", path, "", nil), http.StatusOK)
	}
	for _, path := range []string{"/.git/config", "/backend/main.go", "/backend/data/lettersquare.db", "/uploads/..%2Fmain.go", "/uploads/..", "/icons/", "/icons/..%2Findex.html", "/tmdb-key.txt", "/backend/tmdb-key.txt"} {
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

	for _, review := range []struct {
		movieID, rating string
		cookie          *http.Cookie
	}{
		{"24", "5", budi},  // review 1
		{"24", "2", siti},  // review 2, film yang sama
		{"680", "4", budi}, // review 3
		{"496", "4", budi}, // review 4
		{"496", "4", siti}, // review 5
	} {
		wantStatus(t, postReview(t, e, review.movieID, review.rating, review.cookie), http.StatusCreated)
	}

	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/1/like", "", nil), http.StatusUnauthorized)
	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/99/like", "", budi), http.StatusNotFound)
	for _, cookie := range []*http.Cookie{budi, budi, siti} {
		wantStatus(t, sendJSON(e, "PUT", "/api/reviews/1/like", "", cookie), http.StatusNoContent)
	}
	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/2/like", "", siti), http.StatusNoContent)

	movies := getOscar(t, e)
	// Parasite 4 dari 2 orang, Pulp Fiction 4 dari 1 orang, Kill Bill (5 + 2) / 2
	if len(movies) != 3 || movies[0].Title != "Parasite" || movies[1].Title != "Pulp Fiction" || movies[2].Title != "Kill Bill: Vol. 1" {
		t.Fatalf("urutan rating salah: %+v", movies)
	}
	if movies[0].Reviewers != 2 || movies[0].Rating != 4 || movies[2].Rating != 3.5 || movies[2].Year != "2003" {
		t.Fatalf("data film salah: %+v", movies)
	}
	if movies[2].TopReview == nil || movies[2].TopReview.ID != 1 || movies[2].TopReview.Likes != 2 {
		t.Fatalf("review terbaik salah: %+v", movies[2].TopReview)
	}
	if movies[0].TopReview != nil {
		t.Fatal("review tanpa like nggak boleh jadi yang terbaik")
	}

	pin := func(movieID string, cookie *http.Cookie) *httptest.ResponseRecorder {
		return sendForm(t, e, "POST", "/api/oscar", map[string]string{"movieId": movieID}, "", nil, cookie)
	}
	wantStatus(t, pin("496", budi), http.StatusForbidden)
	makeAdmin(app.DB, "Budi@example.com")
	wantStatus(t, pin("999", budi), http.StatusBadRequest)
	wantStatus(t, pin("496", budi), http.StatusCreated)
	wantStatus(t, pin("496", budi), http.StatusConflict)
	wantStatus(t, pin("680", budi), http.StatusCreated)

	movies = getOscar(t, e)
	if len(movies) != 3 || movies[0].Title != "Pulp Fiction" || movies[0].Image == "" || movies[0].Reviewers != 1 || movies[1].Title != "Parasite" {
		t.Fatalf("pilihan admin harusnya di atas: %+v", movies)
	}
	wantStatus(t, sendJSON(e, "DELETE", "/api/oscar/1", "", siti), http.StatusForbidden)
	wantStatus(t, sendJSON(e, "DELETE", "/api/oscar/1", "", budi), http.StatusNoContent)
	if movies = getOscar(t, e); movies[0].Title != "Pulp Fiction" || movies[1].PinID != 0 {
		t.Fatalf("pilihan admin harusnya hilang: %+v", movies)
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
		wantStatus(t, postReview(t, e, "24", rating, cookie), http.StatusBadRequest)
	}
}

func TestImageLimits(t *testing.T) {
	app, e := newTestApp(t)
	cookie := registerUser(t, e, "budi@example.com")
	for _, photo := range []struct {
		data   []byte
		status int
	}{
		{[]byte("<script>alert(1)</script>"), http.StatusBadRequest},
		{make([]byte, maxUploadBytes+1), http.StatusBadRequest},
		{pngImage(t, 4000, 3500), http.StatusBadRequest}, // 14 MP
		{pngImage(t, 20, 2000), http.StatusBadRequest},   // terlalu tipis
		{pngImage(t, 2000, 20), http.StatusBadRequest},
		{pngImage(t, 500, 100), http.StatusOK},   // pas 5 banding 1
		{pngImage(t, 4032, 3024), http.StatusOK}, // foto HP 12 MP
	} {
		fields := map[string]string{"currentPassword": "password-tes", "name": "Budi"}
		wantStatus(t, sendForm(t, e, "PUT", "/api/profile", fields, "photo", photo.data, cookie), photo.status)
	}

	files := uploads(t, app)
	if len(files) != 1 {
		t.Fatalf("jumlah gambar = %d, harusnya 1", len(files))
	}
	saved, err := os.Open(filepath.Join(app.UploadDir, files[0].Name()))
	noError(t, err)
	defer saved.Close()
	config, format, err := image.DecodeConfig(saved)
	if err != nil || format != "jpeg" || config.Width != avatarSide || config.Height != avatarSide {
		t.Fatalf("gambar jadi %s %dx%d, error: %v", format, config.Width, config.Height, err)
	}
	wantStatus(t, sendJSON(e, "GET", "/uploads/"+files[0].Name(), "", nil), http.StatusOK)
}

func TestOneReviewPerMovie(t *testing.T) {
	app, e := newTestApp(t)
	budi := registerUser(t, e, "budi@example.com")
	siti := registerUser(t, e, "siti@example.com")

	// Dikirim barengan, tetap cuma satu yang masuk
	var wait sync.WaitGroup
	for range 5 {
		wait.Go(func() { postReview(t, e, "24", "2", budi) })
	}
	wait.Wait()
	if movie := getMovie(t, e, "24", budi); len(movie.Reviews) != 1 {
		t.Fatalf("harusnya cuma ada satu review: %+v", movie)
	}
	wantStatus(t, postReview(t, e, "24", "5", siti), http.StatusCreated)

	// Review lama nggak punya ID film, jadi boleh lebih dari satu
	for range 2 {
		noError(t, app.DB.Create(&Review{UserID: 1, Title: "Film Lama", Content: "Jadul"}).Error)
	}

	path := fmt.Sprintf("/api/reviews/%d", getMovie(t, e, "24", budi).Mine.ID)
	wantStatus(t, sendJSON(e, "PUT", path+"/like", "", siti), http.StatusNoContent)
	edit := func(path, content, rating string, cookie *http.Cookie) *httptest.ResponseRecorder {
		return sendForm(t, e, "PUT", path, map[string]string{"content": content, "rating": rating, "movieId": "680"}, "", nil, cookie)
	}
	wantStatus(t, edit(path, "Berubah pikiran", "5", nil), http.StatusUnauthorized)
	wantStatus(t, edit(path, "Berubah pikiran", "5", siti), http.StatusForbidden)
	wantStatus(t, edit(path, "", "5", budi), http.StatusBadRequest)
	wantStatus(t, edit(path, "Berubah pikiran", "6", budi), http.StatusBadRequest)
	wantStatus(t, edit("/api/reviews/999", "Berubah pikiran", "5", budi), http.StatusNotFound)
	wantStatus(t, edit(path, "Berubah pikiran", "5", budi), http.StatusNoContent)

	review := getMovie(t, e, "24", budi).Mine
	if review.Content != "Berubah pikiran" || review.Rating != 5 || !review.Edited || review.Likes != 1 || review.MovieID != 24 {
		t.Fatalf("hasil edit salah: %+v", review)
	}
	if getMovie(t, e, "24", siti).Mine.Edited {
		t.Fatal("review lain ikut kena tanda edited")
	}
}

func TestReviewLimitPerUser(t *testing.T) {
	_, e := newTestApp(t)
	budi := registerUser(t, e, "budi@example.com")
	siti := registerUser(t, e, "siti@example.com")

	wantStatus(t, postReview(t, e, "24", "4", budi), http.StatusCreated)
	for range 9 {
		wantStatus(t, postReview(t, e, "24", "4", budi), http.StatusConflict)
	}
	wantStatus(t, postReview(t, e, "24", "4", budi), http.StatusTooManyRequests)
	wantStatus(t, postReview(t, e, "24", "4", siti), http.StatusCreated) // akun lain nggak kena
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
