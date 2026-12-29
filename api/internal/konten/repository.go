package konten

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/row"
)

// MySQLRepository adalah satu-satunya tempat query modul ini. File ini berisi operasi satu baris
// yang sama untuk semua tabel; query tiap fitur ada di repository_<fitur>.go.
type MySQLRepository struct {
	db *gorm.DB
}

var _ Repository = (*MySQLRepository)(nil)

func NewMySQLRepository(db *gorm.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// from memulai query. tabel selalu teks tetap di kode, tidak pernah dari klien.
func (r *MySQLRepository) from(ctx context.Context, tabel string) *gorm.DB {
	return r.db.WithContext(ctx).Table(tabel)
}

func (r *MySQLRepository) Find(ctx context.Context, t Tabel, id any) (row.Row, error) {
	return database.First(r.from(ctx, t.Nama).Where(t.Kunci+" = ?", id))
}

func (r *MySQLRepository) Insert(ctx context.Context, t Tabel, values map[string]any) (int64, error) {
	return database.Insert(r.from(ctx, t.Nama), values)
}

func (r *MySQLRepository) Update(ctx context.Context, t Tabel, id any, values map[string]any) (int64, error) {
	res := r.from(ctx, t.Nama).Where(t.Kunci+" = ?", id).Updates(values)
	return res.RowsAffected, res.Error
}

func (r *MySQLRepository) Delete(ctx context.Context, t Tabel, id any) (int64, error) {
	res := r.from(ctx, t.Nama).Where(t.Kunci+" = ?", id).Delete(nil)
	return res.RowsAffected, res.Error
}
