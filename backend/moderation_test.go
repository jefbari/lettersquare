package main

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestModeration(t *testing.T) {
	app, e := newTestApp(t)
	boss := registerUser(t, e, "boss@example.com")
	other := registerUser(t, e, "admin2@example.com")
	troll := registerUser(t, e, "troll@example.com")
	budi := registerUser(t, e, "budi@example.com")
	makeAdmin(app.DB, "boss@example.com")
	makeAdmin(app.DB, "admin2@example.com")

	wantStatus(t, postReview(t, e, "24", "1", troll), http.StatusCreated)  // review 1
	wantStatus(t, postReview(t, e, "680", "1", troll), http.StatusCreated) // review 2
	wantStatus(t, postReview(t, e, "24", "5", other), http.StatusCreated)  // review 3

	// Tamu dan user biasa nggak bisa apa-apa, dan nggak dikasih tau soal blokir
	for _, method := range []string{"PUT", "DELETE"} {
		wantStatus(t, sendJSON(e, method, "/api/reviews/1/author/block", "", nil), http.StatusUnauthorized)
		wantStatus(t, sendJSON(e, method, "/api/reviews/1/author/block", "", budi), http.StatusForbidden)
	}
	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1", "", budi), http.StatusForbidden)

	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/3/author/block", "", boss), http.StatusForbidden) // sesama admin
	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/99/author/block", "", boss), http.StatusNotFound)
	wantStatus(t, sendJSON(e, "PUT", "/api/reviews/1/author/block", "", boss), http.StatusNoContent)

	// Langsung keluar, dan nggak bisa masuk lagi
	login := func(password string) int {
		return sendJSON(e, "POST", "/api/login", `{"email":"troll@example.com","password":"`+password+`"}`, nil).Code
	}
	wantStatus(t, sendJSON(e, "GET", "/api/me", "", troll), http.StatusUnauthorized)
	wantStatus(t, postReview(t, e, "496", "1", troll), http.StatusUnauthorized)
	if login("password-tes") != http.StatusForbidden || login("salah-dong") != http.StatusUnauthorized {
		t.Fatal("akun yang diblokir harusnya ditolak, dan cuma pemilik passwordnya yang tau")
	}
	// Session yang sempat kebuat barengan sama blokir juga nggak berlaku
	noError(t, app.DB.Create(&Session{TokenHash: hashToken(troll.Value), UserID: 3, ExpiresAt: time.Now().Add(time.Hour)}).Error)
	wantStatus(t, sendJSON(e, "GET", "/api/me", "", troll), http.StatusUnauthorized)

	// Review lamanya tetap ada, dan status blokir cuma kelihatan admin
	if len(getMovie(t, e, "24", nil).Reviews) != 2 || len(getMovie(t, e, "680", nil).Reviews) != 1 {
		t.Fatal("review orang yang diblokir harusnya tetap ada")
	}
	for _, viewer := range []struct {
		cookie *http.Cookie
		sees   bool
	}{{nil, false}, {budi, false}, {boss, true}} {
		body := sendJSON(e, "GET", "/api/movies/24", "", viewer.cookie).Body.String()
		if strings.Contains(body, "authorBlocked") != viewer.sees || strings.Contains(body, "canBlock") != viewer.sees {
			t.Fatalf("info blokir salah sasaran: %s", body)
		}
	}

	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/1/author/block", "", boss), http.StatusNoContent)
	if login("password-tes") != http.StatusOK {
		t.Fatal("blokir udah dicabut, harusnya bisa login")
	}

	// Admin bisa hapus review orang, tapi nggak bisa ngedit
	wantStatus(t, sendForm(t, e, "PUT", "/api/reviews/2", map[string]string{"content": "x", "rating": "5"}, "", nil, boss), http.StatusForbidden)
	wantStatus(t, sendJSON(e, "DELETE", "/api/reviews/2", "", boss), http.StatusNoContent)
	if len(getMovie(t, e, "680", nil).Reviews) != 0 {
		t.Fatal("review harusnya kehapus")
	}

	noError(t, unblockEmail(app.DB, "Troll@example.com"))
	if unblockEmail(app.DB, "nggak-ada@example.com") == nil {
		t.Fatal("email yang nggak terdaftar harusnya error")
	}
}

func TestSlowConnectionIsCut(t *testing.T) {
	server := newServer("", http.NotFoundHandler())
	if server.ReadHeaderTimeout <= 0 || server.ReadHeaderTimeout > 10*time.Second || server.ReadTimeout <= 0 || server.IdleTimeout <= 0 {
		t.Fatalf("batas waktu server kurang ketat: %+v", server)
	}
	server.ReadHeaderTimeout = 200 * time.Millisecond // supaya tesnya nggak lama

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	noError(t, err)
	go server.Serve(listener)
	defer server.Close()

	conn, err := net.Dial("tcp", listener.Addr().String())
	noError(t, err)
	defer conn.Close()
	_, err = io.WriteString(conn, "GET / HTTP/1.1\r\nHost: x\r\n") // header sengaja nggak selesai
	noError(t, err)
	noError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	if _, err := io.Copy(io.Discard, bufio.NewReader(conn)); err != nil {
		t.Fatalf("koneksi harusnya diputus server: %v", err)
	}
}
