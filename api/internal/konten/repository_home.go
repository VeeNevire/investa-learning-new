package konten

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) FindPeserta(ctx context.Context, uid string) (row.Row, error) {
	p, err := database.First(r.from(ctx, "peserta AS t1").
		Select("t1.*, t2.kelas_desc").
		Joins("LEFT JOIN m_kelas AS t2 ON t1.kelas = t2.kelas_id").
		Where("t1.uid = ?", uid))
	return p.Drop("password", "verification"), err
}

// ListPelajaranBersoal mengembalikan pelajaran aktif yang punya soal di tabelSoal (soal_latihan atau soal_ujian).
func (r *MySQLRepository) ListPelajaranBersoal(ctx context.Context, tabelSoal string, jenisUjian int, kelas string) ([]row.Row, error) {
	return database.Rows(r.from(ctx, tabelSoal+" AS t1").
		Select("t1.kd_pelajaran, t2.nm_pelajaran").
		Joins("LEFT JOIN pelajaran AS t2 ON t1.kd_pelajaran = t2.kd_pelajaran").
		Where("t1.jenis_ujian = ? AND t1.kelas = ? AND t2.status_pelajaran = 1", jenisUjian, kelas).
		Group("t1.kd_pelajaran, t2.nm_pelajaran"))
}

// ListUjianSelesai mencari ujian pada satu tanggal. Kolomnya DATETIME: ujian sejak akhir 2022 disimpan
// bersama jamnya, sehingga perbandingan "=" di API lama tidak pernah cocok.
func (r *MySQLRepository) ListUjianSelesai(ctx context.Context, uid, tanggal string) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "ujian").
		Select("kd_pelajaran, MAX(ujianke) AS ujianke").
		Where("uid = ? AND tanggal >= ? AND tanggal < DATE_ADD(?, INTERVAL 1 DAY) AND status = 'SELESAI'", uid, tanggal, tanggal).
		Group("kd_pelajaran"))
}

func (r *MySQLRepository) IsUsernameTaken(ctx context.Context, username string) (bool, error) {
	var ada bool
	err := r.db.WithContext(ctx).Raw(`SELECT EXISTS(SELECT 1 FROM langganan_berita WHERE username = ?)
		OR EXISTS(SELECT 1 FROM peserta WHERE userid = ?)
		OR EXISTS(SELECT 1 FROM guru WHERE userg = ?)`, username, username, username).Scan(&ada).Error
	return ada, err
}

// berita memulai query berita beserta nama kategori, subkategori, dan sektornya.
func (r *MySQLRepository) berita(ctx context.Context) *gorm.DB {
	return r.from(ctx, "berita AS t1").
		Select("t1.*, t2.category_desc, t4.sektor, t3.sub_category").
		Joins("LEFT JOIN t_category AS t2 ON t2.category_id = t1.category_id").
		Joins("LEFT JOIN t_sub_category AS t3 ON t3.id_sub = t1.id_sub").
		Joins("LEFT JOIN t_sektor AS t4 ON t4.id_sektor = t1.id_sektor")
}

const beritaTerbit = "t1.status = 'Approved' AND t1.status_aktif = 'Aktif'"

func (r *MySQLRepository) ListBerita(ctx context.Context, kategori int, kecuali []int64, offset, limit int) ([]row.Row, error) {
	q := r.berita(ctx).Where(beritaTerbit).Where("t1.category_id = ?", kategori)
	if len(kecuali) > 0 {
		q = q.Where("t1.id_berita NOT IN ?", kecuali)
	}
	return database.Rows(q.Order("t1.tanggal_manual DESC, t1.id_berita DESC").Offset(offset).Limit(limit))
}

func (r *MySQLRepository) SearchBerita(ctx context.Context, f FilterInfo, offset, limit int) ([]row.Row, error) {
	q := r.berita(ctx).Where(beritaTerbit).
		Where("t1.category_id NOT IN ?", []int{kategoriBursa, kategoriEmiten, kategoriSuara, kategoriKolom})
	switch f.Jenis {
	case "category":
		q = q.Where("t1.category_id = ?", f.ID)
	case "sub_category":
		q = q.Where("t1.id_sub = ?", f.ID)
	case "sektor":
		q = q.Where("t1.id_sektor = ?", f.ID)
	}
	if f.Cari != "" {
		q = q.Where("(t1.judul LIKE ? OR t1.lengkap LIKE ?)", "%"+f.Cari+"%", "%"+f.Cari+"%")
	}
	if f.Tanggal != "" && f.Tanggal != "0" {
		q = q.Where("t1.tanggal_manual = ?", f.Tanggal)
	}
	return database.Rows(q.Order("t1.id_berita DESC").Offset(offset).Limit(limit))
}

func (r *MySQLRepository) ListBeritaUtama(ctx context.Context, limit int) ([]row.Row, error) {
	return database.Rows(r.berita(ctx).Where(beritaTerbit).
		Where("t1.category_id IN ?", []int{kategoriLokal, kategoriGlobal}).
		Order("t1.id_berita DESC").Limit(limit))
}

func (r *MySQLRepository) ListIDBeritaUtama(ctx context.Context, limit int) (ids []int64, err error) {
	err = r.from(ctx, "berita AS t1").Where(beritaTerbit).
		Where("t1.category_id IN ?", []int{kategoriLokal, kategoriGlobal}).
		Order("t1.id_berita DESC").Limit(limit).Pluck("t1.id_berita", &ids).Error
	return ids, err
}

func (r *MySQLRepository) ListTanggalBerita(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "berita AS t1").Select("t1.tanggal_manual").
		Where(beritaTerbit).Group("t1.tanggal_manual"))
}

func (r *MySQLRepository) ListSuaraInvestor(ctx context.Context, limit int) ([]row.Row, error) {
	return database.Rows(r.tulisan(ctx, kategoriSuara, limit).
		Joins("LEFT JOIN langganan_berita AS penulis ON penulis.id_langganan = t1.created_by").
		Where("t1.id_investor IS NOT NULL"))
}

func (r *MySQLRepository) ListKolomEditor(ctx context.Context, limit int) ([]row.Row, error) {
	return database.Rows(r.tulisan(ctx, kategoriKolom, limit).
		Joins("LEFT JOIN user_editor AS penulis ON penulis.id_editor = t1.created_by").
		Where("t1.status_aktif = 'Aktif'"))
}

// tulisan memulai query berita yang ditampilkan bersama nama penulisnya. Pemanggil menambahkan join "penulis".
func (r *MySQLRepository) tulisan(ctx context.Context, kategori, limit int) *gorm.DB {
	return r.from(ctx, "berita AS t1").
		Select("t1.*, alias.nama_alias, penulis.nama").
		Joins("LEFT JOIN berita_alias AS alias ON alias.id_berita = t1.id_berita").
		Where("t1.status = 'Approved' AND t1.category_id = ?", kategori).
		Order("t1.id_berita DESC").Limit(limit)
}

func (r *MySQLRepository) ListNewsTicker(ctx context.Context, tanggal string) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "berita").Select("id_berita, judul, tanggal").
		Where("status_aktif = 'Aktif' AND tanggal = ?", tanggal))
}

func (r *MySQLRepository) ListGlossary(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "berita").Select("lengkap").
		Where("id_berita IN ?", []int{31, 32, 33, 34, 36}).Order("id_berita"))
}

func (r *MySQLRepository) ListRingkasanDagang(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "ringkasan_dagang").
		Where("kategori IN ?", []string{"saham", "komoditas", "currency"}).Order("id_dagang"))
}

// FindBeritaLengkap mengembalikan berita dengan alias, pengaturan komentar, dan nama penulisnya.
func (r *MySQLRepository) FindBeritaLengkap(ctx context.Context, id string) (row.Row, error) {
	return database.First(r.from(ctx, "berita AS t1").
		Select("t1.*, alias.nama_alias, komentar.status AS komentar, COALESCE(investor.nama, editor.nama) AS nama").
		Joins("LEFT JOIN berita_alias AS alias ON alias.id_berita = t1.id_berita").
		Joins("LEFT JOIN berita_komentar AS komentar ON komentar.id_berita = t1.id_berita").
		Joins("LEFT JOIN langganan_berita AS investor ON t1.category_id = ? AND investor.id_langganan = t1.created_by", kategoriSuara).
		Joins("LEFT JOIN user_editor AS editor ON t1.category_id <> ? AND editor.id_editor = t1.created_by", kategoriSuara).
		Where("t1.id_berita = ?", id))
}

// RecordAkses mencatat satu kunjungan dan menaikkan hitungan di beritanya.
func (r *MySQLRepository) RecordAkses(ctx context.Context, akses map[string]any) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := database.Insert(tx.Table("berita_akses"), akses); err != nil {
			return err
		}
		return tx.Table("berita").Where("id_berita = ?", akses["id_berita"]).
			Update("total_akses", gorm.Expr("COALESCE(total_akses, 0) + 1")).Error
	})
}
