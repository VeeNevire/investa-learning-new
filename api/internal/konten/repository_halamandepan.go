package konten

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/row"
)

// ListHalamanDepan mengembalikan halaman tetap situs (profil, prosedur, glossary, dan sejenisnya): kategori 4 sampai 24.
func (r *MySQLRepository) ListHalamanDepan(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.berita(ctx).Where("t1.category_id BETWEEN 4 AND 24").Order("t1.id_berita"))
}

func (r *MySQLRepository) UpdateHalamanDepan(ctx context.Context, id any, berita map[string]any, komentar string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := saveKomentar(tx, id, komentar); err != nil {
			return err
		}
		return tx.Table("berita").Where("id_berita = ?", id).Updates(berita).Error
	})
}

// InsertHalamanDepan memberi id berikutnya di dalam INSERT itu sendiri. id_berita bukan auto-increment
// dan tidak unik, jadi membaca id terakhir lebih dulu bisa menghasilkan id ganda.
func (r *MySQLRepository) InsertHalamanDepan(ctx context.Context, berita map[string]any, komentar string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		berita["id_berita"] = gorm.Expr("LAST_INSERT_ID((SELECT n FROM (SELECT COALESCE(MAX(id_berita), 0) + 1 AS n FROM berita) AS baru))")
		id, err := database.Insert(tx.Table("berita"), berita)
		if err != nil {
			return err
		}
		return saveKomentar(tx, id, komentar)
	})
}

// saveKomentar menyimpan pengaturan komentar satu berita. Status kosong berarti tidak diubah.
func saveKomentar(tx *gorm.DB, idBerita any, status string) error {
	if status == "" {
		return nil
	}
	return tx.Table("berita_komentar").
		Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"status"})}).
		Create(map[string]any{"id_berita": idBerita, "status": status}).Error
}

func (r *MySQLRepository) DeleteBerita(ctx context.Context, id, idInvestor any) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, h := range []struct {
			tabel, kunci string
			id           any
		}{
			{"user_investor", "id_investor", idInvestor},
			{"berita_komentar", "id_berita", id},
			{"berita_alias", "id_berita", id},
			{"berita", "id_berita", id},
		} {
			if err := tx.Table(h.tabel).Where(h.kunci+" = ?", h.id).Delete(nil).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *MySQLRepository) ListYoutube(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.from(ctx, "youtube").Order("id_youtube DESC"))
}

// FindYoutubeTayang membandingkan jam saja. jam berbentuk angka JJMMDD, mis. 93015 untuk 09:30:15.
func (r *MySQLRepository) FindYoutubeTayang(ctx context.Context, jam int) (row.Row, error) {
	return database.First(r.from(ctx, "youtube").
		Where("DATE_FORMAT(start, '%H%i%s') <= ? AND DATE_FORMAT(finish, '%H%i%s') >= ?", jam, jam).
		Order("id_youtube DESC"))
}

func (r *MySQLRepository) FindYoutubeTerakhir(ctx context.Context) (row.Row, error) {
	return database.First(r.from(ctx, "youtube").Order("id_youtube DESC"))
}
