// Package peserta: Data, profil, dan kartu peserta.
package peserta

import (
	"context"
	"errors"
	"os"
	"strings"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

var (
	ErrNoFields     = errors.New("tidak ada kolom yang diubah")
	ErrNoUID        = errors.New("uid peserta kosong")
	ErrNoCard       = errors.New("peserta belum punya kartu")
	ErrNoBackground = errors.New("file latar kartu tidak bisa dibaca")
)

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	List(ctx context.Context, nama string) ([]row.Row, error)
	Find(ctx context.Context, uid string) ([]row.Row, error)
	Active(ctx context.Context, uid string) (row.Row, error)
	Update(ctx context.Context, uid string, fields map[string]any) error
	Delete(ctx context.Context, uid string) error
	ExamTypes(ctx context.Context) ([]row.Row, error)
	Classes(ctx context.Context) ([]row.Row, error)
	Sessions(ctx context.Context, uid string) ([]row.Row, error)
	SessionTotals(ctx context.Context, uid string) (row.Row, error)

	Backgrounds(ctx context.Context) ([]row.Row, error)
	BackgroundsFor(ctx context.Context, uid string) ([]row.Row, error)
	InsertBackground(ctx context.Context, fields map[string]any) error
	Card(ctx context.Context, uid string) (row.Row, error)
	CardOwner(ctx context.Context, uid string) (row.Row, error)
	CardPasswordMatches(ctx context.Context, uid, password string) (bool, error)
	InsertCard(ctx context.Context, fields map[string]any) error
	UpdateCard(ctx context.Context, uid string, fields map[string]any) error

	CV(ctx context.Context, uid string) (row.Row, error)
	InsertCV(ctx context.Context, fields map[string]any) error
	UpdateCV(ctx context.Context, uid string, fields map[string]any) error
	Certificates(ctx context.Context, where map[string]any) ([]row.Row, error)
	InsertCertificate(ctx context.Context, fields map[string]any) (int64, error)
	DeleteCertificates(ctx context.Context, where map[string]any) (int64, error)
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
	cardDir string // folder file latar kartu
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo, cardDir: os.Getenv("CARD_DIR")}
}

// List menganggap nama "0" sebagai tanpa filter, seperti yang dikirim klien lama.
func (s *Service) List(ctx context.Context, nama string) ([]row.Row, error) {
	if nama == "0" {
		nama = ""
	}
	rows, err := s.Repository.List(ctx, nama)
	for _, r := range rows {
		r["tgl_daftar"] = moment.Format(r["tgl_daftar"], "2006-01-2 03:04:05")
	}
	return rows, err
}

// Find menambahkan tahun, bulan, dan hari lahir untuk form edit.
func (s *Service) Find(ctx context.Context, uid string) ([]row.Row, error) {
	rows, err := s.Repository.Find(ctx, uid)
	for _, r := range rows {
		r["tahun"] = moment.Format(r["tgl_lahir"], "2006")
		r["bulan"] = moment.Format(r["tgl_lahir"], "01")
		r["hari"] = moment.Format(r["tgl_lahir"], "2")
	}
	return rows, err
}

// Update membiarkan password lama jika password yang dikirim kosong. API ini tidak pernah mengirim
// password ke klien, jadi form edit tidak bisa mengirim balik yang lama.
func (s *Service) Update(ctx context.Context, uid string, fields map[string]any) error {
	if strings.TrimSpace(uid) == "" {
		return ErrNoUID
	}
	dropEmptyPassword(fields)
	if len(fields) == 0 {
		return ErrNoFields
	}
	return s.Repository.Update(ctx, uid, fields)
}

func dropEmptyPassword(fields map[string]any) {
	if p := fields["password"]; p == nil || p == "" {
		delete(fields, "password")
	}
}

// Sessions menulis jam 12-an tanpa AM/PM seperti API lama. jam24 menambahkan key mulai dengan jam 24.
func (s *Service) Sessions(ctx context.Context, uid string, jam24 bool) ([]row.Row, error) {
	rows, err := s.Repository.Sessions(ctx, uid)
	for _, r := range rows {
		if jam24 {
			r["mulai"] = moment.Format(r["start_time"], "2006-01-02 15:04:05")
		}
		r["start_time"] = moment.Format(r["start_time"], "2-01-2006 03:04:05")
		r["end_time"] = moment.Format(r["end_time"], "2-01-2006 03:04:05")
	}
	return rows, err
}

// Profile mengembalikan nil jika peserta tidak aktif atau tidak punya kartu.
// CV dan sertifikat hanya ikut jika password kartunya benar.
func (s *Service) Profile(ctx context.Context, uid, password string) (map[string]any, error) {
	user, err := s.CardOwner(ctx, uid)
	if err != nil || user == nil {
		return nil, err
	}
	profile := map[string]any{"user": user}
	if password == "" {
		return profile, nil
	}
	if ok, err := s.CardPasswordMatches(ctx, uid, password); err != nil || !ok {
		return profile, err
	}
	if profile["cv"], err = s.CV(ctx, uid); err != nil {
		return nil, err
	}
	profile["sertifikat"], err = s.Certificates(ctx, map[string]any{"uid_peserta": uid})
	return profile, err
}

// SaveCard mengubah kartu peserta, atau membuatnya jika belum ada, lalu mengembalikan kolom yang disimpan.
func (s *Service) SaveCard(ctx context.Context, uid string, fields map[string]any) (map[string]any, error) {
	if uid == "" {
		return nil, ErrNoUID
	}
	dropEmptyPassword(fields)
	card, err := s.Card(ctx, uid)
	if err != nil {
		return nil, err
	}
	if card == nil {
		fields["uid_peserta"] = uid
		return fields, s.InsertCard(ctx, fields)
	}
	if len(fields) == 0 {
		return nil, ErrNoFields
	}
	return fields, s.UpdateCard(ctx, uid, fields)
}

// SaveCV mengganti CV peserta, atau membuatnya jika belum ada.
func (s *Service) SaveCV(ctx context.Context, uid string, fields map[string]any) error {
	if uid == "" {
		return ErrNoUID
	}
	cv, err := s.CV(ctx, uid)
	if err != nil {
		return err
	}
	if cv == nil {
		fields["uid_peserta"] = uid
		return s.InsertCV(ctx, fields)
	}
	if len(fields) == 0 {
		return ErrNoFields
	}
	return s.UpdateCV(ctx, uid, fields)
}
