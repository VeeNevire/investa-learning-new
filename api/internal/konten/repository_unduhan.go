package konten

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/row"
)

// unduhan memulai query untuk TabelMateri, TabelPeraturan, atau TabelDokumentasi, yang kolomnya sama.
func (r *MySQLRepository) unduhan(ctx context.Context, t Tabel) *gorm.DB {
	return r.from(ctx, t.Nama+" AS t1").
		Select("t1.no_materi, t1.jenis_ujian, t1.topik, t1.file_name, t1.link_url, t1.status_materi, t2.jenis_ujian_desc").
		Joins("LEFT JOIN m_jenis_ujian AS t2 ON t1.jenis_ujian = t2.jenis_ujian_id").
		Order("t1.no_materi")
}

func (r *MySQLRepository) ListUnduhan(ctx context.Context, t Tabel, page int) (row.Page, error) {
	return database.Paginate(r.unduhan(ctx, t), page, 25)
}

func (r *MySQLRepository) ListUnduhanAktif(ctx context.Context, t Tabel, jenisUjian string) ([]row.Row, error) {
	return database.Rows(r.unduhan(ctx, t).Where("t1.jenis_ujian = ? AND t1.status_materi = 1", jenisUjian))
}

func (r *MySQLRepository) ListMateriSelesai(ctx context.Context, uid string) ([]row.Row, error) {
	terakhir := r.from(ctx, "materi_submit").Select("MAX(id_materi_submit)").
		Where("uid = ? AND masuk IS NOT NULL AND keluar IS NOT NULL", uid).Group("no_materi")
	return database.Rows(r.from(ctx, "materi_submit").Where("id_materi_submit IN (?)", terakhir))
}
