package main

import "github.com/labstack/echo/v4"

type message struct {
	Sharp string // tema normal: nyeleneh ala kritikus film
	Calm  string // tema opposite: halus dan kalem
}

// ✏️ CUSTOM: semua pesan dari backend ada di sini.
// Habis diganti, restart server (Ctrl + C, lalu go run .)
var messages = map[string]message{
	"invalid_data":     {"That script is unreadable. Try again.", "We couldn't quite read that. Could you please try again?"},
	"too_many_tries":   {"Too many takes. Step off the set and try again in a bit.", "Let's take a short pause. Please try again in a moment."},
	"login_first":      {"Ew, login first. We don't know you.", "Please login first. We would love to meet you."},
	"wrong_login":      {"Wrong email or password. Terrible casting. Try again.", "We're so sorry, that email or password doesn't match. Please try again whenever you're ready."},
	"wrong_password":   {"Wrong current password. Nice try, impostor.", "Your current password doesn't seem to match. No rush, please try again."},
	"bad_name":         {"Every critic needs an alias. 50 characters max.", "Please choose a name of up to 50 characters."},
	"bad_email":        {"That email is pure fiction. Use a real one.", "That email doesn't look quite right. Could you please check it?"},
	"bad_password":     {"8 to 72 characters for the password. No short films here.", "Please use 8 to 72 characters, to keep your account safe."},
	"email_taken":      {"This email already has a seat. Login instead.", "This email is already with us. You are welcome to login."},
	"bad_movie":        {"Pick a movie from the list. We don't review imaginary films.", "Please choose a movie from the search results."},
	"movie_not_found":  {"That movie never made it to the screen.", "We couldn't find that movie. Perhaps try searching for it?"},
	"bad_search":       {"Search for something. Anything.", "Please type the name of a movie to search for."},
	"tmdb_key":         {"The movie list isn't plugged in yet. Blame the owner.", "The movie list isn't connected yet. Please try again another day."},
	"tmdb_down":        {"The movie list walked off the set. Try again in a bit.", "We can't reach the movie list right now. Please try again in a moment."},
	"bad_content":      {"Even silent films say something. Write 1 to 5000 characters.", "Please share a few words, up to 5000 characters."},
	"bad_rating":       {"Pick 1 to 5 stars. Sitting on the fence is not a rating.", "Please choose between 1 and 5 stars."},
	"review_exists":    {"You already heckled this one. Edit it instead.", "You have already shared your thoughts on this movie. You are welcome to edit them."},
	"review_not_found": {"That review never made it to the screen.", "We couldn't find that review. It may have been removed."},
	"not_your_review":  {"Not your review, not your cut.", "This review belongs to someone else, so it stays as it is."},
	"blocked":          {"You've been thrown out of the theater. The boss was clear.", "We're sorry, this account has been suspended by our management."},
	"block_admin":      {"You can't throw out the management.", "Admin accounts cannot be suspended here."},
	"admin_only":       {"Academy members only. You're not on the list.", "This part is kindly reserved for admins."},
	"pin_exists":       {"Already on the red carpet.", "This movie is already on the list."},
	"pin_not_found":    {"That movie already left the red carpet.", "That movie is no longer on the list."},
	"image_too_big":    {"Image too big. 10 MB max, this isn't IMAX.", "This image is a little too large. Please keep it under 10 MB."},
	"image_format":     {"Only JPG, PNG, or WebP make the cut.", "Please use a JPG, PNG, or WebP image."},
	"image_broken":     {"That image is corrupted. Burn the negative.", "This image seems to be damaged. Could you please try another one?"},
	"image_resolution": {"That resolution is way too high. 13 megapixels max.", "This image has a very high resolution. Could you please use one of up to 13 megapixels?"},
	"image_ratio":      {"That's a ribbon, not a picture. Crop it.", "This image is a little too long and narrow. Could you please crop it first?"},
}

// fail bikin response error. Frontend ngirim header X-Tone buat milih gaya bahasa.
func fail(c echo.Context, status int, key string) error {
	text := messages[key].Sharp
	if c.Request().Header.Get("X-Tone") == "calm" {
		text = messages[key].Calm
	}
	return echo.NewHTTPError(status, text)
}
