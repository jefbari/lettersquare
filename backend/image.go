package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"image"
	"image/color"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp" // supaya bisa baca WebP
)

const (
	maxUploadBytes = 10 << 20   // 10 MB
	maxPixels      = 13_000_000 // 13 MP, foto HP 12 MP masih muat
	maxImageRatio  = 5          // sisi panjang maksimal 5 kali sisi pendek
	maxImageSide   = 800        // sisi terpanjang setelah dikecilin, dalam pixel
	avatarSide     = 256        // foto profil, dalam pixel
	jpegQuality    = 80
)

// imageSlot cuma muat satu, jadi gambar diproses bergantian.
// Satu gambar butuh memori besar waktu dibuka. Kalau barengan, server kecil bisa mati.
var imageSlot = make(chan struct{}, 1)

// imageError isinya key pesan di messages.go
type imageError string

func (e imageError) Error() string { return string(e) }

type resizeFunc func(image.Image) image.Image

// Fit cuma ngecilin, gambar yang udah kecil nggak diperbesar
func resizePoster(picture image.Image) image.Image {
	return imaging.Fit(picture, maxImageSide, maxImageSide, imaging.Lanczos)
}

// Foto profil dipotong jadi kotak dari tengah
func resizeAvatar(picture image.Image) image.Image {
	return imaging.Fill(picture, avatarSide, avatarSide, imaging.Center, imaging.Lanczos)
}

// saveImage ngecilin gambar, ngubah jadi JPEG, lalu nyimpen dengan nama acak
func saveImage(ctx context.Context, file *multipart.FileHeader, dir string, resize resizeFunc) (string, error) {
	select {
	case imageSlot <- struct{}{}:
		defer func() { <-imageSlot }()
	case <-ctx.Done(): // user nutup halaman waktu masih antre
		return "", ctx.Err()
	}

	source, err := file.Open()
	if err != nil {
		return "", err
	}
	defer source.Close()

	data, err := io.ReadAll(io.LimitReader(source, maxUploadBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxUploadBytes {
		return "", imageError("image_too_big")
	}

	// Cek isi file-nya, bukan namanya. Nama file bisa dipalsuin.
	switch http.DetectContentType(data) {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return "", imageError("image_format")
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", imageError("image_broken")
	}
	if config.Width*config.Height > maxPixels {
		return "", imageError("image_resolution")
	}
	// Gambar yang tipis banget jadi raksasa waktu dipotong jadi kotak buat foto profil
	if max(config.Width, config.Height) > maxImageRatio*min(config.Width, config.Height) {
		return "", imageError("image_ratio")
	}

	// AutoOrientation: foto dari HP nggak jadi miring
	picture, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
	if err != nil {
		return "", imageError("image_broken")
	}

	picture = resize(picture)

	// JPEG nggak punya transparansi, jadi bagian transparan dikasih latar putih
	size := picture.Bounds().Size()
	canvas := imaging.New(size.X, size.Y, color.White)
	canvas = imaging.Overlay(canvas, picture, image.Point{}, 1)

	name := rand.Text() + ".jpg"
	err = imaging.Save(canvas, filepath.Join(dir, name), imaging.JPEGQuality(jpegQuality))
	return name, err
}
