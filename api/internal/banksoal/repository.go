package banksoal

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

const (
	soalLengkap = "kd_soal, kd_soal_statis, soal, kunci, pil_a, pil_b, pil_c, pil_d, pil_e, solusi, keterangan"
	// Potongan soal tanpa tanda kutip, untuk ditampilkan di daftar pilihan.
	soalBersih = `CONCAT(LEFT(REPLACE(REPLACE(REPLACE(REPLACE(soal.soal, '''', ''), '"', ''), '&#39;', ''), '&quot;', ''), 70), '...') AS soal_len`
	// Pilihan paket latihan di API lama tidak membuang kutip tunggal.
	soalBersihLatihan = `CONCAT(LEFT(REPLACE(REPLACE(soal.soal, '"', ''), '&quot;', ''), 70), '...') AS soal_len`
)

// MySQLRepository adalah satu-satunya tempat query modul ini.
type MySQLRepository struct {
	db *gorm.DB
}

var _ Repository = (*MySQLRepository)(nil)

func NewMySQLRepository(db *gorm.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) dari(ctx context.Context, m any) *gorm.DB {
	return r.db.WithContext(ctx).Model(m)
}

func (r *MySQLRepository) PagePelajaran(ctx context.Context, page int) (row.Page, error) {
	return database.Paginate(r.dari(ctx, &model.Pelajaran{}).Order("kd_pelajaran DESC"), page, 20)
}

func (r *MySQLRepository) ListPelajaran(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.dari(ctx, &model.Pelajaran{}).Order("nm_pelajaran"))
}

func (r *MySQLRepository) FindPelajaran(ctx context.Context, kd string) (row.Row, error) {
	return database.First(r.dari(ctx, &model.Pelajaran{}).Where("kd_pelajaran = ?", kd))
}

func (r *MySQLRepository) InsertPelajaran(ctx context.Context, pelajaran Kolom) error {
	_, err := database.Insert(r.dari(ctx, &model.Pelajaran{}), pelajaran)
	return err
}

func (r *MySQLRepository) UpdatePelajaran(ctx context.Context, kd string, pelajaran Kolom) error {
	return r.dari(ctx, &model.Pelajaran{}).Where("kd_pelajaran = ?", kd).Updates(pelajaran).Error
}

func (r *MySQLRepository) ListJenisUjian(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.dari(ctx, &model.MJenisUjian{}).Order("jenis_ujian_id"))
}

func (r *MySQLRepository) FindJenisUjian(ctx context.Context, id string) (row.Row, error) {
	return database.First(r.dari(ctx, &model.MJenisUjian{}).Where("jenis_ujian_id = ?", id))
}

func (r *MySQLRepository) ListKelas(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.dari(ctx, &model.MKelas{}).Order("kelas_id"))
}

func (r *MySQLRepository) FindKelas(ctx context.Context, id string) (row.Row, error) {
	return database.First(r.dari(ctx, &model.MKelas{}).Where("kelas_id = ?", id))
}

// maxKode membaca angka terbesar sesudah huruf depan. kolom selalu dari kode, bukan dari klien.
func maxKode(q *gorm.DB, kolom string) (int, error) {
	var n int
	err := q.Select("COALESCE(MAX(CAST(SUBSTRING(" + kolom + ", 2) AS UNSIGNED)), 0)").Scan(&n).Error
	return n, err
}

func (r *MySQLRepository) MaxPelajaran(ctx context.Context) (int, error) {
	return maxKode(r.dari(ctx, &model.Pelajaran{}).Where("kd_pelajaran LIKE 'P%'"), "kd_pelajaran")
}

func (r *MySQLRepository) MaxSoal(ctx context.Context) (int, error) {
	return maxKode(r.dari(ctx, &model.Soal{}).Where("kd_soal LIKE 'U%'"), "kd_soal")
}

func (r *MySQLRepository) MaxPaket(ctx context.Context, t Tabel) (int, error) {
	return maxKode(r.db.WithContext(ctx).Table(string(t)), t.kode())
}

func (r *MySQLRepository) ListMataPelajaran(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).
		Raw("SELECT LEFT(kd_soal_statis, 3) AS kd_soal_statis FROM soal GROUP BY LEFT(kd_soal_statis, 3)"))
}

func (r *MySQLRepository) PageSoal(ctx context.Context, page int) (row.Page, error) {
	return database.Paginate(r.dari(ctx, &model.Soal{}).Select(soalLengkap), page, 35)
}

func (r *MySQLRepository) PageSoalStatis(ctx context.Context, statis any, page int) (row.Page, error) {
	return database.Paginate(r.dari(ctx, &model.Soal{}).Where("LEFT(soal.kd_soal_statis, 3) = ?", statis), page, 35)
}

func (r *MySQLRepository) FindSoal(ctx context.Context, kd string) (row.Row, error) {
	return database.First(r.dari(ctx, &model.Soal{}).Where("kd_soal = ?", kd))
}

func (r *MySQLRepository) InsertSoal(ctx context.Context, soal Kolom) error {
	_, err := database.Insert(r.dari(ctx, &model.Soal{}), soal)
	return err
}

func (r *MySQLRepository) UpdateSoal(ctx context.Context, kd string, soal Kolom) error {
	return r.dari(ctx, &model.Soal{}).Where("kd_soal = ?", kd).Updates(soal).Error
}

func (r *MySQLRepository) DeleteSoal(ctx context.Context, kd string) error {
	return r.db.WithContext(ctx).Where("kd_soal = ?", kd).Delete(&model.Soal{}).Error
}

func (r *MySQLRepository) SoalDipakai(ctx context.Context, kd string) (dipakai bool, err error) {
	err = r.db.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM soal_latihan WHERE kd_soal = ?)
		OR EXISTS (SELECT 1 FROM soal_ujian WHERE kd_soal = ?)
		OR EXISTS (SELECT 1 FROM ujian_detail WHERE kd_soal = ?)`, kd, kd, kd).Scan(&dipakai).Error
	return dipakai, err
}

func (r *MySQLRepository) RekapPaket(ctx context.Context, t Tabel) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table(string(t) + " AS t1").
		Select("t1.waktu, t1.kelas, t1.jenis_ujian, t1.kd_pelajaran, t2.jenis_ujian_desc, t3.kelas_desc, t4.nm_pelajaran, COUNT(t1.kelas) AS jml").
		Joins("LEFT JOIN m_jenis_ujian AS t2 ON t1.jenis_ujian = t2.jenis_ujian_id").
		Joins("LEFT JOIN m_kelas AS t3 ON t1.kelas = t3.kelas_id").
		Joins("LEFT JOIN pelajaran AS t4 ON t1.kd_pelajaran = t4.kd_pelajaran").
		Group("t1.waktu, t1.kelas, t1.jenis_ujian, t1.kd_pelajaran, t2.jenis_ujian_desc, t3.kelas_desc, t4.nm_pelajaran").
		Order("t1.kd_pelajaran"))
}

// paket memilih baris satu paket soal.
func (r *MySQLRepository) paket(ctx context.Context, t Tabel, p Paket) *gorm.DB {
	return r.db.WithContext(ctx).Table(string(t)).
		Where("kd_pelajaran = ? AND jenis_ujian = ? AND kelas = ?", p.Pelajaran, p.JenisUjian, p.Kelas)
}

func (r *MySQLRepository) isiPaket(ctx context.Context, t Tabel, p Paket) *gorm.DB {
	return r.paket(ctx, t, p).Select(t.kode() + ", kd_soal, kd_pelajaran, no_urut, waktu").Order("no_urut")
}

func (r *MySQLRepository) PageIsiPaket(ctx context.Context, t Tabel, p Paket, page int) (row.Page, error) {
	return database.Paginate(r.isiPaket(ctx, t, p), page, 20)
}

func (r *MySQLRepository) ListIsiPaket(ctx context.Context, t Tabel, p Paket) ([]row.Row, error) {
	return database.Rows(r.isiPaket(ctx, t, p))
}

func (r *MySQLRepository) soalMenurutKode(ctx context.Context, kd []string, kolom string) (map[string]row.Row, error) {
	out := map[string]row.Row{}
	if len(kd) == 0 {
		return out, nil
	}
	rows, err := database.Rows(r.dari(ctx, &model.Soal{}).Select(kolom).Where("kd_soal IN ?", kd))
	for _, s := range rows {
		out[s.Str("kd_soal")] = s
	}
	return out, err
}

func (r *MySQLRepository) RingkasanSoal(ctx context.Context, kd []string) (map[string]row.Row, error) {
	soal, err := r.soalMenurutKode(ctx, kd, "kd_soal, kunci, kd_soal_statis, CONCAT(LEFT(soal.soal, 70), '...') AS soal_len")
	for _, s := range soal {
		s.Drop("kd_soal")
	}
	return soal, err
}

func (r *MySQLRepository) LengkapSoal(ctx context.Context, kd []string) (map[string]row.Row, error) {
	return r.soalMenurutKode(ctx, kd, soalLengkap)
}

// gabung memilih soal satu paket beserta isi soalnya.
func (r *MySQLRepository) gabung(ctx context.Context, t Tabel, p Paket) *gorm.DB {
	return r.db.WithContext(ctx).Table(string(t)+" AS t").Joins("INNER JOIN soal ON soal.kd_soal = t.kd_soal").
		Where("t.kd_pelajaran = ? AND t.jenis_ujian = ? AND t.kelas = ?", p.Pelajaran, p.JenisUjian, p.Kelas)
}

func (r *MySQLRepository) ListSoalPaket(ctx context.Context, t Tabel, p Paket) ([]row.Row, error) {
	return database.Rows(r.gabung(ctx, t, p).
		Select("t.jenis_ujian, t.kelas, t." + t.kode() + ", t.kd_soal, t.kd_pelajaran, t.no_urut, " +
			"CONCAT(LEFT(soal.soal, 70), '...') AS soal_len, t.waktu, soal.kunci, soal.kd_soal_statis").
		Order("soal.kd_soal_statis, t.no_urut"))
}

func (r *MySQLRepository) ListPilihanPaket(ctx context.Context, t Tabel, p Paket) ([]row.Row, error) {
	teks := soalBersih
	if t == Latihan {
		teks = soalBersihLatihan
	}
	return database.Rows(r.gabung(ctx, t, p).
		Select("t.kd_soal, soal.kd_soal_statis, t.kd_pelajaran, " + teks + ", t.waktu").Order("t." + t.kode()))
}

func (r *MySQLRepository) ListSoalSelain(ctx context.Context, kd []string) ([]row.Row, error) {
	q := r.db.WithContext(ctx).Table("soal").
		Select("soal.kd_soal, soal.kd_soal_statis, soal.kd_pelajaran, " + soalBersih).Order("soal.kd_soal_statis")
	if len(kd) > 0 {
		q = q.Where("soal.kd_soal NOT IN ?", kd)
	}
	return database.Rows(q)
}

func (r *MySQLRepository) AdaDiPaket(ctx context.Context, t Tabel, p Paket, kdSoal string) (bool, error) {
	var n int64
	err := r.paket(ctx, t, p).Where("kd_soal = ?", kdSoal).Count(&n).Error
	return n > 0, err
}

func (r *MySQLRepository) InsertIsiPaket(ctx context.Context, t Tabel, isi Kolom) error {
	_, err := database.Insert(r.db.WithContext(ctx).Table(string(t)), isi)
	return err
}

func (r *MySQLRepository) DeletePaket(ctx context.Context, t Tabel, p Paket) error {
	return r.paket(ctx, t, p).Delete(nil).Error
}

func (r *MySQLRepository) DeleteIsiPaket(ctx context.Context, t Tabel, kode, kdSoal string) error {
	return r.db.WithContext(ctx).Table(string(t)).Where("kd_soal = ? AND "+t.kode()+" = ?", kdSoal, kode).Delete(nil).Error
}

func (r *MySQLRepository) DeleteDariPaket(ctx context.Context, t Tabel, kdSoal string) (int64, error) {
	res := r.db.WithContext(ctx).Table(string(t)).Where("kd_soal = ?", kdSoal).Delete(nil)
	return res.RowsAffected, res.Error
}
