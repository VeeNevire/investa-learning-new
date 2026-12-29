package sertifikat

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

// templateLengkap menggabungkan template dengan tanda tangan, logo, dan background-nya.
func (r *MySQLRepository) templateLengkap(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("template_sertifikat AS template").
		Joins("LEFT JOIN tanda_tangan AS ttd ON ttd.id = template.ttd_1").
		Joins("LEFT JOIN tanda_tangan2 AS ttd2 ON ttd2.id = template.ttd_2").
		Joins("LEFT JOIN logo ON logo.id = template.logo_1").
		Joins("LEFT JOIN logo2 ON logo2.id = template.logo_2").
		Joins("LEFT JOIN background ON background.id = template.background")
}

func (r *MySQLRepository) ListTemplate(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.templateLengkap(ctx).
		Select(`template.id, template.judul, template.pengajar,
			ttd.nama_ttd AS ttd_1, ttd2.nama_ttd AS ttd_2,
			logo.nama_logo AS logo_1, logo2.nama_logo AS logo_2,
			background.nama_background, background.background`).
		Order("template.id"))
}

func (r *MySQLRepository) FindTemplateDetail(ctx context.Context, id int) (row.Row, error) {
	return database.First(r.templateLengkap(ctx).
		Select(`template.judul, template.pengajar,
			ttd.ttd AS ttd_1, ttd.nama_ttd AS nama_ttd_1, ttd.jabatan AS jabatan_ttd_1,
			ttd2.ttd AS ttd_2, ttd2.nama_ttd AS nama_ttd_2, ttd2.jabatan AS jabatan_ttd_2,
			logo.logo AS logo_1, logo.nama_logo AS nama_logo_1,
			logo2.logo AS logo_2, logo2.nama_logo AS nama_logo_2,
			background.background, background.nama_background`).
		Where("template.id = ?", id))
}

func (r *MySQLRepository) FindTemplate(ctx context.Context, id int) (row.Row, error) {
	return r.find(ctx, &model.TemplateSertifikat{}, id)
}

func (r *MySQLRepository) TakeTemplate(ctx context.Context, id int) (t model.TemplateSertifikat, err error) {
	err = r.db.WithContext(ctx).Where("id = ?", id).Take(&t).Error
	return t, err
}

func (r *MySQLRepository) InsertTemplate(ctx context.Context, values map[string]any) (int64, error) {
	return database.Insert(r.db.WithContext(ctx).Model(&model.TemplateSertifikat{}), values)
}

func (r *MySQLRepository) UpdateTemplate(ctx context.Context, id int, values map[string]any) error {
	return r.update(ctx, &model.TemplateSertifikat{}, id, values)
}
