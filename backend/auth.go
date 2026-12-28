package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	cookieName      = "lettersquare_session"
	sessionDuration = 7 * 24 * time.Hour
)

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Photo   string `json:"photo"`
	IsAdmin bool   `json:"isAdmin"`
}

func newUserResponse(user User) userResponse {
	return userResponse{
		Name:    user.Name,
		Email:   user.Email,
		Photo:   uploadURL(user.PhotoName),
		IsAdmin: user.IsAdmin,
	}
}

func (app *App) register(c echo.Context) error {
	var req registerRequest
	if err := c.Bind(&req); err != nil {
		return fail(c, http.StatusBadRequest, "invalid_data")
	}

	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)

	if !validName(name) {
		return fail(c, http.StatusBadRequest, "bad_name")
	}
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
		return fail(c, http.StatusBadRequest, "bad_email")
	}
	if !validPassword(req.Password) {
		return fail(c, http.StatusBadRequest, "bad_password")
	}

	// Yang disimpan hash-nya, bukan password aslinya
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := User{Name: name, Email: email, PasswordHash: string(hash)}
	err = app.DB.Create(&user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return fail(c, http.StatusConflict, "email_taken")
	}
	if err != nil {
		return err
	}

	if err := app.startSession(c, user); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, newUserResponse(user))
}

func (app *App) login(c echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return fail(c, http.StatusBadRequest, "invalid_data")
	}

	// Pesannya sengaja sama, supaya orang nggak bisa nebak email mana yang terdaftar
	wrongLogin := fail(c, http.StatusUnauthorized, "wrong_login")

	var user User
	err := app.DB.Where("email = ?", normalizeEmail(req.Email)).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return wrongLogin
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return wrongLogin
	}
	// Dicek setelah password benar, supaya orang lain nggak bisa tau akun mana yang diblokir
	if user.IsBlocked {
		return fail(c, http.StatusForbidden, "blocked")
	}

	if err := app.startSession(c, user); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, newUserResponse(user))
}

func (app *App) logout(c echo.Context) error {
	if cookie, err := c.Cookie(cookieName); err == nil {
		err := app.DB.Where("token_hash = ?", hashToken(cookie.Value)).Delete(&Session{}).Error
		if err != nil {
			return err
		}
	}
	setSessionCookie(c, "", -1)
	return c.NoContent(http.StatusNoContent)
}

func (app *App) me(c echo.Context) error {
	user := c.Get("user").(*User)
	return c.JSON(http.StatusOK, newUserResponse(*user))
}

// requireLogin dipasang di endpoint yang wajib login
func (app *App) requireLogin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user, err := app.currentUser(c)
		if err != nil {
			return err
		}
		if user == nil {
			return fail(c, http.StatusUnauthorized, "login_first")
		}
		c.Set("user", user)
		return next(c)
	}
}

// requireAdmin dipasang setelah requireLogin
func (app *App) requireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !c.Get("user").(*User).IsAdmin {
			return fail(c, http.StatusForbidden, "admin_only")
		}
		return next(c)
	}
}

// currentUser hasilnya nil kalau belum login
func (app *App) currentUser(c echo.Context) (*User, error) {
	cookie, err := c.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}

	var session Session
	err = app.DB.Preload("User").
		Where("token_hash = ? AND expires_at > ?", hashToken(cookie.Value), time.Now().UTC()).
		First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if session.User.IsBlocked {
		return nil, nil
	}
	return &session.User, nil
}

func (app *App) startSession(c echo.Context, user User) error {
	now := time.Now().UTC()
	if err := app.DB.Where("expires_at <= ?", now).Delete(&Session{}).Error; err != nil {
		return err
	}

	// Token asli cuma ada di browser user. Database cukup nyimpen hash-nya.
	token := rand.Text()
	session := Session{TokenHash: hashToken(token), UserID: user.ID, ExpiresAt: now.Add(sessionDuration)}
	if err := app.DB.Create(&session).Error; err != nil {
		return err
	}
	setSessionCookie(c, token, int(sessionDuration.Seconds()))
	return nil
}

func setSessionCookie(c echo.Context, token string, maxAge int) {
	c.SetCookie(&http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true, // nggak bisa dibaca JavaScript
		Secure:   c.Scheme() == "https",
		SameSite: http.SameSiteLaxMode,
	})
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
