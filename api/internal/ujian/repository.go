package ujian

import (
	"context"
	"errors"
	"fmt"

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

func (r *MySQLRepository) LastUjian(ctx context.Context, where Kolom) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(&model.Ujian{}).Where(where).Order("noujian DESC"))
}

func (r *MySQLRepository) FindUjian(ctx context.Context, noujian string) (*model.Ujian, error) {
	var u model.Ujian
	err := r.db.WithContext(ctx).Where("noujian = ?", noujian).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &u, err
}

func (r *MySQLRepository) MaxNomor(ctx context.Context) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Model(&model.Ujian{}).
		Select("COALESCE(MAX(CAST(SUBSTRING(noujian, 2) AS UNSIGNED)), 0)").Scan(&n).Error
	return n, err
}

func (r *MySQLRepository) FindHasil(ctx context.Context, noujian string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(&model.Ujianhasil{}).Where("noujian = ?", noujian))
}

// soalPaket memilih soal satu paket. Paket latihan ada di soal_latihan, selain itu di soal_ujian.
func (r *MySQLRepository) soalPaket(ctx context.Context, jenis any, paket Kolom) *gorm.DB {
	tabel := "soal_ujian"
	if jenis == latihan {
		tabel = "soal_latihan"
	}
	return r.db.WithContext(ctx).Table(tabel+" AS t").
		Joins("INNER JOIN pelajaran AS p ON p.kd_pelajaran = t.kd_pelajaran").
		Joins("INNER JOIN soal AS s ON s.kd_soal = t.kd_soal").
		Where("t.kd_pelajaran = ? AND t.kelas = ? AND t.jenis_ujian = ?",
			paket["kd_pelajaran"], paket["kelas"], paket["jenis_ujian"])
}

func (r *MySQLRepository) CountSoal(ctx context.Context, paket Kolom) (int64, error) {
	var n int64
	err := r.soalPaket(ctx, paket["jenis"], paket).Count(&n).Error
	return n, err
}

func (r *MySQLRepository) RandomSoal(ctx context.Context, paket Kolom) ([]string, error) {
	var kd []string
	err := r.soalPaket(ctx, paket["jenis"], paket).Order("RAND()").Pluck("s.kd_soal", &kd).Error
	return kd, err
}

// FindWaktu selalu membaca paket latihan, juga untuk tryout, seperti API lama.
func (r *MySQLRepository) FindWaktu(ctx context.Context, paket Kolom) (row.Row, error) {
	return database.First(r.soalPaket(ctx, latihan, paket).Select("t.waktu"))
}

// LockUjian memakai GET_LOCK karena tabel ujian masih MyISAM: transaksi di sana tidak mengunci
// baris dan tidak bisa dibatalkan. Kuncinya dilepas setelah COMMIT.
func (r *MySQLRepository) LockUjian(ctx context.Context, noujian string, fn func(tx Repository) error) error {
	return r.db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		conn = conn.Session(&gorm.Session{NewDB: true})
		kunci := fmt.Sprintf("ujian:%.50s", noujian) // nama kunci MySQL paling panjang 64 karakter
		var dapat int
		if err := conn.Raw("SELECT COALESCE(GET_LOCK(?, 10), 0)", kunci).Scan(&dapat).Error; err != nil {
			return err
		}
		if dapat != 1 {
			return errors.New("ujian masih dikunci permintaan lain")
		}
		// Tetap dilepas walaupun klien sudah memutus request; koneksinya kembali ke pool.
		defer conn.WithContext(context.WithoutCancel(ctx)).Exec("DO RELEASE_LOCK(?)", kunci)
		return conn.Transaction(func(tx *gorm.DB) error {
			return fn(NewMySQLRepository(tx))
		})
	})
}

func (r *MySQLRepository) InsertUjian(ctx context.Context, ujian Kolom) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.Ujian{}), ujian)
	return err
}

func (r *MySQLRepository) InsertHasil(ctx context.Context, noujian string, jumlahSoal int64, tanggal any) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.Ujianhasil{}), Kolom{
		"noujian": noujian, "jumbenar": 0, "nilai": 0, "jumlah_soal": jumlahSoal, "tgl_ambil": tanggal,
	})
	return err
}

func (r *MySQLRepository) InsertDetail(ctx context.Context, noujian string, kdSoal []string) error {
	if len(kdSoal) == 0 {
		return nil
	}
	detail := make([]model.UjianDetail, len(kdSoal))
	for i := range kdSoal {
		detail[i] = model.UjianDetail{Noujian: &noujian, KdSoal: &kdSoal[i], No: i}
	}
	return r.db.WithContext(ctx).Create(&detail).Error
}

func (r *MySQLRepository) CountDetail(ctx context.Context, noujian string) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.UjianDetail{}).Where("noujian = ?", noujian).Count(&n).Error
	return n, err
}

func (r *MySQLRepository) ListSoal(ctx context.Context, noujian string, mulai bool) ([]row.Row, error) {
	return database.Rows(r.soalUjian(ctx, noujian, mulai))
}

func (r *MySQLRepository) PageSoal(ctx context.Context, noujian string, mulai bool, page int) (row.Page, error) {
	return database.Paginate(r.soalUjian(ctx, noujian, mulai), page, 1)
}

func (r *MySQLRepository) soalUjian(ctx context.Context, noujian string, mulai bool) *gorm.DB {
	q := r.db.WithContext(ctx).Table("ujian_detail AS t1").Where("t1.noujian = ?", noujian).Order("t1.no")
	if mulai {
		return q.Select("t1.*, t2.*").Joins("INNER JOIN soal AS t2 ON t2.kd_soal = t1.kd_soal")
	}
	return q.Select("t1.kd_soal, t1.jawab, t1.no, t3.kd_pelajaran, t2.soal, t2.soalgambar, t2.pil_a, t2.pil_b, " +
		"t2.pil_c, t2.pil_d, t2.pil_e, t2.kunci, t2.solusi, t2.kd_soal_statis").
		Joins("LEFT JOIN soal AS t2 ON t2.kd_soal = t1.kd_soal").
		Joins("LEFT JOIN ujian AS t3 ON t3.noujian = t1.noujian")
}

func (r *MySQLRepository) UpdateJawaban(ctx context.Context, noujian, kdSoal string, jawab any) error {
	return r.db.WithContext(ctx).Model(&model.UjianDetail{}).
		Where("noujian = ? AND kd_soal = ?", noujian, kdSoal).Updates(Kolom{"jawab": jawab}).Error
}

func (r *MySQLRepository) ListJawaban(ctx context.Context, noujian string) ([]Jawaban, error) {
	var out []Jawaban
	err := r.db.WithContext(ctx).Table("ujian_detail AS t1").Select("t1.jawab, t2.kunci").
		Joins("INNER JOIN soal AS t2 ON t2.kd_soal = t1.kd_soal").
		Where("t1.noujian = ?", noujian).Scan(&out).Error
	return out, err
}

func (r *MySQLRepository) SaveHasil(ctx context.Context, noujian string, status any, benar int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&model.Ujian{}).Where("noujian = ?", noujian).Updates(Kolom{"status": status}).Error
		if err != nil {
			return err
		}
		return tx.Model(&model.Ujianhasil{}).Where("noujian = ?", noujian).
			Updates(Kolom{"jumbenar": benar, "nilai": benar}).Error
	})
}

func (r *MySQLRepository) ListVidcon(ctx context.Context, uid any) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("vidcon_submit AS submit").
		Select("id_vidcon_submit, submit.id_vidcon, title, namag, kelas_desc, jenis_ujian_desc, jadwal, status, code, nama, userid, submit.masuk").
		Joins("INNER JOIN vidcon ON vidcon.id_vidcon = submit.id_vidcon").
		Joins("INNER JOIN guru ON guru.idg = vidcon.idg").
		Joins("INNER JOIN m_kelas ON m_kelas.id = vidcon.id_kelas").
		Joins("INNER JOIN m_jenis_ujian AS ujian ON ujian.jenis_ujian_id = vidcon.jenis_ujian_id").
		Joins("INNER JOIN peserta ON peserta.uid = submit.uid").
		Where("submit.uid = ?", uid))
}

func (r *MySQLRepository) UpdateVidcon(ctx context.Context, where, kolom Kolom) error {
	return r.db.WithContext(ctx).Model(&model.VidconSubmit{}).Where(where).Updates(kolom).Error
}
