package sertifikat

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

const kolomSertifikat = `sertifikat.id, sertifikat.uid_peserta, sertifikat.pengajar, sertifikat.judul,
	sertifikat.qr_code, sertifikat.status, peserta.userid, peserta.nama,
	tanda_tangan.nama_ttd AS nama_ttd1, tanda_tangan.ttd AS ttd1,
	tanda_tangan2.nama_ttd AS nama_ttd2, tanda_tangan2.ttd AS ttd2,
	logo.logo AS logo1, logo2.logo AS logo2`

// sertifikatLengkap menggabungkan sertifikat aktif dengan peserta, tanda tangan, dan logonya.
func (r *MySQLRepository) sertifikatLengkap(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Model(&model.Sertifikat{}).
		Joins("JOIN peserta ON peserta.uid = sertifikat.uid_peserta").
		Joins("JOIN tanda_tangan ON tanda_tangan.id = sertifikat.id_ttd_1").
		Joins("JOIN tanda_tangan2 ON tanda_tangan2.id = sertifikat.id_ttd_2").
		Joins("JOIN logo ON logo.id = sertifikat.logo1").
		Joins("JOIN logo2 ON logo2.id = sertifikat.logo2").
		Where("sertifikat.status = ?", aktif).
		Order("sertifikat.id")
}

func (r *MySQLRepository) ListSertifikat(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.sertifikatLengkap(ctx).
		Select(kolomSertifikat + ", sertifikat2.sertif").
		Joins("LEFT JOIN sertifikat2 ON sertifikat2.id = sertifikat.sertif2"))
}

func (r *MySQLRepository) ListSertifikatPeserta(ctx context.Context, uid string) ([]row.Row, error) {
	return database.Rows(r.sertifikatLengkap(ctx).
		Select(kolomSertifikat+`, sertifikat.id_ttd_1, sertifikat.id_ttd_2, sertifikat.sertif2,
			docs.id AS docs`).
		Joins("LEFT JOIN peserta_sertifikat AS docs ON docs.sertifikat = sertifikat.id").
		Where("sertifikat.uid_peserta = ?", uid))
}

func (r *MySQLRepository) FindSertifikat(ctx context.Context, where map[string]any) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(&model.Sertifikat{}).Where(where))
}

func (r *MySQLRepository) InsertSertifikat(ctx context.Context, rows []model.Sertifikat) error {
	return r.db.WithContext(ctx).Create(&rows).Error
}

func (r *MySQLRepository) UpdateSertifikat(ctx context.Context, id int, values map[string]any) error {
	return r.update(ctx, &model.Sertifikat{}, id, values)
}

func (r *MySQLRepository) HasProfessionalDoc(ctx context.Context, doc map[string]any) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.PesertaSertifikat{}).Where(doc).Count(&n).Error
	return n > 0, err
}

func (r *MySQLRepository) InsertProfessionalDoc(ctx context.Context, doc map[string]any) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.PesertaSertifikat{}), doc)
	return err
}

func (r *MySQLRepository) ListKoordinator(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Guru{}).
		Select("idg AS id, namag AS nama").
		Where("access = 'Koordinator' AND statusaktif = 'YES'"))
}

// ListPesertaKoordinator menyertakan id sertifikat tiap peserta jika templateID diisi.
func (r *MySQLRepository) ListPesertaKoordinator(ctx context.Context, idg string, templateID int) ([]row.Row, error) {
	db := r.db.WithContext(ctx)
	q := db.Table("guru_koordinasi AS koordinator").
		Select("peserta.uid, peserta.nama").
		Joins("JOIN peserta ON peserta.uid = koordinator.uid").
		Where("koordinator.idg = ? AND peserta.statusaktif = 'YES'", idg).
		Order("koordinator.uid")
	if templateID != 0 {
		milik := db.Model(&model.Sertifikat{}).
			Select("uid_peserta, MIN(id) AS id").
			Where("template = ? AND deleted_at IS NULL", templateID).
			Group("uid_peserta")
		q = q.Select("peserta.uid, peserta.nama, milik.id AS sertifikat").
			Joins("LEFT JOIN (?) AS milik ON milik.uid_peserta = peserta.uid", milik)
	}
	return database.Rows(q)
}

// UIDTanpaSertifikat mengembalikan peserta seorang koordinator yang belum punya sertifikat dari template itu.
func (r *MySQLRepository) UIDTanpaSertifikat(ctx context.Context, idg string, templateID int) ([]string, error) {
	db := r.db.WithContext(ctx)
	punya := db.Model(&model.Sertifikat{}).Select("1").
		Where("uid_peserta = guru_koordinasi.uid AND template = ? AND deleted_at IS NULL", templateID)
	var uids []string
	err := db.Model(&model.GuruKoordinasi{}).
		Where("idg = ? AND uid IS NOT NULL AND NOT EXISTS (?)", idg, punya).
		Distinct().Pluck("uid", &uids).Error
	return uids, err
}

func (r *MySQLRepository) ListPeserta(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Peserta{}).
		Select("uid, userid, nama, statusaktif").
		Where("statusaktif = 'YES'"))
}

func (r *MySQLRepository) ListTryoutSelesai(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Ujian{}).
		Select(`ujian.noujian, ujian.uid, ujian.ujianke, ujian.status, ujian.kd_pelajaran, ujian.kelas,
			ujian.jenis_ujian, ujian.jenis, peserta.userid, pelajaran.nm_pelajaran`).
		Joins("JOIN peserta ON peserta.uid = ujian.uid").
		Joins("JOIN pelajaran ON pelajaran.kd_pelajaran = ujian.kd_pelajaran").
		Where("ujian.status = 'SELESAI' AND ujian.jenis = 'tryout'").
		Order("ujian.noujian"))
}
