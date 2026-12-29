package sertifikat

import (
	"context"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

func (r *MySQLRepository) ListSertifikat2(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Sertifikat2{}).Where("status = ?", aktif).Order("id"))
}

// ListSertifikat2Peserta selalu gagal, sama seperti di API lama: tabel sertifikat2 tidak lagi
// punya kolom uid_peserta. Penggantinya ListSertifikat2.
func (r *MySQLRepository) ListSertifikat2Peserta(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.Sertifikat2{}).
		Select(`sertifikat2.id, sertifikat2.uid_peserta, sertifikat2.sertif, sertifikat2.status,
			peserta.userid, peserta.nama`).
		Joins("JOIN peserta ON peserta.uid = sertifikat2.uid_peserta").
		Where("sertifikat2.status = ?", aktif).
		Order("sertifikat2.id"))
}

func (r *MySQLRepository) FindSertifikat2(ctx context.Context, id int) (row.Row, error) {
	return r.find(ctx, &model.Sertifikat2{}, id)
}

func (r *MySQLRepository) TakeSertifikat2(ctx context.Context, id int) (s model.Sertifikat2, err error) {
	err = r.db.WithContext(ctx).Where("id = ?", id).Take(&s).Error
	return s, err
}

func (r *MySQLRepository) InsertSertifikat2(ctx context.Context, values map[string]any) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.Sertifikat2{}), values)
	return err
}

func (r *MySQLRepository) UpdateSertifikat2(ctx context.Context, id int, values map[string]any) error {
	return r.update(ctx, &model.Sertifikat2{}, id, values)
}
