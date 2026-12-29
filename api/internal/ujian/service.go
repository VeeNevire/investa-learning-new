// Package ujian: Latihan dan tryout, web dan mobile.
package ujian

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

const (
	latihan = "latihan"
	tryout  = "tryout"
	aktif   = "AKTIF"
	selesai = "SELESAI"
)

// ErrNomorDipakai berarti peserta lain lebih dulu mulai dengan nomor ujian yang sama.
var ErrNomorDipakai = errors.New("Nomor ujian sudah dipakai peserta lain, muat ulang halaman ujian")

// ErrUjianSelesai berarti jawaban atau statusnya tidak boleh diubah lagi.
var ErrUjianSelesai = errors.New("Ujian sudah selesai, jawaban tidak bisa diubah")

// Kolom memetakan nama kolom ke nilainya. Nilai nil berarti NULL.
// Paket soal seorang peserta ditandai kolom uid, kd_pelajaran, kelas, jenis_ujian, dan jenis.
type Kolom = map[string]any

// Jawaban adalah jawaban peserta dan kunci soalnya.
type Jawaban struct{ Jawab, Kunci *string }

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	// LastUjian dan FindUjian mengembalikan nil jika tidak ada.
	LastUjian(ctx context.Context, where Kolom) (row.Row, error)
	FindUjian(ctx context.Context, noujian string) (*model.Ujian, error)
	// MaxNomor mengembalikan angka terbesar di antara nomor ujian, tanpa huruf depannya.
	MaxNomor(ctx context.Context) (int, error)
	FindHasil(ctx context.Context, noujian string) (row.Row, error)

	CountSoal(ctx context.Context, paket Kolom) (int64, error)
	// RandomSoal mengembalikan kode semua soal satu paket dengan urutan acak.
	RandomSoal(ctx context.Context, paket Kolom) ([]string, error)
	FindWaktu(ctx context.Context, paket Kolom) (row.Row, error)

	// LockUjian menjalankan fn dalam satu transaksi, bergantian dengan permintaan lain untuk nomor yang sama.
	LockUjian(ctx context.Context, noujian string, fn func(tx Repository) error) error
	InsertUjian(ctx context.Context, ujian Kolom) error
	InsertHasil(ctx context.Context, noujian string, jumlahSoal int64, tanggal any) error
	InsertDetail(ctx context.Context, noujian string, kdSoal []string) error
	CountDetail(ctx context.Context, noujian string) (int64, error)

	// ListSoal mengembalikan semua soal satu ujian. Dengan mulai = true kolomnya lengkap, seperti API lama.
	ListSoal(ctx context.Context, noujian string, mulai bool) ([]row.Row, error)
	// PageSoal seperti ListSoal, satu soal per halaman.
	PageSoal(ctx context.Context, noujian string, mulai bool, page int) (row.Page, error)

	UpdateJawaban(ctx context.Context, noujian, kdSoal string, jawab any) error
	ListJawaban(ctx context.Context, noujian string) ([]Jawaban, error)
	SaveHasil(ctx context.Context, noujian string, status any, benar int) error

	ListVidcon(ctx context.Context, uid any) ([]row.Row, error)
	UpdateVidcon(ctx context.Context, where, kolom Kolom) error
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo}
}

// CekLatihan memberi tahu apakah paket ini sudah pernah diselesaikan (view) atau
// belum (start), dan nomor yang dipakai untuk mengerjakannya.
func (s *Service) CekLatihan(ctx context.Context, paket Kolom) (map[string]any, error) {
	terakhir, err := s.LastUjian(ctx, tambah(paket, Kolom{"status": selesai}))
	if err != nil {
		return nil, err
	}
	out := map[string]any{"status": "start", "dataujian": terakhir, "jumlahBenar": []any{}, "ujianke": 1}
	if terakhir != nil {
		out["ujianke"] = terakhir.Int("ujianke") + 1
		if paket["jenis"] == latihan || paket["jenis"] == tryout {
			out["status"] = "view"
			hasil, err := s.FindHasil(ctx, terakhir.Str("noujian"))
			if err != nil {
				return nil, err
			}
			if hasil != nil {
				hasil["tanggal"], hasil["kd_pelajaran"] = terakhir["tanggal"], terakhir["kd_pelajaran"]
				out["jumlahBenar"] = hasil
			}
		}
	}
	if out["noujian"], err = s.nomor(ctx, tambah(paket, Kolom{"status": aktif})); err != nil {
		return nil, err
	}
	if out["jumlahSoal"], err = s.CountSoal(ctx, paket); err != nil {
		return nil, err
	}
	out["waktu"], err = s.FindWaktu(ctx, paket)
	return out, err
}

// CekLatihanMobile berbeda dari versi web: tryout baru menjadi view pada percobaan ketiga, ujianke
// adalah percobaan terakhir, dan ujian yang belum selesai hanya dilanjutkan pada hari yang sama.
func (s *Service) CekLatihanMobile(ctx context.Context, paket Kolom, now time.Time) (map[string]any, error) {
	terakhir, err := s.LastUjian(ctx, paket)
	if err != nil {
		return nil, err
	}
	pernahSelesai, err := s.LastUjian(ctx, tambah(paket, Kolom{"status": selesai}))
	if err != nil {
		return nil, err
	}
	ujianke := 1
	if pernahSelesai != nil {
		if ujianke = terakhir.Int("ujianke"); ujianke > 3 {
			ujianke--
		}
	}
	out := map[string]any{"status": "start", "dataujian": terakhir, "jumlahBenar": []any{}, "ujianke": ujianke}

	if (paket["jenis"] == latihan && pernahSelesai != nil) || (paket["jenis"] == tryout && ujianke >= 3) {
		out["status"], out["noujian"], out["jumlahSoal"] = "view", terakhir["noujian"], 0
		if out["jumlahBenar"], err = s.FindHasil(ctx, terakhir.Str("noujian")); err != nil {
			return nil, err
		}
	} else {
		if paket["jenis"] == tryout && terakhir.Str("status") == selesai {
			hasil, err := s.FindHasil(ctx, terakhir.Str("noujian"))
			if err != nil {
				return nil, err
			}
			if hasil != nil {
				hasil["tanggal"] = terakhir["tanggal"]
				out["jumlahBenar"] = hasil
			}
		}
		hariIni := Kolom{"status": aktif, "tanggal": now.Format(time.DateOnly)}
		if out["noujian"], err = s.nomor(ctx, tambah(paket, hariIni)); err != nil {
			return nil, err
		}
		if out["jumlahSoal"], err = s.CountSoal(ctx, paket); err != nil {
			return nil, err
		}
	}
	out["waktu"], err = s.FindWaktu(ctx, paket)
	return out, err
}

// nomor mengembalikan nomor ujian yang masih berjalan, atau nomor baru jika tidak ada.
// Nomor baru belum disimpan; Mulai yang memastikan tidak dipakai dua peserta.
//
// API lama selalu menambah angka 0 di depan. Sejak nomor ke-10000 hasilnya (U010000) lebih kecil
// daripada U09999 menurut urutan teks, sehingga semua peserta diberi nomor yang sama.
func (s *Service) nomor(ctx context.Context, berjalan Kolom) (string, error) {
	u, err := s.LastUjian(ctx, berjalan)
	if err != nil || u != nil {
		return u.Str("noujian"), err
	}
	n, err := s.MaxNomor(ctx)
	return fmt.Sprintf("U%05d", n+1), err
}

// Mulai menyimpan ujian, daftar soal, dan baris hasilnya. Memanggilnya lagi untuk ujian yang sama
// hanya melengkapi bagian yang belum tersimpan. Nomor milik peserta lain ditolak tanpa diubah.
func (s *Service) Mulai(ctx context.Context, noujian string, ujian Kolom) error {
	return s.LockUjian(ctx, noujian, func(tx Repository) error {
		lama, err := tx.FindUjian(ctx, noujian)
		if err != nil {
			return err
		}
		if lama == nil {
			err = tx.InsertUjian(ctx, tambah(ujian, Kolom{"noujian": noujian}))
		} else if uid, dikirim := ujian["uid"]; dikirim && !milik(lama, uid) {
			err = ErrNomorDipakai
		}
		if err != nil {
			return err
		}

		jumlah, err := tx.CountDetail(ctx, noujian)
		if err != nil {
			return err
		}
		if jumlah == 0 {
			soal, err := tx.RandomSoal(ctx, ujian)
			if err != nil {
				return err
			}
			if err := tx.InsertDetail(ctx, noujian, soal); err != nil {
				return err
			}
			jumlah = int64(len(soal))
		}
		hasil, err := tx.FindHasil(ctx, noujian)
		if err != nil || hasil != nil {
			return err
		}
		return tx.InsertHasil(ctx, noujian, jumlah, ujian["tanggal"])
	})
}

func milik(u *model.Ujian, uid any) bool {
	if u.UID == nil || uid == nil {
		return u.UID == nil && uid == nil
	}
	return strings.EqualFold(*u.UID, fmt.Sprint(uid)) // seperti "=" di database
}

// SoalUjian mengembalikan soal satu ujian, tanpa kunci selama tryout berjalan.
func (s *Service) SoalUjian(ctx context.Context, noujian string, mulai bool) ([]row.Row, error) {
	rows, err := s.ListSoal(ctx, noujian, mulai)
	if err != nil {
		return nil, err
	}
	return rows, s.sembunyikanKunci(ctx, noujian, rows)
}

// HalamanSoal seperti SoalUjian, satu soal per halaman.
func (s *Service) HalamanSoal(ctx context.Context, noujian string, mulai bool, page int) (row.Page, error) {
	p, err := s.PageSoal(ctx, noujian, mulai, page)
	if err != nil {
		return p, err
	}
	return p, s.sembunyikanKunci(ctx, noujian, p.Data)
}

// sembunyikanKunci mengosongkan kunci dan solusi, kecuali untuk latihan dan ujian yang sudah selesai.
// Jenis dan status dibaca dari database, bukan dari klien. Key-nya tetap ada karena klien PHP
// gagal membaca key yang hilang.
func (s *Service) sembunyikanKunci(ctx context.Context, noujian string, soal []row.Row) error {
	u, err := s.FindUjian(ctx, noujian)
	if err != nil {
		return err
	}
	if u != nil && (u.Jenis == latihan || u.Status == selesai) {
		return nil
	}
	for _, r := range soal {
		r["kunci"], r["solusi"] = nil, nil
	}
	return nil
}

// SimpanJawaban menolak jawaban untuk ujian yang sudah selesai.
func (s *Service) SimpanJawaban(ctx context.Context, noujian, kdSoal string, jawab any) error {
	return s.LockUjian(ctx, noujian, func(tx Repository) error {
		u, err := tx.FindUjian(ctx, noujian)
		if err != nil {
			return err
		}
		if u != nil && u.Status == selesai {
			return ErrUjianSelesai
		}
		return tx.UpdateJawaban(ctx, noujian, kdSoal, jawab)
	})
}

// HitungHasil menyimpan status ujian dan jumlah jawaban yang benar. Menyelesaikan ujian yang sudah
// selesai tidak mengubah apa pun, dan ujian itu tidak bisa dibuka lagi.
func (s *Service) HitungHasil(ctx context.Context, noujian string, status any) error {
	return s.LockUjian(ctx, noujian, func(tx Repository) error {
		u, err := tx.FindUjian(ctx, noujian)
		if err != nil {
			return err
		}
		if u != nil && u.Status == selesai {
			if strings.EqualFold(fmt.Sprint(status), selesai) {
				return nil
			}
			return ErrUjianSelesai
		}
		jawaban, err := tx.ListJawaban(ctx, noujian)
		if err != nil {
			return err
		}
		benar := 0
		for _, j := range jawaban {
			if j.Jawab != nil && j.Kunci != nil && *j.Jawab != "" && *j.Jawab == *j.Kunci {
				benar++
			}
		}
		return tx.SaveHasil(ctx, noujian, status, benar)
	})
}

// JadwalVidcon mengembalikan undangan video conference seorang peserta.
func (s *Service) JadwalVidcon(ctx context.Context, uid any) ([]row.Row, error) {
	rows, err := s.ListVidcon(ctx, uid)
	for _, r := range rows {
		r["jadwal"] = moment.Format(r["jadwal"], moment.LLLL)
	}
	return rows, err
}

func tambah(dasar, lain Kolom) Kolom {
	out := maps.Clone(dasar)
	maps.Copy(out, lain)
	return out
}
