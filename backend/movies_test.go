package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func getHome(t *testing.T, e *echo.Echo, query string) homeResponse {
	t.Helper()
	rec := sendJSON(e, "GET", "/api/home"+query, "", nil)
	wantStatus(t, rec, http.StatusOK)
	var home homeResponse
	noError(t, json.Unmarshal(rec.Body.Bytes(), &home))
	return home
}

// addReview langsung ke database, supaya tes bisa bikin banyak data dan ngatur tanggalnya
func addReview(t *testing.T, app *App, movieID, userID uint, content string, claps int, age time.Duration) Review {
	t.Helper()
	noError(t, app.DB.Save(&Movie{ID: movieID, Title: fmt.Sprint("Film ", movieID), Year: "2020", FetchedAt: time.Now()}).Error)
	review := Review{MovieID: movieID, UserID: userID, Content: content, Rating: 3, CreatedAt: time.Now().Add(-age)}
	noError(t, app.DB.Create(&review).Error)
	for fan := range claps {
		noError(t, app.DB.Create(&Like{UserID: uint(100 + fan), ReviewID: review.ID}).Error)
	}
	return review
}

func addUsers(t *testing.T, app *App) {
	t.Helper()
	for id := uint(1); id <= 130; id++ {
		noError(t, app.DB.Create(&User{ID: id, Name: fmt.Sprint("User ", id), Email: fmt.Sprint(id, "@example.com"), PasswordHash: "x"}).Error)
	}
}

func TestHomeHasNoDuplicates(t *testing.T) {
	app, e := newTestApp(t)
	if home := getHome(t, e, ""); home.Star != nil || len(home.Movies) != 0 || home.Next != 0 {
		t.Fatalf("beranda kosong salah: %+v", home)
	}

	addUsers(t, app)
	for movie := uint(1); movie <= 25; movie++ {
		addReview(t, app, movie, 1, "Keren", 0, time.Hour)
	}
	addReview(t, app, 7, 2, "Paling ramai", 5, time.Hour)
	addReview(t, app, 7, 3, "Baru lagi", 0, 0) // bintang utama baru direview lagi

	seen := map[uint]int{}
	home := getHome(t, e, "")
	if home.StarKind != "week" || home.Star.ID != 7 || home.Star.Quip.Content != "Paling ramai" || home.Star.Reviewers != 3 {
		t.Fatalf("bintang utama salah: %+v", home.Star)
	}
	seen[home.Star.ID]++
	loads := 0
	for {
		loads++
		if len(home.Movies) > moviesPerLoad {
			t.Fatalf("terlalu banyak film sekali muat: %d", len(home.Movies))
		}
		for _, movie := range home.Movies {
			seen[movie.ID]++
		}
		if home.Next == 0 {
			break
		}
		// Review baru masuk di antara dua klik, buat film yang udah tampil dan yang belum
		addReview(t, app, home.Movies[0].ID, uint(10+loads), "Nyelip", 0, 0)
		home = getHome(t, e, fmt.Sprintf("?after=%d&star=7", home.Next))
	}
	if loads != 3 || len(seen) != 25 {
		t.Fatalf("muatan = %d, film = %d", loads, len(seen))
	}
	for id, count := range seen {
		if count != 1 {
			t.Fatalf("film %d muncul %d kali", id, count)
		}
	}
}

func TestStarOfTheWeek(t *testing.T) {
	app, e := newTestApp(t)
	addUsers(t, app)
	want := func(kind, content string) {
		t.Helper()
		if home := getHome(t, e, ""); home.StarKind != kind || home.Star.Quip.Content != content {
			t.Fatalf("bintang = %s %q, harusnya %s %q", home.StarKind, home.Star.Quip.Content, kind, content)
		}
	}
	addReview(t, app, 1, 1, "Lama", 0, 30*24*time.Hour)
	own := addReview(t, app, 2, 2, "Muji diri sendiri", 0, time.Hour)
	noError(t, app.DB.Create(&Like{UserID: 2, ReviewID: own.ID}).Error)
	addReview(t, app, 3, 3, "Paling baru", 0, time.Hour)
	want("fresh", "Paling baru") // tepuk tangan dari penulisnya sendiri nggak dihitung

	addReview(t, app, 4, 4, "Legenda", 9, 8*24*time.Hour)
	want("all", "Legenda")
	addReview(t, app, 5, 5, "Minggu ini", 2, 6*24*time.Hour)
	want("week", "Minggu ini")
	addReview(t, app, 6, 6, "Seri tapi lebih baru", 2, time.Hour)
	want("week", "Seri tapi lebih baru")
}

func TestMoviePage(t *testing.T) {
	app, e := newTestApp(t)
	for _, id := range []string{"24", "abc", "-1"} {
		wantStatus(t, sendJSON(e, "GET", "/api/movies/"+id, "", nil), http.StatusNotFound)
	}

	// Film yang belum pernah direview cuma bisa dicari di TMDB kalau udah login
	budi := registerUser(t, e, "budi@example.com")
	wantStatus(t, sendJSON(e, "GET", "/api/movies/24/lookup", "", nil), http.StatusUnauthorized)
	wantStatus(t, sendJSON(e, "GET", "/api/movies/999/lookup", "", budi), http.StatusNotFound)
	movie := getMovie(t, e, "24/lookup", budi)
	if movie.Title != "Kill Bill: Vol. 1" || movie.Quip != nil || movie.Reviews == nil || movie.Mine != nil {
		t.Fatalf("film tanpa review salah: %+v", movie)
	}
	var saved int64
	app.DB.Model(&Movie{}).Count(&saved)
	if saved != 0 {
		t.Fatal("film yang cuma dilihat nggak perlu disimpan")
	}

	noError(t, app.DB.Exec("DELETE FROM sessions").Error)
	noError(t, app.DB.Exec("DELETE FROM users").Error)
	addUsers(t, app)
	for i := uint(1); i <= 23; i++ {
		addReview(t, app, 24, i, fmt.Sprint("Review ", i), int(i%4), time.Hour)
	}
	for _, sort := range []string{"likes", "newest"} {
		movie := getMovie(t, e, "24?sort="+sort, nil)
		if movie.Reviewers != 23 || movie.Average != 3 || movie.Spread != [5]int{0, 0, 23, 0, 0} || movie.Quip.Content != "Review 23" {
			t.Fatalf("ringkasan salah: %+v", movie.movieSummary)
		}
		all, more := movie.Reviews, movie.More
		for more {
			if len(all) > 30 {
				t.Fatal("muatannya nggak habis-habis")
			}
			rec := sendJSON(e, "GET", fmt.Sprintf("/api/movies/24/reviews?sort=%s&after=%d", sort, all[len(all)-1].ID), "", nil)
			wantStatus(t, rec, http.StatusOK)
			var page struct {
				Reviews []reviewResponse
				More    bool
			}
			noError(t, json.Unmarshal(rec.Body.Bytes(), &page))
			all, more = append(all, page.Reviews...), page.More
		}
		if len(all) != 23 {
			t.Fatalf("%s: jumlah review = %d", sort, len(all))
		}
		for i := 1; i < len(all); i++ {
			before, after := all[i-1], all[i]
			inOrder := before.ID > after.ID
			if sort == "likes" && before.Likes != after.Likes {
				inOrder = before.Likes > after.Likes
			}
			if !inOrder {
				t.Fatalf("%s: urutan salah di %d dan %d", sort, before.ID, after.ID)
			}
		}
	}
}

func TestClip(t *testing.T) {
	for _, test := range []struct{ content, want string }{
		{"  Dua\r\n\r\nbaris  ", "Dua baris"},
		{strings.Repeat("a", 120), strings.Repeat("a", 120)},
		{strings.Repeat("a", 121), strings.Repeat("a", 120) + "…"},
		{strings.Repeat("kata ", 30), strings.TrimSpace(strings.Repeat("kata ", 24)) + "…"},
		{strings.Repeat("😀", 130), strings.Repeat("😀", 120) + "…"},
	} {
		if got, cut := clip(test.content); got != test.want || cut != strings.HasSuffix(test.want, "…") {
			t.Fatalf("clip(%q) = %q, %v", test.content, got, cut)
		}
	}
}

func TestGzip(t *testing.T) {
	_, e := newTestApp(t)
	req := httptest.NewRequest("GET", "/final_project.css", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusOK)
	reader, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("CSS harusnya dikompres: %v", err)
	}
	text, err := io.ReadAll(reader)
	if err != nil || !strings.Contains(string(text), ":root") {
		t.Fatalf("isi CSS rusak: %v", err)
	}
}

func TestDeepColorImageLimit(t *testing.T) {
	_, e := newTestApp(t)
	cookie := registerUser(t, e, "budi@example.com")
	for _, test := range []struct{ side, status int }{{3000, http.StatusBadRequest}, {2000, http.StatusOK}} {
		var picture bytes.Buffer
		noError(t, png.Encode(&picture, solidImage{image.Rect(0, 0, test.side, test.side)}))
		fields := map[string]string{"currentPassword": "password-tes", "name": "Budi"}
		wantStatus(t, sendForm(t, e, "PUT", "/api/profile", fields, "photo", picture.Bytes(), cookie), test.status)
	}
}

// solidImage: gambar 16-bit satu warna, tanpa makan memori waktu tes
type solidImage struct{ image.Rectangle }

func (solidImage) ColorModel() color.Model   { return color.NRGBA64Model }
func (s solidImage) Bounds() image.Rectangle { return s.Rectangle }
func (solidImage) At(int, int) color.Color   { return color.NRGBA64{R: 1, A: 65535} }
