package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const (
	moviesPerLoad  = 10
	reviewsPerLoad = 10
	quipLength     = 120 // samain dengan QUIP_LENGTH di movie_page.js

	// Tepuk tangan yang dihitung buat urutan. Dari penulisnya sendiri nggak ikut,
	// supaya orang nggak bisa naikin review-nya sendiri.
	countedClaps = "(SELECT COUNT(*) FROM likes WHERE likes.review_id = reviews.id AND likes.user_id <> reviews.user_id)"
)

// movieSummary: satu film dengan celetukan terbaiknya
type movieSummary struct {
	movieResponse
	Average   float64         `json:"average"` // 0 kalau belum ada review
	Reviewers int             `json:"reviewers"`
	Quip      *reviewResponse `json:"quip"` // null kalau belum ada review
}

// ---------- Beranda ----------

type homeResponse struct {
	Star     *movieSummary  `json:"star"`     // cuma ada di muatan pertama
	StarKind string         `json:"starKind"` // week, all, atau fresh
	Movies   []movieSummary `json:"movies"`
	Next     uint           `json:"next"` // dikirim balik lewat ?after=, 0 kalau udah habis
}

// home ngasih bintang utama dan film yang paling baru direview, 10 sekali muat.
// Lanjutannya dihitung dari film terakhir, bukan nomor halaman, jadi review baru
// yang masuk di tengah jalan nggak bikin film muncul dua kali.
func (app *App) home(c echo.Context) error {
	user, err := app.currentUser(c)
	if err != nil {
		return err
	}
	after, _ := strconv.ParseUint(c.QueryParam("after"), 10, 32)
	starID, _ := strconv.ParseUint(c.QueryParam("star"), 10, 32)
	result := homeResponse{Movies: []movieSummary{}}

	if after == 0 {
		review, kind, err := app.starReview()
		if err != nil {
			return err
		}
		if review != nil {
			star, err := app.summaries([]uint{review.MovieID}, []Review{*review}, user)
			if err != nil {
				return err
			}
			result.Star, result.StarKind = &star[0], kind
			starID = uint64(review.MovieID)
		}
	}

	var rows []struct {
		MovieID uint
		Latest  uint
	}
	query := app.DB.Model(&Review{}).Select("movie_id, MAX(id) AS latest").
		Where("movie_id > 0 AND movie_id <> ?", starID).Group("movie_id").Order("latest DESC").Limit(moviesPerLoad + 1)
	if after > 0 {
		query = query.Having("MAX(id) < ?", after)
	}
	if err := query.Scan(&rows).Error; err != nil {
		return err
	}
	if len(rows) > moviesPerLoad {
		rows = rows[:moviesPerLoad]
		result.Next = rows[moviesPerLoad-1].Latest
	}

	ids := []uint{}
	for _, row := range rows {
		ids = append(ids, row.MovieID)
	}
	quips, err := app.bestReviews(ids)
	if err != nil {
		return err
	}
	if result.Movies, err = app.summaries(ids, quips, user); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

// starReview milih celetukan paling ramai minggu ini. Kalau nggak ada, yang paling
// ramai sepanjang waktu. Kalau belum ada tepuk tangan sama sekali, review terbaru.
func (app *App) starReview() (*Review, string, error) {
	for _, choice := range []struct{ kind, where, order string }{
		{"week", countedClaps + " > 0 AND julianday(created_at) >= julianday('now', '-7 days')", countedClaps + " DESC, id DESC"},
		{"all", countedClaps + " > 0", countedClaps + " DESC, id DESC"},
		{"fresh", "", "id DESC"},
	} {
		var reviews []Review
		err := app.DB.Preload("User").Where("movie_id > 0").Where(choice.where).Order(choice.order).Limit(1).Find(&reviews).Error
		if err != nil {
			return nil, "", err
		}
		if len(reviews) == 1 {
			return &reviews[0], choice.kind, nil
		}
	}
	return nil, "", nil
}

// bestReviews ngambil satu review per film: tepuk tangan terbanyak, lalu yang terbaru
func (app *App) bestReviews(movieIDs []uint) ([]Review, error) {
	ranked := app.DB.Model(&Review{}).
		Select("id, ROW_NUMBER() OVER (PARTITION BY movie_id ORDER BY "+countedClaps+" DESC, id DESC) AS place").
		Where("movie_id IN ?", movieIDs)
	var reviews []Review
	err := app.DB.Preload("User").
		Where("id IN (?)", app.DB.Table("(?) AS ranked", ranked).Select("id").Where("place = 1")).
		Find(&reviews).Error
	return reviews, err
}

// summaries nyusun data film sesuai urutan movieIDs
func (app *App) summaries(movieIDs []uint, quips []Review, user *User) ([]movieSummary, error) {
	catalog, err := app.moviesByID(movieIDs)
	if err != nil {
		return nil, err
	}

	var scores []struct {
		MovieID uint
		Average float64
		Total   int
	}
	// Satu orang cuma punya satu review per film, jadi jumlah review = jumlah orang
	err = app.DB.Model(&Review{}).Select("movie_id, AVG(rating) AS average, COUNT(*) AS total").
		Where("movie_id IN ?", movieIDs).Group("movie_id").Scan(&scores).Error
	if err != nil {
		return nil, err
	}
	responses, err := app.reviewResponses(quips, user)
	if err != nil {
		return nil, err
	}

	result := []movieSummary{}
	for _, id := range movieIDs {
		summary := movieSummary{movieResponse: newMovieResponse(catalog[id])}
		for _, score := range scores {
			if score.MovieID == id {
				summary.Average, summary.Reviewers = score.Average, score.Total
			}
		}
		for i := range responses {
			if responses[i].MovieID == id {
				responses[i].Content, responses[i].Cut = clip(responses[i].Content)
				summary.Quip = &responses[i]
			}
		}
		result = append(result, summary)
	}
	return result, nil
}

// clip motong di akhir kata. Tulisan user nggak pernah diubah, cuma dipotong.
func clip(content string) (string, bool) {
	flat := strings.Join(strings.Fields(content), " ")
	letters := []rune(flat)
	if len(letters) <= quipLength {
		return flat, false
	}
	short := string(letters[:quipLength+1])
	if space := strings.LastIndex(short, " "); space > 0 {
		short = short[:space]
	} else {
		short = string(letters[:quipLength]) // satu kata yang panjang banget
	}
	return short + "…", true
}

// ---------- Halaman film ----------

type movieDetail struct {
	movieSummary
	Applauded bool             `json:"applauded"` // celetukannya udah dapet tepuk tangan, bukan dari penulisnya
	Spread    [5]int           `json:"spread"`    // jumlah rating 1 sampai 5
	Mine      *reviewResponse  `json:"mine"`      // null kalau belum pernah review
	Reviews   []reviewResponse `json:"reviews"`
	More      bool             `json:"more"`
}

func (app *App) showMovie(c echo.Context) error {
	user, err := app.currentUser(c)
	if err != nil {
		return err
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return fail(c, http.StatusNotFound, "movie_not_found")
	}
	var movie Movie
	err = app.DB.First(&movie, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fail(c, http.StatusNotFound, "movie_not_found")
	}
	if err != nil {
		return err
	}

	quips, err := app.bestReviews([]uint{movie.ID})
	if err != nil {
		return err
	}
	summary, err := app.summaries([]uint{movie.ID}, quips, user)
	if err != nil {
		return err
	}
	result := movieDetail{movieSummary: summary[0]}

	var applauded int64
	err = app.DB.Model(&Review{}).Where("movie_id = ? AND "+countedClaps+" > 0", movie.ID).Count(&applauded).Error
	if err != nil {
		return err
	}
	result.Applauded = applauded > 0

	var counts []struct{ Rating, Total int }
	err = app.DB.Model(&Review{}).Select("rating, COUNT(*) AS total").
		Where("movie_id = ? AND rating BETWEEN 1 AND 5", movie.ID).Group("rating").Scan(&counts).Error
	if err != nil {
		return err
	}
	for _, count := range counts {
		result.Spread[count.Rating-1] = count.Total
	}

	if result.Reviews, result.More, err = app.loadReviews(c, movie.ID, user); err != nil {
		return err
	}
	if user != nil {
		var mine []Review
		if err := app.DB.Preload("User").Where("movie_id = ? AND user_id = ?", movie.ID, user.ID).Find(&mine).Error; err != nil {
			return err
		}
		responses, err := app.reviewResponses(mine, user)
		if err != nil {
			return err
		}
		if len(responses) == 1 {
			result.Mine = &responses[0]
		}
	}
	return c.JSON(http.StatusOK, result)
}

// movieReviews dipakai tombol "More noise" di halaman film
func (app *App) movieReviews(c echo.Context) error {
	user, err := app.currentUser(c)
	if err != nil {
		return err
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return fail(c, http.StatusNotFound, "movie_not_found")
	}
	reviews, more, err := app.loadReviews(c, uint(id), user)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"reviews": reviews, "more": more})
}

// loadReviews ngambil 10 review setelah ?after=. Urutannya dari tepuk tangan
// terbanyak, atau dari yang terbaru kalau ?sort=newest.
func (app *App) loadReviews(c echo.Context, movieID uint, user *User) ([]reviewResponse, bool, error) {
	after, _ := strconv.ParseUint(c.QueryParam("after"), 10, 32)
	query := app.DB.Preload("User").Where("movie_id = ?", movieID).Limit(reviewsPerLoad + 1)

	if c.QueryParam("sort") == "newest" {
		query = query.Order("id DESC")
		if after > 0 {
			query = query.Where("id < ?", after)
		}
	} else {
		query = query.Order(countedClaps + " DESC, id DESC")
		if after > 0 {
			last := app.DB.Model(&Review{}).Select(countedClaps).Where("id = ?", after)
			query = query.Where("("+countedClaps+", id) < (COALESCE((?), 0), ?)", last, after)
		}
	}

	var reviews []Review
	if err := query.Find(&reviews).Error; err != nil {
		return nil, false, err
	}
	more := len(reviews) > reviewsPerLoad
	if more {
		reviews = reviews[:reviewsPerLoad]
	}
	responses, err := app.reviewResponses(reviews, user)
	return responses, more, err
}
