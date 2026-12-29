// Package banksoal: Bank soal, paket soal, pelajaran.
package banksoal

import (
	"context"
	"fmt"
	"time"

	"api-investalearning-go/internal/row"
)

// Tabel adalah tabel paket soal. Nilainya hanya dua konstanta di bawah, sehingga aman dipakai di teks SQL.
type Tabel string

const (
	Latihan Tabel = "soal_latihan"
	Tryout  Tabel = "soal_ujian"
)

// TabelSah mencocokkan nama tabel dari klien dengan daftar yang diizinkan.
func TabelSah(nama string) (Tabel, bool) {
	t := Tabel(nama)
	return t, t == Latihan || t == Tryout
}

// TabelJenis memetakan jenis paket; selain "latihan" dianggap tryout.
func TabelJenis(jenis string) Tabel {
	if jenis == "latihan" {
		return Latihan
	}
	return Tryout
}

// TabelUbah seperti TabelJenis untuk route yang mengubah paket: jenis yang tidak dikenal ditolak,
// supaya paket tryout tidak terhapus karena klien lupa mengirim jenisnya.
func TabelUbah(jenis string) (Tabel, bool) {
	return TabelJenis(jenis), jenis == "latihan" || jenis == "tryout"
}

// kode adalah kolom kunci tabel: kd_soal_latihan atau kd_soal_ujian.
func (t Tabel) kode() string { return "kd_" + string(t) }

// Kolom memetakan nama kolom ke nilainya. Nilai nil berarti NULL.
type Kolom = map[string]any

// Paket menunjuk satu paket soal.
type Paket struct{ Pelajaran, JenisUjian, Kelas any }

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	PagePelajaran(ctx context.Context, page int) (row.Page, error)
	ListPelajaran(ctx context.Context) ([]row.Row, error)
	FindPelajaran(ctx context.Context, kd string) (row.Row, error)
	InsertPelajaran(ctx context.Context, pelajaran Kolom) error
	UpdatePelajaran(ctx context.Context, kd string, pelajaran Kolom) error
	ListJenisUjian(ctx context.Context) ([]row.Row, error)
	FindJenisUjian(ctx context.Context, id string) (row.Row, error)
	ListKelas(ctx context.Context) ([]row.Row, error)
	FindKelas(ctx context.Context, id string) (row.Row, error)

	// MaxPelajaran, MaxSoal, dan MaxPaket mengembalikan angka terbesar di antara kodenya, tanpa huruf depan.
	MaxPelajaran(ctx context.Context) (int, error)
	MaxSoal(ctx context.Context) (int, error)
	MaxPaket(ctx context.Context, t Tabel) (int, error)

	ListMataPelajaran(ctx context.Context) ([]row.Row, error)
	PageSoal(ctx context.Context, page int) (row.Page, error)
	PageSoalStatis(ctx context.Context, statis any, page int) (row.Page, error)
	FindSoal(ctx context.Context, kd string) (row.Row, error)
	InsertSoal(ctx context.Context, soal Kolom) error
	UpdateSoal(ctx context.Context, kd string, soal Kolom) error
	DeleteSoal(ctx context.Context, kd string) error
	// SoalDipakai melaporkan apakah soal ada di paket atau pernah keluar di ujian peserta.
	SoalDipakai(ctx context.Context, kd string) (bool, error)

	RekapPaket(ctx context.Context, t Tabel) ([]row.Row, error)
	PageIsiPaket(ctx context.Context, t Tabel, p Paket, page int) (row.Page, error)
	ListIsiPaket(ctx context.Context, t Tabel, p Paket) ([]row.Row, error)
	// RingkasanSoal dan LengkapSoal mengembalikan soal menurut kodenya.
	RingkasanSoal(ctx context.Context, kd []string) (map[string]row.Row, error)
	LengkapSoal(ctx context.Context, kd []string) (map[string]row.Row, error)
	ListSoalPaket(ctx context.Context, t Tabel, p Paket) ([]row.Row, error)
	ListPilihanPaket(ctx context.Context, t Tabel, p Paket) ([]row.Row, error)
	ListSoalSelain(ctx context.Context, kd []string) ([]row.Row, error)
	AdaDiPaket(ctx context.Context, t Tabel, p Paket, kdSoal string) (bool, error)
	InsertIsiPaket(ctx context.Context, t Tabel, isi Kolom) error
	DeletePaket(ctx context.Context, t Tabel, p Paket) error
	DeleteIsiPaket(ctx context.Context, t Tabel, kode, kdSoal string) error
	// DeleteDariPaket melepas satu soal dari semua paket di tabel itu.
	DeleteDariPaket(ctx context.Context, t Tabel, kdSoal string) (int64, error)
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo}
}

func (s *Service) KodePelajaranBaru(ctx context.Context) (string, error) {
	n, err := s.MaxPelajaran(ctx)
	return fmt.Sprintf("P%03d", n+1), err
}

// TambahSoal memberi kode U + 5 angka. Kolom kd_soal hanya muat 6 huruf.
func (s *Service) TambahSoal(ctx context.Context, soal Kolom) error {
	n, err := s.MaxSoal(ctx)
	if err != nil {
		return err
	}
	soal["kd_soal"], soal["jenis"] = fmt.Sprintf("U%05d", n+1), ""
	if soal["pil_e"] == nil {
		soal["pil_e"] = ""
	}
	return s.InsertSoal(ctx, soal)
}

func kodeSoal(isi []row.Row) []string {
	kd := make([]string, len(isi))
	for i, r := range isi {
		kd[i] = r.Str("kd_soal")
	}
	return kd
}

func tempelSoal(isi []row.Row, soal map[string]row.Row) {
	for _, r := range isi {
		if s := soal[r.Str("kd_soal")]; s != nil {
			r["Soal"] = s
		}
	}
}

// HalamanPaket mengembalikan isi paket per 20 soal, masing-masing dengan ringkasan soalnya.
func (s *Service) HalamanPaket(ctx context.Context, t Tabel, p Paket, page int) (row.Page, error) {
	hal, err := s.PageIsiPaket(ctx, t, p, page)
	if err != nil {
		return hal, err
	}
	soal, err := s.RingkasanSoal(ctx, kodeSoal(hal.Data))
	tempelSoal(hal.Data, soal)
	return hal, err
}

// EksporPaket mengembalikan seluruh isi paket dengan soal lengkap.
func (s *Service) EksporPaket(ctx context.Context, t Tabel, p Paket) ([]row.Row, error) {
	isi, err := s.ListIsiPaket(ctx, t, p)
	if err != nil {
		return nil, err
	}
	soal, err := s.LengkapSoal(ctx, kodeSoal(isi))
	tempelSoal(isi, soal)
	return isi, err
}

// PilihanSoal mengembalikan soal yang belum dan yang sudah ada di paket.
func (s *Service) PilihanSoal(ctx context.Context, t Tabel, p Paket) (belum, sudah []row.Row, err error) {
	if sudah, err = s.ListPilihanPaket(ctx, t, p); err != nil {
		return nil, nil, err
	}
	belum, err = s.ListSoalSelain(ctx, kodeSoal(sudah))
	return belum, sudah, err
}

// TambahKePaket melewati soal yang sudah ada di paket itu.
func (s *Service) TambahKePaket(ctx context.Context, t Tabel, p Paket, kdSoal string, isi Kolom, now time.Time) error {
	ada, err := s.AdaDiPaket(ctx, t, p, kdSoal)
	if err != nil || ada {
		return err
	}
	n, err := s.MaxPaket(ctx, t)
	if err != nil {
		return err
	}
	isi[t.kode()], isi["kd_soal"] = fmt.Sprintf("L%09d", n+1), kdSoal
	isi["kd_pelajaran"], isi["kelas"], isi["jenis_ujian"] = p.Pelajaran, p.Kelas, p.JenisUjian
	isi["datetime_updated"] = now.Format("2006-01-02")
	return s.InsertIsiPaket(ctx, t, isi)
}
