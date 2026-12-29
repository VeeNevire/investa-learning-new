package peserta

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

func (r *MySQLRepository) table(ctx context.Context, m any) *gorm.DB {
	return r.db.WithContext(ctx).Model(m)
}

func (r *MySQLRepository) List(ctx context.Context, nama string) ([]row.Row, error) {
	q := r.table(ctx, &model.Peserta{}).Order("tgl_daftar DESC")
	if nama == "" {
		q = q.Where("nama IS NOT NULL")
	} else {
		q = q.Where("nama = ?", nama)
	}
	rows, err := database.Rows(q)
	return row.DropAll(rows, "password", "verification"), err
}

func (r *MySQLRepository) Find(ctx context.Context, uid string) ([]row.Row, error) {
	rows, err := database.Rows(r.table(ctx, &model.Peserta{}).Where("uid = ?", uid).Limit(1))
	return row.DropAll(rows, "password", "verification"), err
}

func (r *MySQLRepository) Active(ctx context.Context, uid string) (row.Row, error) {
	return database.First(r.table(ctx, &model.Peserta{}).
		Select("userid, nama, institusi, profesi, kelamin, tgl_lahir, alamat, telepon, email, foto, jenis_ujian, kelas_temp").
		Where("statusaktif = 'YES' AND uid = ?", uid))
}

func (r *MySQLRepository) Update(ctx context.Context, uid string, fields map[string]any) error {
	return r.table(ctx, &model.Peserta{}).Where("uid = ?", uid).Updates(fields).Error
}

func (r *MySQLRepository) Delete(ctx context.Context, uid string) error {
	return r.db.WithContext(ctx).Where("uid = ?", uid).Delete(&model.Peserta{}).Error
}

func (r *MySQLRepository) ExamTypes(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.table(ctx, &model.MJenisUjian{}))
}

func (r *MySQLRepository) Classes(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.table(ctx, &model.MKelas{}))
}

func (r *MySQLRepository) Sessions(ctx context.Context, uid string) ([]row.Row, error) {
	return database.Rows(r.table(ctx, &model.Waktu{}).
		Select("id, uid, start_time, end_time, waktu, jam, menit, detik, IP").
		Where("uid = ?", uid).Order("id DESC"))
}

func (r *MySQLRepository) SessionTotals(ctx context.Context, uid string) (row.Row, error) {
	return database.First(r.table(ctx, &model.Waktu{}).
		Select("SUM(jam) AS jam, SUM(menit) AS menit, SUM(detik) AS detik").
		Where("uid = ?", uid))
}

func (r *MySQLRepository) Backgrounds(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.table(ctx, &model.PesertaCardBackground{}))
}

func (r *MySQLRepository) BackgroundsFor(ctx context.Context, uid string) ([]row.Row, error) {
	return database.Rows(r.table(ctx, &model.PesertaCardBackground{}).
		Where("uid_peserta = ? OR uid_peserta IS NULL", uid))
}

func (r *MySQLRepository) InsertBackground(ctx context.Context, fields map[string]any) error {
	_, err := database.Insert(r.table(ctx, &model.PesertaCardBackground{}), fields)
	return err
}

// Card mengembalikan password sebagai 1 atau 0: ada atau tidak. Nilainya sendiri tidak dibaca.
func (r *MySQLRepository) Card(ctx context.Context, uid string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("peserta_professional_card AS card").
		Select("card.id, card.uid_peserta, bg.image, card.qr_position, card.background, card.password IS NOT NULL AS password").
		Joins("LEFT JOIN peserta_card_background AS bg ON bg.id = card.background").
		Where("card.uid_peserta = ?", uid))
}

// CardOwner mengembalikan data peserta aktif yang punya kartu. Password sama seperti di Card.
func (r *MySQLRepository) CardOwner(ctx context.Context, uid string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("peserta").
		Select("foto, nama, kelamin, institusi, profesi, alamat, telepon, email, card.password IS NOT NULL AS password").
		Joins("INNER JOIN peserta_professional_card AS card ON card.uid_peserta = peserta.uid").
		Where("peserta.uid = ? AND statusaktif = 'YES'", uid))
}

func (r *MySQLRepository) CardPasswordMatches(ctx context.Context, uid, password string) (bool, error) {
	var n int64
	err := r.table(ctx, &model.PesertaProfessionalCard{}).
		Where("uid_peserta = ? AND password = ?", uid, password).Count(&n).Error
	return n > 0, err
}

func (r *MySQLRepository) InsertCard(ctx context.Context, fields map[string]any) error {
	_, err := database.Insert(r.table(ctx, &model.PesertaProfessionalCard{}), fields)
	return err
}

func (r *MySQLRepository) UpdateCard(ctx context.Context, uid string, fields map[string]any) error {
	return r.table(ctx, &model.PesertaProfessionalCard{}).Where("uid_peserta = ?", uid).Updates(fields).Error
}

func (r *MySQLRepository) CV(ctx context.Context, uid string) (row.Row, error) {
	return database.First(r.table(ctx, &model.PesertaCV{}).Where("uid_peserta = ?", uid))
}

func (r *MySQLRepository) InsertCV(ctx context.Context, fields map[string]any) error {
	_, err := database.Insert(r.table(ctx, &model.PesertaCV{}), fields)
	return err
}

func (r *MySQLRepository) UpdateCV(ctx context.Context, uid string, fields map[string]any) error {
	return r.table(ctx, &model.PesertaCV{}).Where("uid_peserta = ?", uid).Updates(fields).Error
}

func (r *MySQLRepository) Certificates(ctx context.Context, where map[string]any) ([]row.Row, error) {
	return database.Rows(r.table(ctx, &model.PesertaSertifikat{}).Where(where))
}

func (r *MySQLRepository) InsertCertificate(ctx context.Context, fields map[string]any) (int64, error) {
	return database.Insert(r.table(ctx, &model.PesertaSertifikat{}), fields)
}

func (r *MySQLRepository) DeleteCertificates(ctx context.Context, where map[string]any) (int64, error) {
	res := r.db.WithContext(ctx).Where(where).Delete(&model.PesertaSertifikat{})
	return res.RowsAffected, res.Error
}
