package vidcon

import (
	"context"
	"time"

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

func (r *MySQLRepository) dari(ctx context.Context, m any) *gorm.DB {
	return r.db.WithContext(ctx).Model(m)
}

func (r *MySQLRepository) ListJadwal(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.dari(ctx, &model.Vidcon{}).
		Select("vidcon.*, guru.namag, submit.masuk, " +
			"(SELECT COUNT(*) FROM vidcon_submit AS s WHERE s.id_vidcon = vidcon.id_vidcon) AS total_peserta").
		Joins("INNER JOIN guru ON guru.idg = vidcon.idg").
		Joins("INNER JOIN vidcon_submit AS submit ON submit.id_vidcon = vidcon.id_vidcon"))
}

func (r *MySQLRepository) ListGuru(ctx context.Context) ([]row.Row, error) {
	rows, err := database.Rows(r.dari(ctx, &model.Guru{}).Where("statusaktif = 'YES'"))
	return row.DropAll(rows, "passg"), err
}

func (r *MySQLRepository) ListKelas(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.dari(ctx, &model.MKelas{}).Order("id DESC"))
}

func (r *MySQLRepository) ListJenisUjian(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.dari(ctx, &model.MJenisUjian{}))
}

func (r *MySQLRepository) FindVidcon(ctx context.Context, id string) (row.Row, error) {
	return database.First(r.dari(ctx, &model.Vidcon{}).Where("id_vidcon = ?", id))
}

func (r *MySQLRepository) InsertVidcon(ctx context.Context, values map[string]any) (int64, error) {
	return database.Insert(r.dari(ctx, &model.Vidcon{}), values)
}

func (r *MySQLRepository) UpdateVidcon(ctx context.Context, id int, values map[string]any) error {
	return r.dari(ctx, &model.Vidcon{}).Where("id_vidcon = ?", id).Updates(values).Error
}

func (r *MySQLRepository) DeleteVidcon(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id_vidcon = ?", id).Delete(&model.VidconSubmit{}).Error; err != nil {
			return err
		}
		return tx.Where("id_vidcon = ?", id).Delete(&model.Vidcon{}).Error
	})
}

func (r *MySQLRepository) ListPeserta(ctx context.Context, idVidcon string) ([]row.Row, error) {
	rows, err := database.Rows(r.db.WithContext(ctx).Table("vidcon_submit AS submit").Select("peserta.*").
		Joins("INNER JOIN peserta ON peserta.uid = submit.uid").Where("submit.id_vidcon = ?", idVidcon))
	return row.DropAll(rows, "password", "verification"), err
}

func (r *MySQLRepository) ListBukanPeserta(ctx context.Context, idVidcon string) ([]row.Row, error) {
	rows, err := database.Rows(r.dari(ctx, &model.Peserta{}).
		Where("statusaktif = 'YES' AND NOT EXISTS (SELECT 1 FROM vidcon_submit AS s WHERE s.uid = peserta.uid AND s.id_vidcon = ?)", idVidcon))
	return row.DropAll(rows, "password", "verification"), err
}

func (r *MySQLRepository) InsertPeserta(ctx context.Context, idVidcon int, uid string) (int64, error) {
	return database.Insert(r.dari(ctx, &model.VidconSubmit{}), map[string]any{"id_vidcon": idVidcon, "uid": uid})
}

func (r *MySQLRepository) DeletePeserta(ctx context.Context, idVidcon int, uid string) error {
	return r.db.WithContext(ctx).Where("id_vidcon = ? AND uid = ?", idVidcon, uid).Delete(&model.VidconSubmit{}).Error
}

func (r *MySQLRepository) video(ctx context.Context) *gorm.DB {
	return r.dari(ctx, &model.Youtube{}).Select("nama, link, start, finish")
}

func (r *MySQLRepository) ListVideo(ctx context.Context, f FilterVideo) ([]row.Row, error) {
	q := cari(r.video(ctx), f.Cari).Order("finish DESC").Offset((f.Page - 1) * f.Limit).Limit(f.Limit)
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	return database.Rows(q)
}

func (r *MySQLRepository) FindLive(ctx context.Context, now time.Time) (row.Row, error) {
	return database.First(r.video(ctx).Where("start < ? AND finish > ? AND status = 'Aktif'", now, now))
}

func (r *MySQLRepository) ListTerjadwal(ctx context.Context, now time.Time) ([]row.Row, error) {
	return database.Rows(r.video(ctx).Where("start > ? AND status = 'Aktif'", now).Order("start"))
}

func (r *MySQLRepository) PageSelesai(ctx context.Context, f FilterVideo, now time.Time) (row.Page, error) {
	q := cari(r.video(ctx), f.Cari).Where("finish < ? AND status = 'Aktif'", now).Order("finish DESC")
	return database.Paginate(q, f.Page, f.Limit)
}

func cari(q *gorm.DB, nama string) *gorm.DB {
	if nama == "" {
		return q
	}
	return q.Where("nama LIKE ?", "%"+nama+"%")
}
