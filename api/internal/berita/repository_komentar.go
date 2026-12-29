package berita

import (
	"context"
	"errors"
	"maps"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *MySQLRepository) KomentarBerita(ctx context.Context, id string) ([]row.Row, []row.Row, error) {
	db := r.db.WithContext(ctx)
	// belongs_to tidak pernah digunakan sebagai nama tabel dari klien.
	data, err := database.Rows(db.Table("komentar AS k").
		Select("k.*, COALESCE(g.namag, e.nama, p.nama, l.nama) AS nama").
		Joins("LEFT JOIN guru g ON k.belongs_to = 'guru' AND g.idg = k.id_user").
		Joins("LEFT JOIN user_editor e ON k.belongs_to = 'user_editor' AND e.id_editor = k.id_user").
		Joins("LEFT JOIN peserta p ON k.belongs_to = 'peserta' AND p.uid = k.id_user").
		Joins("LEFT JOIN langganan_berita l ON k.belongs_to = 'langganan_berita' AND l.id_langganan = k.id_user").
		Where("k.id_berita = ?", id).Order("k.created_at DESC"))
	if err != nil || len(data) == 0 {
		return data, nil, err
	}
	likes, err := database.Rows(db.Table("komentar_like AS kl").Select("kl.*").
		Joins("JOIN komentar k ON k.id = kl.id_komentar").
		Where("k.id_berita = ? AND kl.isLike IN (0,1)", id))
	return data, likes, err
}

func (r *MySQLRepository) KomentarAda(ctx context.Context, id, idBerita any) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Komentar{}).Where("id = ? AND id_berita = ?", id, idBerita).Count(&n).Error
	return n > 0, err
}

func (r *MySQLRepository) SimpanKomentar(ctx context.Context, data map[string]any) error {
	db := r.db.WithContext(ctx)
	var setting model.BeritaKomentar
	err := db.Select("status").Where("id_berita = ?", data["id_berita"]).Take(&setting).Error
	if err != nil || setting.Status != "true" {
		return err
	}
	_, err = database.Insert(db.Model(&model.Komentar{}), data)
	return err
}

func (r *MySQLRepository) UbahLikeKomentar(ctx context.Context, data map[string]any, like int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.KomentarLike
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id_user = ? AND belongs_to = ? AND id_komentar = ?", data["id_user"], data["belongs_to"], data["id_komentar"]).
			Take(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			values := maps.Clone(data)
			values["isLike"] = like
			_, err = database.Insert(tx.Model(&model.KomentarLike{}), values)
			return err
		}
		if err != nil {
			return err
		}
		if existing.IsLike == like {
			return tx.Delete(&existing).Error
		}
		return tx.Model(&existing).Updates(map[string]any{"isLike": like}).Error
	})
}
