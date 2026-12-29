package auth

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

func (r *MySQLRepository) ListAkun(ctx context.Context, username string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Raw(`
		SELECT 'peserta' AS stt, uid, nama, noinduk, kelas, jenis_ujian, statusaktif, password
		FROM peserta WHERE userid = ?
		UNION ALL
		SELECT 'koordinator', idg, namag, '', '', '', statusaktif, passg
		FROM guru WHERE userg = ? AND access = 'Koordinator'`, username, username))
}

func (r *MySQLRepository) InsertWaktu(ctx context.Context, waktu Kolom) (int64, error) {
	return database.Insert(r.db.WithContext(ctx).Model(&model.Waktu{}), waktu)
}

func (r *MySQLRepository) UpdateWaktu(ctx context.Context, id string, waktu Kolom) error {
	return r.db.WithContext(ctx).Model(&model.Waktu{}).Where("id = ?", id).Updates(waktu).Error
}

func (r *MySQLRepository) CountPeserta(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Peserta{}).Count(&n).Error
	return n, err
}

func (r *MySQLRepository) PesertaAda(ctx context.Context, kolom, nilai string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Peserta{}).Where(map[string]any{kolom: nilai}).Count(&n).Error
	return n > 0, err
}

func (r *MySQLRepository) InsertPeserta(ctx context.Context, peserta Kolom) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.Peserta{}), peserta)
	return err
}

func (r *MySQLRepository) NamaPilihan(ctx context.Context, jenisUjian, kelas string) (string, string, error) {
	nama, err := database.First(r.db.WithContext(ctx).Raw(`SELECT
		(SELECT jenis_ujian_desc FROM m_jenis_ujian WHERE jenis_ujian_id = ? LIMIT 1) AS jenis,
		(SELECT kelas_desc FROM m_kelas WHERE kelas_id = ? LIMIT 1) AS kelas`, jenisUjian, kelas))
	return nama.Str("jenis"), nama.Str("kelas"), err
}

func (r *MySQLRepository) ListPaket(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("berita_paket AS paket").
		Select("paket.id_berita_paket, id_price, nama_paket, duration, type, price").
		Joins("INNER JOIN berita_price AS price ON price.id_berita_paket = paket.id_berita_paket").
		Where("kategori = 'berbayar' AND aktif = 'true'"))
}

func (r *MySQLRepository) FindPaket(ctx context.Context, idPrice any) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("berita_price AS price").
		Select("nama_paket, id_price, price.id_berita_paket, duration, type, price").
		Joins("INNER JOIN berita_paket AS paket ON paket.id_berita_paket = price.id_berita_paket").
		Where("id_price = ?", idPrice))
}

func (r *MySQLRepository) ListPelanggan(ctx context.Context, username string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.LanggananBerita{}).Where("username = ?", username))
}

func (r *MySQLRepository) FindEditor(ctx context.Context, username string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(&model.UserEditor{}).Where("username = ?", username))
}

func (r *MySQLRepository) LastOrder(ctx context.Context, idLangganan any) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("berita_order AS o").
		Select("o.*, nama_paket, kategori").
		Joins("INNER JOIN berita_paket AS paket ON paket.id_berita_paket = o.id_berita_paket").
		Where("id_langganan = ?", idLangganan).Order("expired DESC"))
}

func (r *MySQLRepository) InsertPelanggan(ctx context.Context, pelanggan Kolom, order func(int64) (Kolom, Kolom)) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := database.Insert(tx.Model(&model.LanggananBerita{}), pelanggan)
		if err != nil {
			return err
		}
		o, deal := order(id)
		if _, err := database.Insert(tx.Model(&model.BeritaOrder{}), o); err != nil {
			return err
		}
		_, err = database.Insert(tx.Model(&model.BeritaOrderDeal{}), deal)
		return err
	})
}

// akunAktif memilih tabel akun yang masih aktif.
func (r *MySQLRepository) akunAktif(ctx context.Context, akun Akun) *gorm.DB {
	if akun == Peserta {
		return r.db.WithContext(ctx).Model(&model.Peserta{}).Where("statusaktif = 'YES'")
	}
	return r.db.WithContext(ctx).Model(&model.LanggananBerita{}).Where("statusaktif = 'true'")
}

func kolomKey(akun Akun) string {
	if akun == Peserta {
		return "uid"
	}
	return "id_langganan"
}

func (r *MySQLRepository) FindReset(ctx context.Context, akun Akun, username, email string) (row.Row, error) {
	user := "username"
	if akun == Peserta {
		user = "userid"
	}
	return database.First(r.akunAktif(ctx, akun).
		Select(kolomKey(akun)+" AS `key`, "+user+" AS username, email, password").
		Where(user+" = ? AND email = ?", username, email))
}

func (r *MySQLRepository) FindPassword(ctx context.Context, akun Akun, key string) (string, bool, error) {
	data, err := database.First(r.akunAktif(ctx, akun).Select("password").Where(kolomKey(akun)+" = ?", key))
	return data.Str("password"), data != nil, err
}

func (r *MySQLRepository) GantiPassword(ctx context.Context, akun Akun, key, lama, baru string) (bool, error) {
	res := r.akunAktif(ctx, akun).Where(kolomKey(akun)+" = ? AND COALESCE(password, '') = ?", key, lama).
		Updates(Kolom{"password": baru})
	return res.RowsAffected > 0, res.Error
}
