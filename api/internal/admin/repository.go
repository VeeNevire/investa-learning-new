package admin

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

// MySQLRepository adalah satu-satunya tempat query modul ini.
type MySQLRepository struct {
	db *gorm.DB
}

var _ Repository = (*MySQLRepository)(nil)

func NewMySQLRepository(db *gorm.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) guru(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Model(&model.Guru{})
}

func (r *MySQLRepository) ListGuru(ctx context.Context, username string) ([]row.Row, error) {
	return database.Rows(r.guru(ctx).Where("userg = ?", username))
}

func (r *MySQLRepository) FindGuru(ctx context.Context, idg string) (row.Row, error) {
	guru, err := database.First(r.guru(ctx).Where("idg = ?", idg))
	return guru.Drop("passg"), err
}

func (r *MySQLRepository) PageGuru(ctx context.Context, page int) (row.Page, error) {
	p, err := database.Paginate(r.guru(ctx).Order("idg"), page, 20)
	row.DropAll(p.Data, "passg")
	return p, err
}

func (r *MySQLRepository) MaxKode(ctx context.Context) (int, error) {
	var n int
	err := r.guru(ctx).Where("idg LIKE 'PDG%'").
		Select("COALESCE(MAX(CAST(SUBSTRING(idg, 4) AS UNSIGNED)), 0)").Scan(&n).Error
	return n, err
}

func (r *MySQLRepository) InsertGuru(ctx context.Context, guru Kolom) error {
	_, err := database.Insert(r.guru(ctx), guru)
	return err
}

func (r *MySQLRepository) UpdateGuru(ctx context.Context, idg string, guru Kolom) error {
	return r.guru(ctx).Where("idg = ?", idg).Updates(guru).Error
}

func (r *MySQLRepository) DeleteGuru(ctx context.Context, idg string) error {
	return r.db.WithContext(ctx).Where("idg = ?", idg).Delete(&model.Guru{}).Error
}

func (r *MySQLRepository) ListPesertaBebas(ctx context.Context, idg string, f Filter) ([]row.Row, error) {
	q := r.db.WithContext(ctx).Table("peserta").
		Select("peserta.uid, peserta.nama, peserta.userid, ujian.jenis_ujian_desc AS ujian, kelas.kelas_desc AS kelas, peserta.statusaktif").
		Joins("LEFT JOIN m_jenis_ujian AS ujian ON ujian.jenis_ujian_id = peserta.jenis_ujian").
		Joins("LEFT JOIN m_kelas AS kelas ON kelas.kelas_id = peserta.kelas").
		Where("peserta.statusaktif = 'YES' AND peserta.nama IS NOT NULL").
		Where("NOT EXISTS (SELECT 1 FROM guru_koordinasi AS koor WHERE koor.uid = peserta.uid AND koor.idg = ?)", idg)
	if f.Kelas != "" {
		q = q.Where("peserta.kelas = ?", f.Kelas)
	}
	if f.JenisUjian != "" {
		q = q.Where("peserta.jenis_ujian = ?", f.JenisUjian)
	}
	if f.Institusi != "" {
		q = q.Where("peserta.institusi = ?", f.Institusi)
	}
	if f.Nama != "" {
		q = q.Where("peserta.nama = ?", f.Nama)
	}
	return database.Rows(q.Group("peserta.uid, peserta.nama, ujian.jenis_ujian_desc, kelas.kelas_desc").Order("peserta.nama"))
}

func (r *MySQLRepository) ListPesertaKoor(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("guru_koordinasi AS koor").
		Select("koor.idg, koor.uid, peserta.nama, peserta.userid, ujian.jenis_ujian_desc AS ujian, kelas.kelas_desc AS kelas").
		Joins("LEFT JOIN peserta ON peserta.uid = koor.uid").
		Joins("LEFT JOIN m_jenis_ujian AS ujian ON ujian.jenis_ujian_id = peserta.jenis_ujian").
		Joins("LEFT JOIN m_kelas AS kelas ON kelas.kelas_id = peserta.kelas").
		Where("koor.idg = ?", idg).
		Group("koor.idg, koor.uid, peserta.nama, ujian.jenis_ujian_desc, kelas.kelas_desc"))
}

func (r *MySQLRepository) KoordinasiAda(ctx context.Context, idg, uid string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.GuruKoordinasi{}).Where("uid = ? AND idg = ?", uid, idg).Count(&n).Error
	return n > 0, err
}

func (r *MySQLRepository) InsertKoordinasi(ctx context.Context, idg, uid string) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.GuruKoordinasi{}), Kolom{"idg": idg, "uid": uid})
	return err
}

func (r *MySQLRepository) DeleteKoordinasi(ctx context.Context, idg, uid string) error {
	return r.db.WithContext(ctx).Where("uid = ? AND idg = ?", uid, idg).Delete(&model.GuruKoordinasi{}).Error
}

func (r *MySQLRepository) ListPilihanJenis(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("peserta").Select("jenis_ujian_desc, jenis_ujian").
		Joins("INNER JOIN m_jenis_ujian AS ujian ON ujian.jenis_ujian_id = peserta.jenis_ujian").
		Where("statusaktif = 'YES'").Group("jenis_ujian_desc, jenis_ujian").Order("jenis_ujian"))
}

func (r *MySQLRepository) ListPilihanKelas(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("peserta").Select("kelas_desc, peserta.kelas").
		Joins("INNER JOIN m_kelas AS kelas ON kelas.kelas_id = peserta.kelas").
		Where("statusaktif = 'YES'").Group("kelas_desc, peserta.kelas").Order("peserta.kelas"))
}

func (r *MySQLRepository) ListPilihanInstitusi(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("peserta").Select("institusi").
		Where("statusaktif = 'YES'").Group("institusi").Order("institusi"))
}

func (r *MySQLRepository) ListAnggota(ctx context.Context, idg string, urutNama bool) ([]row.Row, error) {
	q := r.db.WithContext(ctx).Table("guru_koordinasi AS gk").Select("gk.idg, gk.uid, p.nama").
		Joins("INNER JOIN peserta AS p ON p.uid = gk.uid").Where("gk.idg = ?", idg)
	if urutNama {
		q = q.Order("p.nama")
	}
	return database.Rows(q)
}

func (r *MySQLRepository) ListNamaAnggota(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("guru_koordinasi AS koor").Select("koor.idg, koor.uid, peserta.nama").
		Joins("LEFT JOIN peserta ON peserta.uid = koor.uid").Where("koor.idg = ?", idg))
}

func (r *MySQLRepository) ListTopik(ctx context.Context) ([]string, error) {
	topik := []string{}
	err := r.db.WithContext(ctx).Raw(`SELECT SUBSTRING(kd_soal_statis, 1, 3) AS topik FROM soal
		WHERE kd_soal_statis <> '' GROUP BY topik ORDER BY topik`).Scan(&topik).Error
	return topik, err
}

// ListBenar membandingkan jawaban persis, termasuk huruf besar-kecil. Jawaban kosong tidak pernah benar.
func (r *MySQLRepository) ListBenar(ctx context.Context, uid []string) ([]row.Row, error) {
	if len(uid) == 0 {
		return nil, nil
	}
	return database.Rows(r.db.WithContext(ctx).Table("ujian_detail AS ud").
		Select("u.uid, u.noujian, SUBSTRING(s.kd_soal_statis, 1, 3) AS topik, COUNT(*) AS jumlah").
		Joins("INNER JOIN ujian AS u ON u.noujian = ud.noujian").
		Joins("INNER JOIN soal AS s ON s.kd_soal = ud.kd_soal").
		Where("u.uid IN ? AND u.status = 'SELESAI' AND u.ujianke <> 0", uid).
		Where("ud.jawab <> '' AND BINARY ud.jawab = BINARY s.kunci").
		Group("u.uid, u.noujian, BINARY SUBSTRING(s.kd_soal_statis, 1, 3)"))
}

func (r *MySQLRepository) ListUjianSelesai(ctx context.Context, uid []string) ([]row.Row, error) {
	if len(uid) == 0 {
		return nil, nil
	}
	return database.Rows(r.db.WithContext(ctx).Table("ujian AS uji").Select("pel.nm_pelajaran, uji.*").
		Joins("INNER JOIN pelajaran AS pel ON pel.kd_pelajaran = uji.kd_pelajaran").
		Where("uji.uid IN ? AND uji.status = 'SELESAI' AND uji.ujianke <> 0", uid).
		Order("uji.kd_pelajaran, uji.ujianke, uji.noujian"))
}

func (r *MySQLRepository) ListHasilTryout(ctx context.Context, uid []string) ([]row.Row, error) {
	if len(uid) == 0 {
		return nil, nil
	}
	return database.Rows(r.db.WithContext(ctx).Table("ujian").
		Select("pelajaran.nm_pelajaran, ujian.ujianke, hasil.nilai, ujian.uid").
		Joins("LEFT JOIN pelajaran ON pelajaran.kd_pelajaran = ujian.kd_pelajaran").
		Joins("LEFT JOIN ujianhasil AS hasil ON hasil.noujian = ujian.noujian").
		Where("ujian.uid IN ? AND ujian.jenis = 'tryout' AND ujian.status = 'SELESAI'", uid).
		Order("ujian.noujian"))
}

func (r *MySQLRepository) ListVidcon(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("vidcon").
		Select("title, kelas_desc, jenis_ujian_desc, jadwal, vidcon.status, code, namag, userg, "+
			"(SELECT COUNT(*) FROM vidcon_submit AS s WHERE s.id_vidcon = vidcon.id_vidcon) AS total_peserta").
		Joins("INNER JOIN m_kelas ON m_kelas.id = vidcon.id_kelas").
		Joins("INNER JOIN m_jenis_ujian AS ujian ON ujian.jenis_ujian_id = vidcon.jenis_ujian_id").
		Joins("INNER JOIN guru ON guru.idg = vidcon.idg").
		Where("vidcon.idg = ?", idg))
}
