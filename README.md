# Heckle

Heckle started as a fun experiment and is evolving into something bigger. A playground for creativity, experimentation, and continuous development, with the goal of becoming a platform for everyone to enjoy.

Heckle, web review film. Frontend HTML/CSS/JS, backend Go (Echo + GORM + SQLite).

## Cara jalanin

```bash
cd backend
go run .
```

Buka http://localhost:8080. Berhentiin pakai `Ctrl + C`.

## Sambungin ke TMDB

Daftar film dan poster datang dari [TMDB](https://www.themoviedb.org). Tanpa token, Heckle tetap nyala, tapi user nggak bisa nyari film buat di-review.

1. Minta akses API di pengaturan akun TMDB, gratis buat nonkomersial.
2. Copy **API Key** atau **API Read Access Token**, lalu simpan di `backend/tmdb-key.txt`.

File itu nggak ikut ke git. Bisa juga pakai environment variable `TMDB_TOKEN`.

## Jadiin akun lo admin

Bikin akun di web dulu, lalu:

```bash
cd backend
go run . admin email@lo.com
```

Admin bisa naruh film manual di halaman Red Carpet, hapus review siapa pun, dan blokir akun lewat tombol di review-nya. Akun yang diblokir langsung keluar dan nggak bisa login. Review lamanya tetap ada.

Blokir dicabut lewat tombol yang sama. Kalau review-nya udah nggak ada:

```bash
cd backend
go run . unblock email@orang.com
```

## Backup dan restore

```bash
cd backend
go run . backup
go run . restore
go run . restore 2026-12-27_20-30-00
```

- `backup` nyalin database dan gambar ke `backend/backups/`. Boleh dijalanin waktu server nyala.
- `restore` tanpa nama nampilin daftar backup. Dengan nama, data diganti isi backup itu. Matiin server dulu.
- Data yang diganti waktu restore nggak dihapus, tapi dipindah ke `backend/backups/`.
- Kalau update aplikasi ngubah struktur database, backup dibuat otomatis waktu server dinyalain.

Backup ada di laptop yang sama dan isinya data user. Salin juga ke tempat lain yang aman, dan jangan di-upload ke GitHub.

## Tes

```bash
cd backend
go test ./...
```

## Yang gampang di-custom

- `notes.js`: teks konfirmasi dan teks yang muncul lewat JavaScript, versi tajem dan kalem
- `usher_words.js`: kata yang dirapihin Usher di celetukan besar
- `index.html`: teks tetap. Versi kalem ada di `data-calm`
- `backend/messages.go`: pesan error dari backend
- `final_project.css`: warna, font, dan sudut buat Heckle (`:root`) dan Usher (`html.opposite`)
- `backend/image.go`: ukuran dan kualitas gambar

Database dan gambar upload ada di `backend/data/` dan nggak ikut ke git.
