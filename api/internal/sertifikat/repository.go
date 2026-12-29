package sertifikat

import (
	"context"

	"gorm.io/gorm"

	"api-investalearning-go/internal/database"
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

// listAktif mengembalikan semua baris berstatus aktif dari tabel m.
func (r *MySQLRepository) listAktif(ctx context.Context, m any) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(m).Where("status = ?", aktif))
}

// find mengembalikan satu baris tabel m, atau nil jika tidak ada.
func (r *MySQLRepository) find(ctx context.Context, m any, id int) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(m).Where("id = ?", id))
}

func (r *MySQLRepository) update(ctx context.Context, m any, id int, values map[string]any) error {
	return r.db.WithContext(ctx).Model(m).Where("id = ?", id).Updates(values).Error
}

// insertKeduanya menyimpan baris yang sama ke dua tabel, atau tidak ke satu pun.
func (r *MySQLRepository) insertKeduanya(ctx context.Context, m, m2 any, values map[string]any) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := database.Insert(tx.Model(m), values); err != nil {
			return err
		}
		_, err := database.Insert(tx.Model(m2), values)
		return err
	})
}

// updateKeduanya mengubah baris ber-id sama di dua tabel, atau tidak satu pun.
func (r *MySQLRepository) updateKeduanya(ctx context.Context, m, m2 any, id int, values map[string]any) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(m).Where("id = ?", id).Updates(values).Error; err != nil {
			return err
		}
		return tx.Model(m2).Where("id = ?", id).Updates(values).Error
	})
}
