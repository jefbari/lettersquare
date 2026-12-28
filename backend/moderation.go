package main

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// blockAuthor ngeblokir penulis sebuah review. Review-nya tetap ada, dan dihapus
// terpisah kalau perlu. Lewat review, jadi ID akun nggak perlu dikirim ke browser.
func (app *App) blockAuthor(c echo.Context) error {
	review, err := app.findReview(c)
	if err != nil {
		return err
	}

	err = app.DB.Transaction(func(tx *gorm.DB) error {
		// Admin dicek di query yang sama, jadi nggak ada celah di antara cek dan blokir
		result := tx.Model(&User{}).Where("id = ? AND is_admin = ?", review.UserID, false).Update("is_blocked", true)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fail(c, http.StatusForbidden, "block_admin")
		}
		// Session dihapus supaya langsung keluar dari semua perangkat
		return tx.Where("user_id = ?", review.UserID).Delete(&Session{}).Error
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (app *App) unblockAuthor(c echo.Context) error {
	review, err := app.findReview(c)
	if err != nil {
		return err
	}
	if err := app.DB.Model(&User{}).Where("id = ?", review.UserID).Update("is_blocked", false).Error; err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

// unblockEmail dipakai lewat terminal, buat akun yang review-nya udah nggak ada
func unblockEmail(db *gorm.DB, email string) error {
	result := db.Model(&User{}).Where("email = ?", normalizeEmail(email)).Update("is_blocked", false)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("email itu nggak terdaftar")
	}
	return nil
}
