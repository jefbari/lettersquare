package main

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const maxTrending = 10

type oscarMovie struct {
	Title     string          `json:"title"`
	Image     string          `json:"image"`
	Reviewers int             `json:"reviewers"`
	Rating    float64         `json:"rating"`    // rata-rata, 0 kalau belum ada rating
	PinID     uint            `json:"pinId"`     // 0 kalau bukan pilihan admin
	TopReview *reviewResponse `json:"topReview"` // null kalau belum ada yang dapet like
}

// listOscar: pilihan admin di atas, lalu film dengan reviewer terbanyak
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

	movies := map[string]*oscarMovie{}
	reviewers := map[string]map[uint]bool{} // satu orang dihitung sekali per film
	ratings := map[string]map[uint]int{}    // rating terbaru tiap orang per film
	pinned := []*oscarMovie{}
	trending := []*oscarMovie{}

	for _, pin := range pins {
		movie := &oscarMovie{Title: pin.Title, Image: uploadURL(pin.ImageName), PinID: pin.ID}
		key := titleKey(pin.Title)
		movies[key] = movie
		reviewers[key] = map[uint]bool{}
		ratings[key] = map[uint]int{}
		pinned = append(pinned, movie)
	}

	for i, review := range reviews {
		key := titleKey(review.Title)
		movie := movies[key]
		if movie == nil {
			movie = &oscarMovie{Title: review.Title}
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

	sort.SliceStable(trending, func(a, b int) bool {
		return trending[a].Reviewers > trending[b].Reviewers
	})
	if len(trending) > maxTrending {
		trending = trending[:maxTrending]
	}
	return c.JSON(http.StatusOK, append(pinned, trending...))
}

func (app *App) createPin(c echo.Context) error {
	title := strings.TrimSpace(c.FormValue("title"))
	if title == "" || utf8.RuneCountInString(title) > 150 {
		return fail(c, http.StatusBadRequest, "bad_title")
	}

	imageName, err := app.optionalImage(c, "image", resizePoster)
	if err != nil {
		return err
	}
	if imageName == "" {
		reviewed, err := app.hasReview(title)
		if err != nil {
			return err
		}
		if !reviewed {
			return fail(c, http.StatusBadRequest, "pin_poster")
		}
	}

	pin := Pin{Title: title, TitleKey: titleKey(title), ImageName: imageName}
	if err := app.DB.Create(&pin).Error; err != nil {
		app.removeImage(imageName)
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

func (app *App) hasReview(title string) (bool, error) {
	var titles []string
	if err := app.DB.Model(&Review{}).Pluck("title", &titles).Error; err != nil {
		return false, err
	}
	for _, other := range titles {
		if titleKey(other) == titleKey(title) {
			return true, nil
		}
	}
	return false, nil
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

// titleKey bikin "Kill Bill" dan " kill  BILL " dianggap film yang sama
func titleKey(title string) string {
	return strings.ToLower(strings.Join(strings.Fields(title), " "))
}
