# LetterSquare

LetterSquare started as a fun experiment and is evolving into something bigger. A playground for creativity, experimentation, and continuous development, with the goal of becoming a platform for everyone to enjoy.

LetterSquare, web review film. Frontend HTML/CSS/JS, backend Go (Echo + GORM + SQLite).

## Cara jalanin

```bash
cd backend
go run .
```

Buka http://localhost:8080. Berhentiin pakai `Ctrl + C`.

## Jadiin akun lo admin

Bikin akun di web dulu, lalu:

```bash
cd backend
go run . admin email@lo.com
```

Admin bisa naruh film manual di Oscar Page.

## Tes

```bash
cd backend
go test ./...
```

## Yang gampang di-custom

- `notes.js`: teks konfirmasi dan teks yang muncul lewat JavaScript, versi tajem dan kalem
- `index.html`: teks tetap. Versi kalem ada di `data-calm`
- `backend/messages.go`: pesan error dari backend
- `final_project.css`: warna utama (`--emerald`)
- `backend/image.go`: ukuran dan kualitas gambar

Database dan gambar upload ada di `backend/data/` dan nggak ikut ke git.
