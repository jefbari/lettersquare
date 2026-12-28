package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type reviewResponse struct {
	ID          uint      `json:"id"`
	MovieID     uint      `json:"movieId"` // 0 buat review lama
	Title       string    `json:"title"`
	Year        string    `json:"year"` // "" buat review lama
	Content     string    `json:"content"`
	Image       string    `json:"image"`
	Rating      int       `json:"rating"` // 0 kalau belum ada rating
	Author      string    `json:"author"`
	AuthorPhoto string    `json:"authorPhoto"`
	Time        time.Time `json:"time"`
	Edited      bool      `json:"edited"`
	IsMine      bool      `json:"isMine"`
	Likes       int       `json:"likes"`
	Liked       bool      `json:"liked"` // udah di-like sama user yang lagi login

	// Dua ini cuma dikirim ke admin
	CanBlock      bool `json:"canBlock,omitempty"`
	AuthorBlocked bool `json:"authorBlocked,omitempty"`
}

func (app *App) listReviews(c echo.Context) error {
	user, err := app.currentUser(c)
	if err != nil {
		return err
	}

	var reviews []Review
	if err := app.DB.Preload("User").Order("id DESC").Find(&reviews).Error; err != nil {
		return err
	}

	result, err := app.reviewResponses(reviews, user)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

// reviewResponses ngubah data database jadi bentuk yang dikirim ke frontend.
// user boleh nil kalau belum login.
func (app *App) reviewResponses(reviews []Review, user *User) ([]reviewResponse, error) {
	var counts []struct {
		ReviewID uint
		Total    int
	}
	err := app.DB.Model(&Like{}).Select("review_id, COUNT(*) AS total").Group("review_id").Scan(&counts).Error
	if err != nil {
		return nil, err
	}
	likes := map[uint]int{}
	for _, count := range counts {
		likes[count.ReviewID] = count.Total
	}

	liked := map[uint]bool{}
	if user != nil {
		var ids []uint
		if err := app.DB.Model(&Like{}).Where("user_id = ?", user.ID).Pluck("review_id", &ids).Error; err != nil {
			return nil, err
		}
		for _, id := range ids {
			liked[id] = true
		}
	}

	movies, err := app.moviesByID()
	if err != nil {
		return nil, err
	}

	isAdmin := user != nil && user.IsAdmin
	result := []reviewResponse{}
	for _, review := range reviews {
		title, year, poster := review.Title, "", uploadURL(review.ImageName)
		if movie, found := movies[review.MovieID]; found {
			title, year, poster = movie.Title, movie.Year, posterURL(movie.PosterPath, posterSize)
		}
		result = append(result, reviewResponse{
			ID:          review.ID,
			MovieID:     review.MovieID,
			Title:       title,
			Year:        year,
			Content:     review.Content,
			Image:       poster,
			Rating:      review.Rating,
			Author:      review.User.Name,
			AuthorPhoto: uploadURL(review.User.PhotoName),
			Time:        review.CreatedAt,
			Edited:      review.EditedAt != nil,
			IsMine:      user != nil && user.ID == review.UserID,
			Likes:       likes[review.ID],
			Liked:       liked[review.ID],

			CanBlock:      isAdmin && !review.User.IsAdmin,
			AuthorBlocked: isAdmin && review.User.IsBlocked,
		})
	}
	return result, nil
}

func (app *App) createReview(c echo.Context) error {
	user := c.Get("user").(*User)
	content, rating, err := reviewInput(c)
	if err != nil {
		return err
	}

	movie, err := app.pickMovie(c)
	if err != nil {
		return err
	}

	review := Review{UserID: user.ID, MovieID: movie.ID, Content: content, Rating: rating}
	err = app.DB.Create(&review).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return fail(c, http.StatusConflict, "review_exists")
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]uint{"id": review.ID})
}

// editReview ganti isi dan rating. Filmnya tetap, dan like-nya nggak hilang.
func (app *App) editReview(c echo.Context) error {
	user := c.Get("user").(*User)

	review, err := app.findReview(c)
	if err != nil {
		return err
	}
	if review.UserID != user.ID {
		return fail(c, http.StatusForbidden, "not_your_review")
	}

	content, rating, err := reviewInput(c)
	if err != nil {
		return err
	}
	changes := map[string]any{"content": content, "rating": rating, "edited_at": time.Now()}
	if err := app.DB.Model(review).Updates(changes).Error; err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func reviewInput(c echo.Context) (string, int, error) {
	content := strings.TrimSpace(c.FormValue("content"))
	if content == "" || utf8.RuneCountInString(content) > 5000 {
		return "", 0, fail(c, http.StatusBadRequest, "bad_content")
	}
	rating, err := strconv.Atoi(c.FormValue("rating"))
	if err != nil || rating < 1 || rating > 5 {
		return "", 0, fail(c, http.StatusBadRequest, "bad_rating")
	}
	return content, rating, nil
}

// deleteReview cuma buat penulisnya dan admin
func (app *App) deleteReview(c echo.Context) error {
	user := c.Get("user").(*User)

	review, err := app.findReview(c)
	if err != nil {
		return err
	}
	if review.UserID != user.ID && !user.IsAdmin {
		return fail(c, http.StatusForbidden, "not_your_review")
	}

	if err := app.DB.Delete(review).Error; err != nil {
		return err
	}
	app.removeImage(review.ImageName)
	return c.NoContent(http.StatusNoContent)
}

func (app *App) likeReview(c echo.Context) error {
	user := c.Get("user").(*User)
	review, err := app.findReview(c)
	if err != nil {
		return err
	}
	// DoNothing: like dua kali tetap dihitung satu
	like := Like{UserID: user.ID, ReviewID: review.ID}
	err = app.DB.Clauses(clause.OnConflict{DoNothing: true}).Omit(clause.Associations).Create(&like).Error
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (app *App) unlikeReview(c echo.Context) error {
	user := c.Get("user").(*User)
	review, err := app.findReview(c)
	if err != nil {
		return err
	}
	err = app.DB.Where("user_id = ? AND review_id = ?", user.ID, review.ID).Delete(&Like{}).Error
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (app *App) findReview(c echo.Context) (*Review, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return nil, fail(c, http.StatusNotFound, "review_not_found")
	}
	var review Review
	err = app.DB.First(&review, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fail(c, http.StatusNotFound, "review_not_found")
	}
	return &review, err
}

// uploadURL hasilnya "" kalau nggak ada gambar
func uploadURL(name string) string {
	if name == "" {
		return ""
	}
	return "/uploads/" + name
}

func (app *App) removeImage(name string) {
	if name == "" {
		return
	}
	if err := os.Remove(filepath.Join(app.UploadDir, name)); err != nil {
		log.Println("gagal hapus gambar:", err)
	}
}
