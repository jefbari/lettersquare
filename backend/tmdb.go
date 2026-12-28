package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const (
	tmdbKeyFile = "tmdb-key.txt" // nggak ikut ke git
	maxResults  = 8
	posterSize  = "w342" // lebar 342 pixel, cukup tajam buat kartu review
	// Aturan TMDB: data nggak boleh disimpan lebih dari 6 bulan. Diperbarui di bulan ke-5.
	movieMaxAge = 150 * 24 * time.Hour
)

var (
	errNoKey         = errors.New("kunci TMDB belum diisi di backend/" + tmdbKeyFile)
	errMovieNotFound = errors.New("film nggak ada di TMDB")
	apiKeyPattern    = regexp.MustCompile(`^[0-9a-f]{32}$`) // API Key pendek. Selain itu dianggap Read Access Token
	posterPattern    = regexp.MustCompile(`^/[A-Za-z0-9]+\.(jpg|png)$`)
)

// tmdbClient ngobrol sama TMDB. Token cuma dipakai di sini, nggak pernah ke browser.
type tmdbClient struct {
	BaseURL string
	Token   func() string
	HTTP    *http.Client
}

func newTMDB() *tmdbClient {
	return &tmdbClient{BaseURL: "https://api.themoviedb.org/3", Token: readToken, HTTP: &http.Client{Timeout: 8 * time.Second}}
}

// readToken dibaca tiap dibutuhin, jadi habis ngisi file server nggak perlu direstart
func readToken() string {
	if token := os.Getenv("TMDB_TOKEN"); token != "" {
		return token
	}
	data, err := os.ReadFile(tmdbKeyFile)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			return line
		}
	}
	return ""
}

type tmdbMovie struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	ReleaseDate string `json:"release_date"` // contoh: 1999-10-15, bisa kosong
	PosterPath  string `json:"poster_path"`
}

func (m tmdbMovie) toMovie() Movie {
	movie := Movie{ID: m.ID, Title: m.Title, FetchedAt: time.Now()}
	if len(m.ReleaseDate) >= 4 {
		movie.Year = m.ReleaseDate[:4]
	}
	if posterPattern.MatchString(m.PosterPath) {
		movie.PosterPath = m.PosterPath
	}
	return movie
}

func (t *tmdbClient) search(ctx context.Context, query string) ([]Movie, error) {
	var page struct {
		Results []tmdbMovie `json:"results"`
	}
	if err := t.get(ctx, "/search/movie?include_adult=false&query="+url.QueryEscape(query), &page); err != nil {
		return nil, err
	}
	movies := []Movie{}
	for _, result := range page.Results {
		if len(movies) < maxResults && result.ID > 0 && result.Title != "" {
			movies = append(movies, result.toMovie())
		}
	}
	return movies, nil
}

func (t *tmdbClient) movie(ctx context.Context, id uint) (Movie, error) {
	var result tmdbMovie
	if err := t.get(ctx, "/movie/"+strconv.Itoa(int(id)), &result); err != nil {
		return Movie{}, err
	}
	if result.ID != id || result.Title == "" {
		return Movie{}, errMovieNotFound
	}
	return result.toMovie(), nil
}

func (t *tmdbClient) get(ctx context.Context, path string, result any) error {
	token := t.Token()
	if token == "" {
		return errNoKey
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.BaseURL+path, nil)
	if err != nil {
		return err
	}
	// TMDB ngasih dua macam kunci, dan dua-duanya bisa dipakai
	if apiKeyPattern.MatchString(token) {
		query := req.URL.Query()
		query.Set("api_key", token)
		req.URL.RawQuery = query.Encode()
	} else {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := t.HTTP.Do(req)
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err // tanpa alamatnya, karena isinya kunci TMDB dan kata yang dicari user
	}
	if err != nil {
		return err
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		return json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20)).Decode(result)
	case http.StatusNotFound:
		return errMovieNotFound
	case http.StatusUnauthorized:
		return errors.New("kunci ditolak TMDB. Cek lagi isi backend/" + tmdbKeyFile)
	default:
		return fmt.Errorf("TMDB membalas status %d", res.StatusCode)
	}
}

type movieResponse struct {
	ID     uint   `json:"id"`
	Title  string `json:"title"`
	Year   string `json:"year"`
	Poster string `json:"poster"` // "/abc.jpg", ukurannya dipilih browser. "" kalau nggak ada
}

func newMovieResponse(movie Movie) movieResponse {
	return movieResponse{movie.ID, movie.Title, movie.Year, movie.PosterPath}
}

func (app *App) searchMovies(c echo.Context) error {
	query := strings.TrimSpace(c.QueryParam("q"))
	if query == "" || len(query) > 200 {
		return fail(c, http.StatusBadRequest, "bad_search")
	}
	movies, err := app.TMDB.search(c.Request().Context(), query)
	if err != nil {
		return failTMDB(c, err)
	}
	result := []movieResponse{}
	for _, movie := range movies {
		result = append(result, newMovieResponse(movie))
	}
	return c.JSON(http.StatusOK, result)
}

// lookupMovie buat buka halaman film yang belum pernah direview siapa pun
func (app *App) lookupMovie(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return fail(c, http.StatusNotFound, "movie_not_found")
	}
	movie, err := app.TMDB.movie(c.Request().Context(), uint(id))
	if errors.Is(err, errMovieNotFound) {
		return fail(c, http.StatusNotFound, "movie_not_found")
	}
	if err != nil {
		return failTMDB(c, err)
	}
	return c.JSON(http.StatusOK, movieDetail{
		movieSummary: movieSummary{movieResponse: newMovieResponse(movie)},
		Reviews:      []reviewResponse{},
	})
}

// pickMovie ngambil film yang dipilih user. Judul dan poster selalu dari TMDB,
// bukan dari browser, jadi nggak bisa dipalsuin.
func (app *App) pickMovie(c echo.Context) (*Movie, error) {
	id, err := strconv.ParseUint(c.FormValue("movieId"), 10, 32)
	if err != nil || id == 0 {
		return nil, fail(c, http.StatusBadRequest, "bad_movie")
	}

	var saved Movie
	err = app.DB.First(&saved, id).Error
	if err == nil {
		return &saved, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	movie, err := app.TMDB.movie(c.Request().Context(), uint(id))
	if errors.Is(err, errMovieNotFound) {
		return nil, fail(c, http.StatusBadRequest, "bad_movie")
	}
	if err != nil {
		return nil, failTMDB(c, err)
	}
	// Save: kalau dua orang milih film baru yang sama barengan, dua-duanya aman
	return &movie, app.DB.Save(&movie).Error
}

func failTMDB(c echo.Context, err error) error {
	if errors.Is(err, context.Canceled) {
		return err // user udah ngetik lagi atau nutup halaman
	}
	log.Println("TMDB:", err)
	if errors.Is(err, errNoKey) {
		return fail(c, http.StatusServiceUnavailable, "tmdb_key")
	}
	return fail(c, http.StatusBadGateway, "tmdb_down")
}

func (app *App) moviesByID(ids []uint) (map[uint]Movie, error) {
	var movies []Movie
	err := app.DB.Where("id IN ?", ids).Find(&movies).Error
	result := map[uint]Movie{}
	for _, movie := range movies {
		result[movie.ID] = movie
	}
	return result, err
}

// refreshMovies memperbarui data film yang udah lama
func (app *App) refreshMovies(ctx context.Context) {
	var movies []Movie
	if err := app.DB.Where("fetched_at < ?", time.Now().Add(-movieMaxAge)).Find(&movies).Error; err != nil {
		log.Println("gagal cek data film:", err)
		return
	}
	for _, old := range movies {
		movie, err := app.TMDB.movie(ctx, old.ID)
		if err == nil {
			err = app.DB.Save(&movie).Error
		}
		if err != nil {
			log.Println("gagal memperbarui film", old.ID, err)
		}
	}
}

// posterURL langsung ke server gambar TMDB. Hasilnya "" kalau film nggak punya poster
func posterURL(path, size string) string {
	if path == "" {
		return ""
	}
	return "https://image.tmdb.org/t/p/" + size + path
}
