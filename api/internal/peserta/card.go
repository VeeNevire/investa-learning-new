package peserta

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/skip2/go-qrcode"
	"golang.org/x/image/draw"
)

// Ukuran kartu dan QR sama dengan API lama.
const (
	cardWidth, cardHeight = 2209, 1200
	qrModule              = 4 // piksel per kotak QR
	maxBackgroundPixels   = 50_000_000
	profileURL            = "https://investalearning.com/profile/"
)

// RenderCard menggambar kartu peserta sebagai PNG: latar yang dipilih peserta dengan QR profilnya di tengah.
func (s *Service) RenderCard(ctx context.Context, uid string) ([]byte, error) {
	card, err := s.Card(ctx, uid)
	if err != nil {
		return nil, err
	}
	if card == nil {
		return nil, ErrNoCard
	}
	background, err := openBackground(s.cardDir, card.Str("image"))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoBackground, err)
	}
	return drawCard(background, card.Str("uid_peserta"))
}

// openBackground membaca gambar dari dir. Kolom image diisi lewat POST home/peserta/background,
// jadi hanya nama file polos yang diterima; "../x" atau "/x" ditolak.
func openBackground(dir, name string) (image.Image, error) {
	if dir == "" {
		return nil, errors.New("CARD_DIR belum diisi")
	}
	if name != filepath.Base(name) || !filepath.IsLocal(name) {
		return nil, errors.New("nama file latar tidak valid")
	}
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// Ukuran diperiksa dulu: file kecil bisa berisi gambar yang menghabiskan memori saat dibuka.
	info, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, err
	}
	if info.Width*info.Height > maxBackgroundPixels {
		return nil, errors.New("gambar latar terlalu besar")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	return img, err
}

func drawCard(background image.Image, uid string) ([]byte, error) {
	qr, err := qrcode.New(profileURL+strings.TrimPrefix(uid, "UID"), qrcode.Highest)
	if err != nil {
		return nil, err
	}
	qr.DisableBorder = true
	code := qr.Image(-qrModule)

	card := image.NewRGBA(image.Rect(0, 0, cardWidth, cardHeight))
	draw.CatmullRom.Scale(card, card.Bounds(), background, cover(background.Bounds()), draw.Src, nil)
	size := code.Bounds().Size()
	center := image.Pt((cardWidth-size.X+1)/2, (cardHeight-size.Y+1)/2)
	draw.Draw(card, code.Bounds().Add(center), code, image.Point{}, draw.Src)

	var out bytes.Buffer
	err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&out, card) // 4x lebih cepat, file sedikit lebih besar
	return out.Bytes(), err
}

// cover mengembalikan bagian tengah b yang rasionya sama dengan kartu; sisanya terpotong.
func cover(b image.Rectangle) image.Rectangle {
	w, h := b.Dx(), b.Dy()
	if w*cardHeight > h*cardWidth {
		w = h * cardWidth / cardHeight
	} else {
		h = w * cardHeight / cardWidth
	}
	corner := b.Min.Add(image.Pt((b.Dx()-w)/2, (b.Dy()-h)/2))
	return image.Rectangle{Min: corner, Max: corner.Add(image.Pt(w, h))}
}
