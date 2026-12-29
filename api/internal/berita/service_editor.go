package berita

import (
	"context"
	"slices"
	"strings"
	"time"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

const (
	editorBursa   = 25
	editorEmiten  = 26
	editorSuara   = 27
	editorKolom   = 28
	editorArtikel = 3
)

type editorRepository interface {
	Editors(context.Context) ([]row.Row, error)
	Editor(context.Context, int) (row.Row, error)
	EditorUsernameTaken(context.Context, any, int) (bool, error)
	SaveEditor(context.Context, int, map[string]any) (int64, error)
	DeleteEditor(context.Context, int) error
	SetEditorArticleStatus(context.Context, int, any) error
	ArticlesByEditor(context.Context, int, bool) ([]row.Row, error)
	EditorCategory(context.Context, int, bool) ([]row.Row, error)
	EditorPhotos(context.Context, int, bool) ([]row.Row, error)
	EditorPhotoIDs(context.Context, int) (string, error)
	AddEditorPhoto(context.Context, map[string]any) error
	DeleteEditorPhoto(context.Context, int) error
	InsertEditorArticle(context.Context, editorArticle) (int, error)
	EditorVoice(context.Context, int) (row.Row, error)
	UpdateEditorVoice(context.Context, int, editorArticle) error
}

// RegisterEditor membuat editor baru jika id 0. Password kosong saat mengubah berarti tidak diganti.
func (s *Service) RegisterEditor(ctx context.Context, id int, fields map[string]any) (map[string]any, error) {
	if id != 0 && empty(fields["password"]) {
		delete(fields, "password")
	}
	if username, ok := fields["username"]; ok && username != nil {
		used, err := s.EditorUsernameTaken(ctx, username, id)
		if err != nil {
			return nil, err
		}
		if used {
			return map[string]any{"status": 201, "massage": "Username Telah Digunakan"}, nil
		}
	}
	insertID, err := s.SaveEditor(ctx, id, fields)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"status": 200, "massage": "Editor telah terdaftar"}
	// UPDATE lama menghasilkan angka sehingga insert[0] tidak ikut dalam JSON.
	if id == 0 {
		out["data"] = insertID
	}
	return out, nil
}

func editorDates(rows []row.Row) {
	for _, item := range rows {
		for _, key := range []string{"tanggal", "tanggal_manual"} {
			item[key] = moment.Format(item[key], moment.LL)
		}
	}
}

func (s *Service) EditorGallery(ctx context.Context, creator, article int) ([]row.Row, error) {
	selected := map[string]bool{}
	if article != 0 {
		ids, err := s.EditorPhotoIDs(ctx, article)
		if err != nil {
			return nil, err
		}
		for _, id := range strings.Split(ids, ",") {
			if id = strings.TrimSpace(id); id != "" {
				selected[id] = true
			}
		}
	}
	photos, err := s.EditorPhotos(ctx, creator, article != 0)
	if err != nil {
		return nil, err
	}
	for _, photo := range photos {
		if size := []rune(photo.Str("file_size")); len(size) > 5 {
			photo["file_size"] = string(size[:5])
		}
		if article != 0 {
			photo["hasil"] = selected[photo.Str("image_no")]
		}
	}
	if article == 0 && creator == 0 {
		slices.Reverse(photos)
	}
	return photos, nil
}

type editorArticle struct {
	fields, investor map[string]any
	investorID       int
	comment          string
	alias            *string // nil berarti tidak dikirim, sehingga alias lama tetap
}

func (s *Service) CreateEditorArticle(ctx context.Context, category int, a editorArticle) (int, error) {
	now := time.Now()
	a.fields["tanggal"] = now
	if category != 0 {
		a.fields["category_id"] = category
	}
	if category == editorSuara {
		a.fields["tanggal_manual"] = now
	}
	if a.comment != "" && a.comment != "true" {
		a.comment = "false"
	}
	return s.InsertEditorArticle(ctx, a)
}
