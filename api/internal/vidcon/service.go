// Package vidcon: Jadwal vidcon dan live video.
package vidcon

import (
	"context"
	"fmt"
	"time"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

// FilterVideo menyaring daftar video; Status dan Cari kosong berarti semua.
type FilterVideo struct {
	Status, Cari string
	Page, Limit  int
}

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	// ListJadwal mengembalikan satu baris per peserta; jadwal tanpa peserta tidak ikut.
	ListJadwal(ctx context.Context) ([]row.Row, error)
	ListGuru(ctx context.Context) ([]row.Row, error) // tanpa passg
	ListKelas(ctx context.Context) ([]row.Row, error)
	ListJenisUjian(ctx context.Context) ([]row.Row, error)
	FindVidcon(ctx context.Context, id string) (row.Row, error)
	InsertVidcon(ctx context.Context, values map[string]any) (int64, error)
	UpdateVidcon(ctx context.Context, id int, values map[string]any) error
	// DeleteVidcon juga menghapus daftar pesertanya.
	DeleteVidcon(ctx context.Context, id int) error

	// ListPeserta dan ListBukanPeserta tidak menyertakan password dan verification.
	ListPeserta(ctx context.Context, idVidcon string) ([]row.Row, error)
	ListBukanPeserta(ctx context.Context, idVidcon string) ([]row.Row, error)
	InsertPeserta(ctx context.Context, idVidcon int, uid string) (int64, error)
	DeletePeserta(ctx context.Context, idVidcon int, uid string) error

	ListVideo(ctx context.Context, f FilterVideo) ([]row.Row, error)
	FindLive(ctx context.Context, now time.Time) (row.Row, error)
	ListTerjadwal(ctx context.Context, now time.Time) ([]row.Row, error)
	PageSelesai(ctx context.Context, f FilterVideo, now time.Time) (row.Page, error)
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo}
}

func (s *Service) ListJadwal(ctx context.Context) ([]row.Row, error) {
	rows, err := s.Repository.ListJadwal(ctx)
	for _, r := range rows {
		r["jadwal"] = moment.Format(r["jadwal"], moment.LLLL)
	}
	return rows, err
}

// EditVidcon memberi jam 12-an tanpa AM/PM, sama dengan API lama: jadwal sore terbaca pagi di form.
func (s *Service) EditVidcon(ctx context.Context, id string) (row.Row, error) {
	r, err := s.FindVidcon(ctx, id)
	if r != nil {
		r["jadwal"] = moment.Format(r["jadwal"], "2006-01-02T03:04")
	}
	return r, err
}

// Live mengembalikan video yang sedang tayang, atau nil. Link-nya hanya ID video.
func (s *Service) Live(ctx context.Context, now time.Time) (row.Row, error) {
	r, err := s.FindLive(ctx, now)
	if r != nil {
		tulisWaktu(r)
		link := r.Str("link")
		r["link"] = link[min(len("https://youtu.be/"), len(link)):]
	}
	return r, err
}

func (s *Service) Terjadwal(ctx context.Context, now time.Time) ([]row.Row, error) {
	rows, err := s.ListTerjadwal(ctx, now)
	tulisWaktu(rows...)
	return rows, err
}

func (s *Service) Selesai(ctx context.Context, f FilterVideo, now time.Time) (row.Page, error) {
	p, err := s.PageSelesai(ctx, f, now)
	tulisWaktu(p.Data...)
	return p, err
}

func tulisWaktu(rows ...row.Row) {
	for _, r := range rows {
		r["start"], r["finish"] = waktuVideo(r["start"]), waktuVideo(r["finish"])
	}
}

// waktuVideo menulis bulan/tanggal/tahun jam:menit:detik tanpa nol di depan. NULL menjadi
// 1 Januari 1970, seperti new Date(null) di API lama.
func waktuVideo(v any) string {
	t := time.Unix(0, 0)
	if w, ok := v.(row.Time); ok {
		t = time.Time(w)
	}
	t = t.In(time.Local)
	return t.Format("1/2/2006 ") + jam(t)
}

// jam menulis jam:menit:detik tanpa nol di depan; layout Go "15" selalu dua angka.
func jam(t time.Time) string {
	return fmt.Sprintf("%d:%d:%d", t.Hour(), t.Minute(), t.Second())
}
