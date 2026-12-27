package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSearchMovies(t *testing.T) {
	_, e := newTestApp(t)
	wantStatus(t, sendJSON(e, "GET", "/api/movies/search?q=kill", "", nil), http.StatusUnauthorized)

	cookie := registerUser(t, e, "budi@example.com")
	wantStatus(t, sendJSON(e, "GET", "/api/movies/search?q=%20", "", cookie), http.StatusBadRequest)

	rec := sendJSON(e, "GET", "/api/movies/search?q=kill", "", cookie)
	wantStatus(t, rec, http.StatusOK)
	var movies []movieResponse
	noError(t, json.Unmarshal(rec.Body.Bytes(), &movies))
	if len(movies) != 3 || movies[0] != (movieResponse{24, "Kill Bill: Vol. 1", "2003", "https://image.tmdb.org/t/p/w92/killbill.jpg"}) {
		t.Fatalf("hasil pencarian salah: %+v", movies)
	}
	if movies[1].Year != "" || movies[1].Poster != "" || movies[2].Poster != "" {
		t.Fatalf("film tanpa tahun atau poster, dan poster aneh, harusnya kosong: %+v", movies)
	}
}

func TestTMDBProblems(t *testing.T) {
	app, e := newTestApp(t)
	cookie := registerUser(t, e, "budi@example.com")
	wantStatus(t, postReview(t, e, "24", "4", cookie), http.StatusCreated)

	var output bytes.Buffer
	log.SetOutput(&output)
	defer log.SetOutput(os.Stderr)

	token := ""
	app.TMDB.Token = func() string { return token }
	wantStatus(t, sendJSON(e, "GET", "/api/movies/search?q=kill", "", cookie), http.StatusServiceUnavailable)

	token = "token-rahasia-yang-salah"
	wantStatus(t, sendJSON(e, "GET", "/api/movies/search?q=kill", "", cookie), http.StatusBadGateway)

	token = apiKeyTes // API Key pendek juga diterima
	wantStatus(t, sendJSON(e, "GET", "/api/movies/search?q=kill", "", cookie), http.StatusOK)
	app.TMDB.BaseURL = "http://127.0.0.1:1" // TMDB mati
	rec := sendJSON(e, "GET", "/api/movies/search?q=kill", "", cookie)
	wantStatus(t, rec, http.StatusBadGateway)
	if strings.Contains(output.String()+rec.Body.String(), token) {
		t.Fatal("token bocor ke log atau browser")
	}
	if strings.Contains(output.String(), "kill") {
		t.Fatalf("kata pencarian user masuk log: %s", output.String())
	}

	// Review yang udah ada tetap tampil, dan film yang udah dikenal tetap bisa di-review
	if reviews := getReviews(t, e); len(reviews) != 1 || reviews[0].Title != "Kill Bill: Vol. 1" {
		t.Fatalf("review harusnya tetap tampil: %+v", reviews)
	}
	siti := registerUser(t, e, "siti@example.com")
	wantStatus(t, postReview(t, e, "24", "4", siti), http.StatusCreated)
	wantStatus(t, postReview(t, e, "680", "4", cookie), http.StatusBadGateway)
}

func TestRefreshOldMovies(t *testing.T) {
	app, _ := newTestApp(t)
	noError(t, app.DB.Create(&Movie{ID: 24, Title: "Judul Lama", FetchedAt: time.Now().Add(-movieMaxAge - time.Hour)}).Error)
	noError(t, app.DB.Create(&Movie{ID: 680, Title: "Masih Baru", FetchedAt: time.Now()}).Error)

	app.refreshMovies(context.Background())
	movies, err := app.moviesByID()
	noError(t, err)
	if movies[24].Title != "Kill Bill: Vol. 1" || movies[680].Title != "Masih Baru" {
		t.Fatalf("yang diperbarui salah: %+v", movies)
	}
}

func TestReadToken(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("TMDB_TOKEN", "")
	if readToken() != "" {
		t.Fatal("belum ada file, token harusnya kosong")
	}
	noError(t, os.WriteFile(tmdbKeyFile, []byte("# petunjuk\r\n\r\n  abc.def  \r\n"), 0o600))
	if readToken() != "abc.def" {
		t.Fatalf("token salah kebaca: %q", readToken())
	}
}
