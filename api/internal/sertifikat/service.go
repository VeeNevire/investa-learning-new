// Package sertifikat: Sertifikat, logo, tanda tangan, background.
package sertifikat

import (
	"context"
	"time"

	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	ListSertifikat(ctx context.Context) ([]row.Row, error)
	ListSertifikatPeserta(ctx context.Context, uid string) ([]row.Row, error)
	FindSertifikat(ctx context.Context, where map[string]any) (row.Row, error)
	InsertSertifikat(ctx context.Context, rows []model.Sertifikat) error
	UpdateSertifikat(ctx context.Context, id int, values map[string]any) error
	HasProfessionalDoc(ctx context.Context, doc map[string]any) (bool, error)
	InsertProfessionalDoc(ctx context.Context, doc map[string]any) error

	ListKoordinator(ctx context.Context) ([]row.Row, error)
	ListPesertaKoordinator(ctx context.Context, idg string, templateID int) ([]row.Row, error)
	UIDTanpaSertifikat(ctx context.Context, idg string, templateID int) ([]string, error)
	ListPeserta(ctx context.Context) ([]row.Row, error)
	ListTryoutSelesai(ctx context.Context) ([]row.Row, error)

	ListTemplate(ctx context.Context) ([]row.Row, error)
	FindTemplate(ctx context.Context, id int) (row.Row, error)
	FindTemplateDetail(ctx context.Context, id int) (row.Row, error)
	TakeTemplate(ctx context.Context, id int) (model.TemplateSertifikat, error)
	InsertTemplate(ctx context.Context, values map[string]any) (int64, error)
	UpdateTemplate(ctx context.Context, id int, values map[string]any) error

	ListSertifikat2(ctx context.Context) ([]row.Row, error)
	ListSertifikat2Peserta(ctx context.Context) ([]row.Row, error)
	FindSertifikat2(ctx context.Context, id int) (row.Row, error)
	TakeSertifikat2(ctx context.Context, id int) (model.Sertifikat2, error)
	InsertSertifikat2(ctx context.Context, values map[string]any) error
	UpdateSertifikat2(ctx context.Context, id int, values map[string]any) error

	// Logo dan tanda tangan disimpan di dua tabel kembar: logo dan logo2, tanda_tangan dan
	// tanda_tangan2. Insert dan Update mengubah keduanya, Find membaca tabel pertama.
	ListLogo(ctx context.Context) ([]row.Row, error)
	ListLogo2(ctx context.Context) ([]row.Row, error)
	FindLogo(ctx context.Context, id int) (row.Row, error)
	InsertLogo(ctx context.Context, values map[string]any) error
	UpdateLogo(ctx context.Context, id int, values map[string]any) error

	ListTtd(ctx context.Context) ([]row.Row, error)
	ListTtd2(ctx context.Context) ([]row.Row, error)
	FindTtd(ctx context.Context, id int) (row.Row, error)
	InsertTtd(ctx context.Context, values map[string]any) error
	UpdateTtd(ctx context.Context, id int, values map[string]any) error

	ListBackground(ctx context.Context) ([]row.Row, error)
	FindBackground(ctx context.Context, id int) (row.Row, error)
	InsertBackground(ctx context.Context, values map[string]any) error
	UpdateBackground(ctx context.Context, id int, values map[string]any) error
}

// Nilai kolom status di semua tabel modul ini. Menghapus berarti menonaktifkan.
const (
	nonaktif = 0
	aktif    = 1
)

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo}
}

// CreateSertifikat membuat sertifikat dari template untuk semua peserta seorang koordinator.
// Peserta yang sudah punya sertifikat dari template itu, dan belum dihapus, dilewati.
func (s *Service) CreateSertifikat(ctx context.Context, idg string, templateID, sertifikat2ID int) error {
	template, err := s.TakeTemplate(ctx, templateID)
	if err != nil {
		return err
	}
	sertifikat2, err := s.TakeSertifikat2(ctx, sertifikat2ID)
	if err != nil {
		return err
	}
	uids, err := s.UIDTanpaSertifikat(ctx, idg, template.ID)
	if err != nil || len(uids) == 0 {
		return err
	}
	now := time.Now()
	rows := make([]model.Sertifikat, len(uids))
	for i, uid := range uids {
		rows[i] = model.Sertifikat{
			UIDPeserta: uid,
			Template:   &template.ID,
			Judul:      template.Judul,
			Pengajar:   template.Pengajar,
			IDTtd1:     template.Ttd1,
			IDTtd2:     template.Ttd2,
			Logo1:      template.Logo1,
			Logo2:      template.Logo2,
			Background: template.Background,
			Sertif2:    sertifikat2.ID,
			CreatedAt:  now,
			Status:     aktif,
		}
	}
	return s.InsertSertifikat(ctx, rows)
}

// UpdateSertifikat juga mengaktifkan kembali sertifikat yang sudah dihapus, seperti di API lama.
func (s *Service) UpdateSertifikat(ctx context.Context, id int, values map[string]any) error {
	values["updated_at"] = time.Now()
	values["status"] = aktif
	return s.Repository.UpdateSertifikat(ctx, id, values)
}

func (s *Service) DeleteSertifikat(ctx context.Context, id int) error {
	return s.Repository.UpdateSertifikat(ctx, id, map[string]any{"deleted_at": time.Now(), "status": nonaktif})
}

// AddProfessionalDoc menyalin sertifikat ke dokumen profesional pesertanya, paling banyak sekali.
// Sertifikat yang tidak ditemukan diabaikan.
func (s *Service) AddProfessionalDoc(ctx context.Context, where map[string]any) error {
	sertifikat, err := s.FindSertifikat(ctx, where)
	if err != nil || sertifikat == nil {
		return err
	}
	doc := map[string]any{
		"uid_peserta": sertifikat["uid_peserta"],
		"judul":       sertifikat["judul"],
		"sertifikat":  sertifikat["id"],
	}
	exists, err := s.HasProfessionalDoc(ctx, doc)
	if err != nil || exists {
		return err
	}
	doc["acara"] = "Investalearning"
	return s.InsertProfessionalDoc(ctx, doc)
}

// SaveTemplate mengubah template, atau membuat yang baru jika id 0 dan mengembalikan id barunya.
func (s *Service) SaveTemplate(ctx context.Context, id int, values map[string]any) (int64, error) {
	if id == 0 {
		return s.InsertTemplate(ctx, values)
	}
	return 0, s.UpdateTemplate(ctx, id, values)
}

func (s *Service) InsertSertifikat2(ctx context.Context, values map[string]any) error {
	values["status"] = aktif
	return s.Repository.InsertSertifikat2(ctx, values)
}

func (s *Service) DeleteSertifikat2(ctx context.Context, id int) error {
	return s.UpdateSertifikat2(ctx, id, map[string]any{"deleted_at": time.Now(), "status": nonaktif})
}

func (s *Service) InsertLogo(ctx context.Context, values map[string]any) error {
	values["status"] = aktif
	return s.Repository.InsertLogo(ctx, values)
}

func (s *Service) DeleteLogo(ctx context.Context, id int) error {
	return s.UpdateLogo(ctx, id, map[string]any{"status": nonaktif})
}

func (s *Service) InsertTtd(ctx context.Context, values map[string]any) error {
	values["status"] = aktif
	return s.Repository.InsertTtd(ctx, values)
}

func (s *Service) DeleteTtd(ctx context.Context, id int) error {
	return s.UpdateTtd(ctx, id, map[string]any{"status": nonaktif})
}

func (s *Service) InsertBackground(ctx context.Context, values map[string]any) error {
	values["status"] = aktif
	return s.Repository.InsertBackground(ctx, values)
}

func (s *Service) DeleteBackground(ctx context.Context, id int) error {
	return s.UpdateBackground(ctx, id, map[string]any{"status": nonaktif})
}
