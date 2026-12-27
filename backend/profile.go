package main

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// updateProfile ganti alias, foto, dan/atau password.
// Password yang sekarang wajib diisi buat perubahan apa pun.
func (app *App) updateProfile(c echo.Context) error {
	user := c.Get("user").(*User)

	currentPassword := c.FormValue("currentPassword")
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)) != nil {
		return fail(c, http.StatusForbidden, "wrong_password")
	}

	name := strings.TrimSpace(c.FormValue("name"))
	if !validName(name) {
		return fail(c, http.StatusBadRequest, "bad_name")
	}
	changes := map[string]any{"name": name}

	newPassword := c.FormValue("newPassword")
	if newPassword != "" {
		if !validPassword(newPassword) {
			return fail(c, http.StatusBadRequest, "bad_password")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		changes["password_hash"] = string(hash)
	}

	newPhoto, err := app.optionalImage(c, "photo", resizeAvatar)
	if err != nil {
		return err
	}
	if newPhoto != "" {
		changes["photo_name"] = newPhoto
	}

	oldPhoto := user.PhotoName
	err = app.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(user).Updates(changes).Error; err != nil {
			return err
		}
		if newPassword == "" {
			return nil
		}
		// Password ganti: semua perangkat lain otomatis logout
		cookie, err := c.Cookie(cookieName)
		if err != nil {
			return err
		}
		return tx.Where("user_id = ? AND token_hash <> ?", user.ID, hashToken(cookie.Value)).Delete(&Session{}).Error
	})
	if err != nil {
		app.removeImage(newPhoto)
		return err
	}
	if newPhoto != "" {
		app.removeImage(oldPhoto)
	}

	var updated User
	if err := app.DB.First(&updated, user.ID).Error; err != nil {
		return err
	}
	return c.JSON(http.StatusOK, newUserResponse(updated))
}

// logoutAll ngeluarin akun ini dari semua perangkat
func (app *App) logoutAll(c echo.Context) error {
	user := c.Get("user").(*User)
	if err := app.DB.Where("user_id = ?", user.ID).Delete(&Session{}).Error; err != nil {
		return err
	}
	setSessionCookie(c, "", -1)
	return c.NoContent(http.StatusNoContent)
}

// optionalImage nyimpen gambar kalau dikirim. Hasilnya "" kalau nggak ada gambar.
func (app *App) optionalImage(c echo.Context, field string, resize resizeFunc) (string, error) {
	file, err := c.FormFile(field)
	if errors.Is(err, http.ErrMissingFile) {
		return "", nil
	}
	if err != nil {
		return "", fail(c, http.StatusBadRequest, "invalid_data")
	}

	name, err := saveImage(c.Request().Context(), file, app.UploadDir, resize)
	var bad imageError
	if errors.As(err, &bad) {
		return "", fail(c, http.StatusBadRequest, string(bad))
	}
	return name, err
}

func validName(name string) bool {
	return name != "" && utf8.RuneCountInString(name) <= 50
}

// bcrypt cuma bisa memproses maksimal 72 byte
func validPassword(password string) bool {
	return len(password) >= 8 && len(password) <= 72
}
