package laporan

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

// MySQLRepository adalah satu-satunya tempat query modul ini.
//
// API lama tidak menentukan urutan untuk baris yang nilai urutnya sama, sehingga yang keluar
// adalah urutan baca tabel ujian. Di sini urutan itu ditulis sebagai kunci urut terakhir.
type MySQLRepository struct {
	db *gorm.DB
}

var _ Repository = (*MySQLRepository)(nil)

func NewMySQLRepository(db *gorm.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

const kolomHasil = `t1.noujian, t1.tanggal, t2.nama, t1.kd_pelajaran, t3.nm_pelajaran, t4.jumlah_soal, t4.nilai,
	t1.kelas, t1.jenis_ujian, t1.tanggal AS tgl_ambil, t1.ujianke, w.waktu`

// Lama ujian (w) diambil dari soal pertama pada pelajaran, kelas, dan jenis ujian yang sama.
const gabungHasil = `LEFT JOIN peserta t2 ON t2.uid = t1.uid
	LEFT JOIN pelajaran t3 ON t3.kd_pelajaran = t1.kd_pelajaran
	LEFT JOIN ujianhasil t4 ON t4.noujian = t1.noujian
	LEFT JOIN (
		SELECT s.kd_pelajaran, s.kelas, s.jenis_ujian, s.waktu
		FROM soal_ujian s
		JOIN (SELECT MIN(kd_soal_ujian) AS kd FROM soal_ujian GROUP BY kd_pelajaran, kelas, jenis_ujian) f ON f.kd = s.kd_soal_ujian
	) w ON w.kd_pelajaran = t1.kd_pelajaran AND w.kelas = t1.kelas AND w.jenis_ujian = t1.jenis_ujian`

func (r *MySQLRepository) hasilPeserta(ctx context.Context, uid string) *gorm.DB {
	return r.db.WithContext(ctx).Table("ujian AS t1").Select(kolomHasil).Joins(gabungHasil).
		Where("t1.jenis = 'tryout' AND t1.uid = ?", uid).
		Order("t1.kd_pelajaran, t1.noujian, t4.no")
}

func (r *MySQLRepository) HasilUjian(ctx context.Context, uid string) ([]row.Row, error) {
	return database.Rows(r.hasilPeserta(ctx, uid))
}

func (r *MySQLRepository) HasilUjianMobile(ctx context.Context, uid string, page int) ([]row.Row, error) {
	return database.Rows(r.hasilPeserta(ctx, uid).Offset(5 * (max(page, 1) - 1)).Limit(5))
}

func (r *MySQLRepository) HasilUjianKoor(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("guru_koordinasi AS guru").Select(kolomHasil).
		Joins("JOIN ujian t1 ON t1.uid = guru.uid").Joins(gabungHasil).
		Where("guru.idg = ? AND t1.jenis = 'tryout' AND t1.status = 'SELESAI'", idg).
		Order("t2.nama, t1.ujianke, t1.noujian, t4.no"))
}

func (r *MySQLRepository) NamaGuru(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Guru{}).Select("namag").Where("idg = ?", idg))
}

func (r *MySQLRepository) Peserta(ctx context.Context, uid string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("peserta AS t2").
		Select("t1.nilai_lulus, t2.jenis_ujian, t2.kelas, t2.nama, t2.uid").
		Joins("LEFT JOIN m_jenis_ujian t1 ON t1.jenis_ujian_id = t2.jenis_ujian").
		Where("t2.uid = ?", uid))
}

func (r *MySQLRepository) TryoutPeserta(ctx context.Context, uid string, jenisUjian, kelas any) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("ujian AS t1").
		Select("t1.noujian, t1.tanggal, t1.kd_pelajaran, t2.nama, t3.nm_pelajaran, t2.uid").
		Joins("LEFT JOIN peserta t2 ON t2.uid = t1.uid").
		Joins("LEFT JOIN pelajaran t3 ON t3.kd_pelajaran = t1.kd_pelajaran").
		Where("t1.jenis = 'tryout' AND t1.uid = ? AND t1.jenis_ujian = ? AND t1.kelas = ?", uid, jenisUjian, kelas).
		Order("t1.kd_pelajaran, t1.noujian"))
}

// jawabanBetul menghitung jawaban yang sama persis dengan kunci, dari tabel ujian_detail d dan soal s.
const jawabanBetul = "SUM(IF(d.jawab <> '' AND CAST(d.jawab AS BINARY) = CAST(s.kunci AS BINARY), 1, 0))"

// NilaiTopik menghitung soal dan jawaban betul per topik (tiga huruf pertama kode soal) di semua
// tryout peserta, urut nomor ujian. Jawaban dibandingkan persis; yang kosong tidak pernah betul.
func (r *MySQLRepository) NilaiTopik(ctx context.Context, uid string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT u.noujian, u.kd_pelajaran, LEFT(s.kd_soal_statis, 3) AS kd_soal_statis, COUNT(*) AS jumlahSoal,
			`+jawabanBetul+` AS betul
		FROM ujian u
		JOIN ujian_detail d ON d.noujian = u.noujian
		LEFT JOIN soal s ON s.kd_soal = d.kd_soal
		WHERE u.jenis = 'tryout' AND u.uid = ?
		GROUP BY u.noujian, LEFT(s.kd_soal_statis, 3)
		ORDER BY u.noujian, MIN(d.id)`, uid))
}

func (r *MySQLRepository) SiswaAnalis(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT p.nama, guru.uid, u.uid IS NOT NULL AS hasil
		FROM guru_koordinasi guru
		LEFT JOIN peserta p ON p.uid = guru.uid
		LEFT JOIN (SELECT DISTINCT uid FROM ujian WHERE jenis = 'tryout' AND status = 'SELESAI') u ON u.uid = guru.uid
		WHERE guru.idg = ?
		ORDER BY guru.uid`, idg))
}

func (r *MySQLRepository) KoorPeserta(ctx context.Context, uid string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(&model.GuruKoordinasi{}).Select("idg").Where("uid = ?", uid).Order("idg"))
}

// PesertaKoor adalah peserta pertama seorang koordinator, atau nil jika ia tidak punya peserta.
func (r *MySQLRepository) PesertaKoor(ctx context.Context, idg string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("guru_koordinasi AS koor").
		Select("koor.uid, peserta.jenis_ujian, peserta.kelas").
		Joins("LEFT JOIN peserta ON peserta.uid = koor.uid").
		Where("koor.idg = ?", idg).Order("koor.uid"))
}

// RingkasanKoor menjumlahkan ujian yang selesai, waktu akses, dan kehadiran vidcon tiap peserta seorang koordinator.
func (r *MySQLRepository) RingkasanKoor(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT p.uid, p.userid, p.nama,
			COALESCE(u.tryout, 0) AS tryout, COALESCE(u.latihan, 0) AS latihan, COALESCE(u.nilai_tryout, 0) AS nilai_tryout,
			COALESCE(u.pelajaran_selesai, 0) AS pelajaran_selesai, COALESCE(s.pelajaran_tersedia, 0) AS pelajaran_tersedia,
			COALESCE(w.jam, 0) AS jam, COALESCE(w.menit, 0) AS menit, COALESCE(w.detik, 0) AS detik,
			COALESCE(w.sesi, 0) AS sesi, COALESCE(v.vidcon, 0) AS vidcon
		FROM guru_koordinasi koor
		JOIN peserta p ON p.uid = koor.uid
		LEFT JOIN (
			SELECT ujian.uid, SUM(jenis = 'tryout') AS tryout, SUM(jenis = 'latihan') AS latihan,
				SUM(IF(jenis = 'tryout', h.nilai, 0)) AS nilai_tryout,
				COUNT(DISTINCT IF(jenis = 'tryout', kd_pelajaran, NULL)) AS pelajaran_selesai
			FROM ujian
			LEFT JOIN (SELECT noujian, SUM(nilai) AS nilai FROM ujianhasil GROUP BY noujian) h ON h.noujian = ujian.noujian
			WHERE status = 'SELESAI'
			GROUP BY ujian.uid
		) u ON u.uid = p.uid
		LEFT JOIN (
			SELECT jenis_ujian, kelas, COUNT(DISTINCT nm_pelajaran) AS pelajaran_tersedia
			FROM soal_ujian
			JOIN pelajaran ON pelajaran.kd_pelajaran = soal_ujian.kd_pelajaran
			WHERE status_pelajaran = 1
			GROUP BY jenis_ujian, kelas
		) s ON s.jenis_ujian = p.jenis_ujian AND s.kelas = p.kelas
		LEFT JOIN (
			SELECT uid, SUM(jam) AS jam, SUM(menit) AS menit, SUM(detik) AS detik, COUNT(*) AS sesi
			FROM waktu
			WHERE jam IS NOT NULL AND menit IS NOT NULL AND detik IS NOT NULL
			GROUP BY uid
		) w ON w.uid = p.uid
		LEFT JOIN (
			SELECT submit.uid, COUNT(*) AS vidcon
			FROM vidcon_submit submit
			JOIN vidcon ON vidcon.id_vidcon = submit.id_vidcon
			WHERE masuk IS NOT NULL AND idg = ?
			GROUP BY submit.uid
		) v ON v.uid = p.uid
		WHERE koor.idg = ?
		ORDER BY koor.uid`, idg, idg))
}

func (r *MySQLRepository) PelajaranTersedia(ctx context.Context, jenisUjian, kelas any) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("soal_ujian AS t1").Select("t1.kd_pelajaran, t2.nm_pelajaran").
		Joins("JOIN pelajaran t2 ON t2.kd_pelajaran = t1.kd_pelajaran").
		Where("t1.jenis_ujian = ? AND t1.kelas = ? AND t2.status_pelajaran = 1", jenisUjian, kelas).
		Group("t1.kd_pelajaran, t2.nm_pelajaran").Order("MIN(t1.kd_soal_ujian)"))
}

// TryoutKoor berisi tryout selesai untuk satu pelajaran dari semua peserta seorang koordinator.
func (r *MySQLRepository) TryoutKoor(ctx context.Context, idg, kdPelajaran string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("guru_koordinasi AS koor").
		Select("koor.idg, koor.uid, peserta.nama, pelajaran.nm_pelajaran, ujian.ujianke, hasil.nilai, ujian.noujian").
		Joins("JOIN peserta ON peserta.uid = koor.uid").
		Joins("JOIN ujian ON ujian.uid = peserta.uid").
		Joins("JOIN pelajaran ON pelajaran.kd_pelajaran = ujian.kd_pelajaran").
		Joins("LEFT JOIN ujianhasil hasil ON hasil.noujian = ujian.noujian").
		Where("koor.idg = ? AND ujian.kd_pelajaran = ? AND ujian.jenis = 'tryout' AND ujian.status = 'SELESAI'", idg, kdPelajaran).
		Group("ujian.noujian, hasil.no").Order("ujian.noujian, hasil.no"))
}

func (r *MySQLRepository) Pelajaran(ctx context.Context, kdPelajaran string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(&model.Pelajaran{}).Select("nm_pelajaran").Where("kd_pelajaran = ?", kdPelajaran))
}

func (r *MySQLRepository) PelajaranSelesai(ctx context.Context, uid, jenis string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Ujian{}).
		Select("ujian.kd_pelajaran, pelajaran.nm_pelajaran").
		Joins("LEFT JOIN pelajaran ON pelajaran.kd_pelajaran = ujian.kd_pelajaran").
		Where("uid = ? AND status = 'SELESAI' AND jenis = ?", uid, jenis).
		Group("ujian.kd_pelajaran").Order("ujian.kd_pelajaran"))
}

// SoalPerTopik menghitung soal dan jawaban betul tiap topik di tiap ujian peserta untuk satu pelajaran.
func (r *MySQLRepository) SoalPerTopik(ctx context.Context, uid, jenis, kdPelajaran string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT u.noujian, u.uid, u.ujianke, u.tanggal, u.status, u.kd_pelajaran, u.kelas, u.jenis_ujian, u.jenis,
			LEFT(s.kd_soal_statis, 3) AS topik, COUNT(*) AS jumlah, `+jawabanBetul+` AS betul
		FROM ujian u
		JOIN ujianhasil hasil ON hasil.noujian = u.noujian
		JOIN ujian_detail d ON d.noujian = u.noujian
		JOIN soal s ON s.kd_soal = d.kd_soal
		WHERE u.uid = ? AND u.status = 'SELESAI' AND u.jenis = ? AND u.kd_pelajaran = ?
		GROUP BY u.noujian, LEFT(s.kd_soal_statis, 3)
		ORDER BY u.ujianke, MIN(hasil.no), MIN(d.id)`, uid, jenis, kdPelajaran))
}

func (r *MySQLRepository) NilaiUjian(ctx context.Context, uid, jenis string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT u.ujianke, p.nm_pelajaran, COALESCE(h.nilai, 0) AS nilai, COALESCE(j.nilai_lulus, 0) AS nilai_lulus
		FROM ujian u
		LEFT JOIN pelajaran p ON p.kd_pelajaran = u.kd_pelajaran
		LEFT JOIN m_jenis_ujian j ON j.jenis_ujian_id = u.jenis_ujian
		LEFT JOIN (SELECT noujian, MIN(no) AS no FROM ujianhasil GROUP BY noujian) pertama ON pertama.noujian = u.noujian
		LEFT JOIN ujianhasil h ON h.no = pertama.no
		WHERE u.uid = ? AND u.jenis = ?
		ORDER BY u.kd_pelajaran, u.noujian`, uid, jenis))
}

const gabungTryout = `LEFT JOIN peserta t2 ON t2.uid = t1.uid
	LEFT JOIN ujianhasil t3 ON t3.noujian = t1.noujian
	LEFT JOIN pelajaran t4 ON t4.kd_pelajaran = t1.kd_pelajaran
	LEFT JOIN m_jenis_ujian t5 ON t5.jenis_ujian_id = t1.jenis_ujian
	LEFT JOIN m_kelas t6 ON t6.kelas_id = t1.kelas`

func (r *MySQLRepository) DaftarTryout(ctx context.Context, page int, f Saring) (row.Page, error) {
	q := r.db.WithContext(ctx).Table("ujian AS t1").
		Select("t1.noujian, t1.status, t2.uid, t2.nama, t4.nm_pelajaran, t5.jenis_ujian_desc, t6.kelas_desc, t5.nilai_lulus").
		Joins(gabungTryout).Where("t1.jenis = 'tryout'")
	if f.Kata != "" {
		k := "%" + polos.Replace(f.Kata) + "%"
		q = q.Where("(t1.noujian LIKE ? OR t1.uid LIKE ? OR t2.nama LIKE ? OR t4.nm_pelajaran LIKE ?)", k, k, k, k)
	}
	if f.JenisUjian != "" {
		q = q.Where("t1.jenis_ujian = ?", f.JenisUjian)
	}
	if f.Kelas != "" {
		q = q.Where("t1.kelas = ?", f.Kelas)
	}
	kunci, turun := strings.CutPrefix(f.Urut, "-")
	if kolom, ok := urutTryout[kunci]; ok {
		if turun {
			kolom += " DESC"
		}
		q = q.Order(kolom)
	}
	return database.Paginate(q.Order("t1.noujian DESC"), page, 30)
}

// urutTryout adalah pilihan urut dari klien beserta kolom SQL-nya.
var urutTryout = map[string]string{
	"noujian":   "t1.noujian",
	"uid":       "t1.uid",
	"nama":      "t2.nama",
	"pelajaran": "t4.nm_pelajaran",
	"jenis":     "t5.jenis_ujian_desc",
	"kelas":     "t6.kelas_desc",
	// ponytail: menghitung ulang semua jawaban, sekitar 6 detik untuk 1 juta baris. ujianhasil.nilai
	// tidak dipakai karena sering berbeda dari nilai yang tampil. Simpan nilai per ujian jika terlalu lambat.
	"nilai": `(SELECT COALESCE(` + jawabanBetul + `, 0) FROM ujian_detail d
		LEFT JOIN soal s ON s.kd_soal = d.kd_soal WHERE d.noujian = t1.noujian)`,
}

// polos membuat % dan _ dari klien dicari apa adanya di LIKE.
var polos = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *MySQLRepository) Tryout(ctx context.Context, noujian string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("ujian AS t1").
		Select(`t1.noujian, t2.uid, t2.nama, t4.nm_pelajaran, t5.jenis_ujian_desc, t6.kelas_desc, t5.nilai_lulus,
			t3.jumbenar, t3.jumlah_soal, t3.nilai`).
		Joins(gabungTryout).Where("t1.jenis = 'tryout' AND t1.noujian = ?", noujian).Order("t3.no"))
}

func (r *MySQLRepository) Jawaban(ctx context.Context, noujian []string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.UjianDetail{}).
		Select("ujian_detail.noujian, ujian_detail.kd_soal, ujian_detail.jawab, soal.kunci").
		Joins("LEFT JOIN soal ON soal.kd_soal = ujian_detail.kd_soal").
		Where("ujian_detail.noujian IN ?", noujian).Order("ujian_detail.id"))
}

// SoalTerjawab berisi soal lengkap dari ujian yang sudah selesai beserta jawaban peserta.
func (r *MySQLRepository) SoalTerjawab(ctx context.Context, noujian string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT soal.*, ujian.noujian, (
			SELECT x.jawab FROM ujian_detail x
			WHERE x.noujian = d.noujian AND x.kd_soal = d.kd_soal ORDER BY x.id LIMIT 1
		) AS jawaban
		FROM ujian
		JOIN ujian_detail d ON d.noujian = ujian.noujian
		JOIN soal ON soal.kd_soal = d.kd_soal
		WHERE ujian.status = 'SELESAI' AND ujian.noujian = ?
		ORDER BY d.no, d.id`, noujian))
}

func (r *MySQLRepository) PelajaranKoor(ctx context.Context, idg string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("ujian AS t1").
		Select("t1.kd_pelajaran, t1.kelas, t1.jenis_ujian, t5.nm_pelajaran").
		Joins("LEFT JOIN pelajaran t5 ON t5.kd_pelajaran = t1.kd_pelajaran").
		Where("t1.jenis = 'tryout' AND t1.uid IN (SELECT uid FROM guru_koordinasi WHERE idg = ?)", idg).
		Group("t1.kd_pelajaran, t1.kelas, t1.jenis_ujian, t5.nm_pelajaran").
		Order("t5.nm_pelajaran, MIN(t1.noujian)"))
}

func (r *MySQLRepository) SoalTryout(ctx context.Context, p Paket) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.SoalUjian{}).
		Select(`soal_ujian.kd_soal_ujian, soal_ujian.kd_soal, soal_ujian.kd_pelajaran, soal_ujian.no_urut,
			soal.soal AS soal_len, soal_ujian.waktu, soal.kunci, soal.kd_soal_statis`).
		Joins("JOIN soal ON soal.kd_soal = soal_ujian.kd_soal").
		Where("soal_ujian.kd_pelajaran = ? AND soal_ujian.jenis_ujian = ? AND soal_ujian.kelas = ?", p.KdPelajaran, p.JenisUjian, p.Kelas).
		Order("soal.kd_soal_statis, soal_ujian.no_urut, soal_ujian.kd_soal_ujian"))
}

func (r *MySQLRepository) JumlahTryout(ctx context.Context, p Paket) (n int64, err error) {
	err = r.tryoutKe(ctx, p).Count(&n).Error
	return n, err
}

// JumlahBerjalan menghitung tryout paket itu yang belum selesai.
func (r *MySQLRepository) JumlahBerjalan(ctx context.Context, p Paket) (n int64, err error) {
	err = r.tryoutKe(ctx, p).Where("ujian.status <> 'SELESAI'").Count(&n).Error
	return n, err
}

// JawabanPerSoal menghitung, untuk tiap soal: berapa ujian memuatnya, berapa barisnya, dan berapa jawaban benar.
func (r *MySQLRepository) JawabanPerSoal(ctx context.Context, p Paket) ([]row.Row, error) {
	return database.Rows(r.tryoutKe(ctx, p).
		Select("d.kd_soal, COUNT(DISTINCT d.noujian) AS ujian, COUNT(*) AS baris, SUM(IF(d.jawab = soal.kunci, 1, 0)) AS benar").
		Joins("JOIN ujian_detail d ON d.noujian = ujian.noujian").
		Joins("LEFT JOIN soal ON soal.kd_soal = d.kd_soal").
		Group("d.kd_soal"))
}

func (r *MySQLRepository) tryoutKe(ctx context.Context, p Paket) *gorm.DB {
	return r.db.WithContext(ctx).Model(&model.Ujian{}).
		Where("ujian.jenis = 'tryout' AND ujian.kd_pelajaran = ? AND ujian.jenis_ujian = ? AND ujian.kelas = ? AND ujian.ujianke = ?",
			p.KdPelajaran, p.JenisUjian, p.Kelas, p.Ke)
}

// Kategori adalah kategori berita yang masuk statistik; 5-14 dan 22 berisi halaman tetap.
func (r *MySQLRepository) Kategori(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.TCategory{}).
		Where("category_id NOT BETWEEN 5 AND 14 AND category_id <> 22").Order("category_id"))
}

func (r *MySQLRepository) TotalAkses(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Berita{}).
		Select("category_id, SUM(total_akses) AS jumlah").Group("category_id"))
}

func (r *MySQLRepository) JumlahAkses(ctx context.Context, masa Masa) ([]row.Row, error) {
	return database.Rows(r.akses(ctx, masa).Select("b.category_id, COUNT(*) AS jumlah").Group("b.category_id"))
}

func (r *MySQLRepository) JumlahPengunjung(ctx context.Context, masa Masa) ([]row.Row, error) {
	unik := r.akses(ctx, masa).Select("DISTINCT b.category_id, a.ip_address")
	return database.Rows(r.db.WithContext(ctx).Table("(?) AS x", unik).Select("category_id, COUNT(*) AS jumlah").Group("category_id"))
}

// akses menggabungkan setiap akses dengan kategorinya. Satu berita bisa tersimpan lebih dari sekali,
// jadi pasangan berita dan kategorinya dibuat unik dulu.
func (r *MySQLRepository) akses(ctx context.Context, masa Masa) *gorm.DB {
	q := r.db.WithContext(ctx).Table("berita_akses AS a").
		Joins("JOIN (SELECT DISTINCT id_berita, category_id FROM berita) b ON b.id_berita = a.id_berita")
	if masa != (Masa{}) {
		q = q.Where("a.created_at >= ? AND a.created_at < ?", masa.Mulai, masa.Sebelum)
	}
	return q
}

// Pengunjung berisi akses pertama tiap alamat IP di satu kategori dan jumlah aksesnya.
func (r *MySQLRepository) Pengunjung(ctx context.Context, kategori string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT a.id, a.id_berita, a.ip_address, a.created_at, x.visit
		FROM (
			SELECT MIN(id) AS id, COUNT(*) AS visit
			FROM berita_akses
			WHERE ip_address <> '0.0.0.0' AND id_berita IN (SELECT id_berita FROM berita WHERE category_id = ?)
			GROUP BY ip_address
		) x
		JOIN berita_akses a ON a.id = x.id
		ORDER BY x.visit DESC, a.id`, kategori))
}
