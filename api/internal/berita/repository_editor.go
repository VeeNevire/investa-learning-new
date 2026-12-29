package berita

import (
	"context"
	"errors"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const editorPublic = "id_editor, nama, username, statusaktif"
const editorInvestorFields = "b.*, i.nama, i.email, i.no_telp, i.username, i.statusaktif"

func (r *MySQLRepository) Editors(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Model(&model.UserEditor{}).Select(editorPublic).Order("id_editor ASC"))
}

func (r *MySQLRepository) Editor(ctx context.Context, id int) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Model(&model.UserEditor{}).Select(editorPublic).Where("id_editor = ?", id))
}

func (r *MySQLRepository) EditorUsernameTaken(ctx context.Context, name any, id int) (bool, error) {
	db := r.db.WithContext(ctx)
	q := db.Model(&model.UserEditor{}).Where("username = ?", name)
	if id != 0 {
		q = q.Where("id_editor <> ?", id)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil || n > 0 {
		return n > 0, err
	}
	err := db.Model(&model.LanggananBerita{}).Where("username = ?", name).Count(&n).Error
	return n > 0, err
}

func (r *MySQLRepository) SaveEditor(ctx context.Context, id int, fields map[string]any) (int64, error) {
	q := r.db.WithContext(ctx).Model(&model.UserEditor{})
	if id == 0 {
		return database.Insert(q, fields)
	}
	res := q.Where("id_editor = ?", id).Updates(fields)
	return res.RowsAffected, res.Error
}

func (r *MySQLRepository) DeleteEditor(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Where("id_editor = ?", id).Delete(&model.UserEditor{}).Error
}

func (r *MySQLRepository) SetEditorArticleStatus(ctx context.Context, id int, status any) error {
	return r.db.WithContext(ctx).Model(&model.Berita{}).Where("id_berita = ?", id).Updates(map[string]any{"status": status}).Error
}

func (r *MySQLRepository) ArticlesByEditor(ctx context.Context, id int, admin bool) ([]row.Row, error) {
	q := r.db.WithContext(ctx).Table("berita AS b").Where("b.created_by = ?", id).Order("b.id_berita DESC")
	if admin {
		return database.Rows(q.Select("b.*, c.category_desc").Joins("JOIN t_category c ON c.category_id = b.category_id"))
	}
	const fields = "b.id_berita, b.category_id, b.id_sub, b.id_sektor, b.judul, b.ringkasan, b.lengkap, b.tanggal, b.tanggal_manual, b.foto, b.status, b.status_aktif, b.total_akses, b.free, b.created_by, b.image_no, b.id_investor, c.category_desc, sub.sub_category, s.sektor"
	return database.Rows(q.Select(fields).Joins("LEFT JOIN t_category c ON c.category_id = b.category_id").
		Joins("LEFT JOIN t_sub_category sub ON sub.id_sub = b.id_sub").
		Joins("LEFT JOIN t_sektor s ON s.id_sektor = b.id_sektor").
		Where("b.category_id NOT IN ?", []int{editorBursa, editorEmiten}).Group(fields))
}

func (r *MySQLRepository) EditorCategory(ctx context.Context, category int, admin bool) ([]row.Row, error) {
	q := r.db.WithContext(ctx).Table("berita AS b").Where("b.category_id = ?", category)
	switch {
	case category == editorSuara:
		q = q.Select(editorInvestorFields).Joins("JOIN user_investor i ON i.id_investor = b.id_investor")
	case admin:
		q = q.Select("b.*, e.nama AS editor").Joins("LEFT JOIN user_editor e ON e.id_editor = b.created_by")
		if category == editorArtikel {
			q = q.Order("b.id_berita DESC")
		}
	case category == editorKolom:
		q = q.Where("b.status_aktif = ?", "Aktif")
	}
	return database.Rows(q)
}

func (r *MySQLRepository) EditorPhotos(ctx context.Context, creator int, ordered bool) ([]row.Row, error) {
	q := r.db.WithContext(ctx).Table("t_images AS p")
	if creator != 0 {
		return database.Rows(q.Where("p.created_by = ?", creator))
	}
	if ordered {
		q = q.Order("p.image_no ASC")
	}
	return database.Rows(q.Select("p.*, e.nama").Joins("LEFT JOIN user_editor e ON e.id_editor = p.created_by").Where("p.image_status = ?", 34))
}

func (r *MySQLRepository) EditorPhotoIDs(ctx context.Context, id int) (string, error) {
	var b model.Berita
	err := r.db.WithContext(ctx).Select("image_no").Where("id_berita = ?", id).Take(&b).Error
	if b.ImageNo == nil {
		return "", err
	}
	return *b.ImageNo, err
}

func (r *MySQLRepository) AddEditorPhoto(ctx context.Context, fields map[string]any) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.TImages{}), fields)
	return err
}

func (r *MySQLRepository) DeleteEditorPhoto(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Where("image_no = ?", id).Delete(&model.TImages{}).Error
}

func (r *MySQLRepository) EditorVoice(ctx context.Context, id int) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("berita AS b").
		Select(editorInvestorFields+", a.nama_alias, k.status AS komentar").
		Joins("JOIN user_investor i ON i.id_investor = b.id_investor").
		Joins("LEFT JOIN berita_alias a ON a.id_berita = b.id_berita").
		Joins("LEFT JOIN berita_komentar k ON k.id_berita = b.id_berita").
		Where("b.id_berita = ?", id))
}

// Kolom id_berita bukan AUTO_INCREMENT. Kunci baris terakhir sampai transaksi selesai.
func (r *MySQLRepository) InsertEditorArticle(ctx context.Context, a editorArticle) (int, error) {
	var id int
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var last model.Berita
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id_berita").Order("id_berita DESC").Take(&last).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		id = last.IDBerita + 1
		a.fields["id_berita"] = id
		if a.investor != nil {
			investorID, err := database.Insert(tx.Model(&model.UserInvestor{}), a.investor)
			if err != nil {
				return err
			}
			a.fields["id_investor"] = investorID
		}
		if _, err := database.Insert(tx.Model(&model.Berita{}), a.fields); err != nil {
			return err
		}
		return editorSaveComment(tx, id, a.comment)
	})
	return id, err
}

// database.Open memakai ClientFoundRows, jadi nilai yang sama juga dihitung.
func editorSaveField(tx *gorm.DB, m any, id int, key, value string) error {
	res := tx.Model(m).Where("id_berita = ?", id).Updates(map[string]any{key: value})
	if res.Error != nil || res.RowsAffected != 0 {
		return res.Error
	}
	_, err := database.Insert(tx.Model(m), map[string]any{"id_berita": id, key: value})
	return err
}

func editorSaveComment(tx *gorm.DB, id int, status string) error {
	if status == "" {
		return nil
	}
	return editorSaveField(tx, &model.BeritaKomentar{}, id, "status", status)
}

func (r *MySQLRepository) UpdateEditorVoice(ctx context.Context, id int, a editorArticle) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Berita{}).Where("id_berita = ?", id).Updates(a.fields).Error; err != nil {
			return err
		}
		if err := editorSaveComment(tx, id, a.comment); err != nil {
			return err
		}
		if a.investorID != 0 {
			if err := tx.Model(&model.UserInvestor{}).Where("id_investor = ?", a.investorID).Updates(a.investor).Error; err != nil {
				return err
			}
		}
		if a.alias == nil {
			return nil
		}
		if *a.alias == "" {
			return tx.Where("id_berita = ?", id).Delete(&model.BeritaAlias{}).Error
		}
		return editorSaveField(tx, &model.BeritaAlias{}, id, "nama_alias", *a.alias)
	})
}
