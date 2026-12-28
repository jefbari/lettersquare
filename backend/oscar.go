package main

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const maxTrending = 10

type oscarMovie struct {
	MovieID   uint            `json:"movieId"` // 0 kalau bukan film TMDB
	Title     string          `json:"title"`
	Year      string          `json:"year"`
	Image     string          `json:"image"`
	Reviewers int             `json:"reviewers"`
	Rating    float64         `json:"rating"`    // rata-rata, 0 kalau belum ada rating
	PinID     uint            `json:"pinId"`     // 0 kalau bukan pilihan admin
	TopReview *reviewResponse `json:"topReview"` // null kalau belum ada yang dapet like
}

// listOscar: pilihan admin di atas, lalu film dengan rata-rata rating tertinggi
func (app *App) listOscar(c echo.Context) error {
	user, err := app.currentUser(c)
	if err != nil {
		return err
	}

	var pins []Pin
	if err := app.DB.Order("id DESC").Find(&pins).Error; err != nil {
		return err
	}
	var reviews []Review
	if err := app.DB.Preload("User").Order("id DESC").Find(&reviews).Error; err != nil {
		return err
	}
	responses, err := app.reviewResponses(reviews, user)
	if err != nil {
		return err
	}

	pinnedIDs := []uint{}
	for _, pin := range pins {
		pinnedIDs = append(pinnedIDs, pin.MovieID)
	}
	catalog, err := app.moviesByID(pinnedIDs)
	if err != nil {
		return err
	}

	movies := map[string]*oscarMovie{}
	reviewers := map[string]map[uint]bool{} // satu orang dihitung sekali per film
	ratings := map[string]map[uint]int{}    // rating terbaru tiap orang per film
	pinned := []*oscarMovie{}
	trending := []*oscarMovie{}

	for _, pin := range pins {
		movie := &oscarMovie{MovieID: pin.MovieID, Title: pin.Title, Image: uploadURL(pin.ImageName), PinID: pin.ID}
		if film, found := catalog[pin.MovieID]; found {
			movie.Title, movie.Year, movie.Image = film.Title, film.Year, posterURL(film.PosterPath, posterSize)
		}
		key := movieKey(pin.MovieID, pin.Title)
		movies[key] = movie
		reviewers[key] = map[uint]bool{}
		ratings[key] = map[uint]int{}
		pinned = append(pinned, movie)
	}

	for i, review := range reviews {
		key := movieKey(review.MovieID, review.Title)
		movie := movies[key]
		if movie == nil {
			movie = &oscarMovie{MovieID: review.MovieID, Title: responses[i].Title, Year: responses[i].Year}
			movies[key] = movie
			reviewers[key] = map[uint]bool{}
			ratings[key] = map[uint]int{}
			trending = append(trending, movie)
		}
		if movie.Image == "" {
			movie.Image = responses[i].Image
		}

		reviewers[key][review.UserID] = true
		movie.Reviewers = len(reviewers[key])

		// Review diurutin dari yang terbaru, jadi yang pertama ketemu yang dipakai
		if _, counted := ratings[key][review.UserID]; !counted && review.Rating > 0 {
			ratings[key][review.UserID] = review.Rating
		}

		likes := responses[i].Likes
		if likes > 0 && (movie.TopReview == nil || likes > movie.TopReview.Likes) {
			movie.TopReview = &responses[i]
		}
	}

	for key, movie := range movies {
		movie.Rating = average(ratings[key])
	}

	// Rating seri: yang reviewer-nya lebih banyak menang. Masih seri: yang review-nya paling baru.
	sort.SliceStable(trending, func(a, b int) bool {
		if trending[a].Rating != trending[b].Rating {
			return trending[a].Rating > trending[b].Rating
		}
		return trending[a].Reviewers > trending[b].Reviewers
	})
	if len(trending) > maxTrending {
		trending = trending[:maxTrending]
	}
	return c.JSON(http.StatusOK, append(pinned, trending...))
}

func (app *App) createPin(c echo.Context) error {
	movie, err := app.pickMovie(c)
	if err != nil {
		return err
	}

	pin := Pin{MovieID: movie.ID, TitleKey: movieKey(movie.ID, "")}
	if err := app.DB.Create(&pin).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return fail(c, http.StatusConflict, "pin_exists")
		}
		return err
	}
	return c.JSON(http.StatusCreated, map[string]uint{"id": pin.ID})
}

func (app *App) deletePin(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return fail(c, http.StatusNotFound, "pin_not_found")
	}

	var pin Pin
	err = app.DB.First(&pin, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fail(c, http.StatusNotFound, "pin_not_found")
	}
	if err != nil {
		return err
	}
	if err := app.DB.Delete(&pin).Error; err != nil {
		return err
	}
	app.removeImage(pin.ImageName)
	return c.NoContent(http.StatusNoContent)
}

func average(ratings map[uint]int) float64 {
	if len(ratings) == 0 {
		return 0
	}
	total := 0
	for _, rating := range ratings {
		total += rating
	}
	return float64(total) / float64(len(ratings))
}

// movieKey nentuin mana yang dihitung film yang sama. Film dari TMDB pakai ID,
// jadi typo nggak ngaruh. Review lama belum punya ID, jadi masih pakai judul.
func movieKey(movieID uint, title string) string {
	if movieID > 0 {
		return "tmdb:" + strconv.Itoa(int(movieID))
	}
	return titleKey(title)
}

// titleKey bikin "Kill Bill" dan " kill  BILL " dianggap film yang sama
func titleKey(title string) string {
	return strings.ToLower(strings.Join(strings.Fields(title), " "))
}
