package berita

import (
	"context"
	"net/http/httptest"
	"testing"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

type editorStub struct {
	Repository
	article editorArticle
	saved   map[string]any
}

func (s *editorStub) SaveEditor(_ context.Context, _ int, fields map[string]any) (int64, error) {
	s.saved = fields
	return 1, nil
}

func (s *editorStub) UpdateEditorVoice(_ context.Context, _ int, a editorArticle) error {
	s.article = a
	return nil
}

func (s *editorStub) InsertEditorArticle(_ context.Context, a editorArticle) (int, error) {
	s.article = a
	return 41, nil
}

func (s *editorStub) EditorPhotos(context.Context, int, bool) ([]row.Row, error) {
	return []row.Row{{"image_no": 1, "file_size": "1234567"}, {"image_no": 2, "file_size": nil}}, nil
}

func (s *editorStub) EditorPhotoIDs(context.Context, int) (string, error) { return "1, 3", nil }

func TestEditorGallery(t *testing.T) {
	svc := NewService(&editorStub{})
	photos, err := svc.EditorGallery(context.Background(), 0, 5)
	if err != nil || len(photos) != 2 || photos[0]["hasil"] != true || photos[1]["hasil"] != false || photos[0]["file_size"] != "12345" || photos[1]["file_size"] != nil {
		t.Fatal(photos, err)
	}
	photos, err = svc.EditorGallery(context.Background(), 0, 0)
	if err != nil || photos[0]["image_no"] != 2 {
		t.Fatal(photos, err)
	}
}

func TestEditorKeys(t *testing.T) {
	router := httpx.NewRouter()
	NewHandler(NewService(&editorStub{})).registerEditor(router)
	for _, tc := range []struct{ method, path string }{
		{"GET", "admin/berita/delete_editor?id_editor="},
		{"GET", "admin/berita/statusaktif?statusaktif=true"},
		{"GET", "admin/berita/status_editor_berita?id_berita=%20"},
		{"POST", "admin/berita/update_editor?id_editor=0"},
		{"POST", "editor/update_suara?id_berita="},
		{"GET", "editor/hapus_foto/null"},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tc.method, "/api/migrasi/"+tc.path, nil))
		if w.Code != 400 {
			t.Errorf("%s: %d", tc.path, w.Code)
		}
	}
}

func TestEditorStore(t *testing.T) {
	repo := &editorStub{}
	router := httpx.NewRouter()
	NewHandler(NewService(repo)).registerEditor(router)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/migrasi/editor/store_suara?category=3&komentar=false&foto=&id_berita=11", nil))
	a := repo.article
	if w.Code != 200 || a.fields["category_id"] != editorSuara || a.fields["tanggal"] != a.fields["tanggal_manual"] || a.comment != "false" {
		t.Fatal(w.Code, a)
	}
	if v, ok := a.fields["foto"]; !ok || v != nil {
		t.Fatal(a)
	}
	if _, ok := a.fields["id_berita"]; ok {
		t.Fatal(a)
	}
}

func TestEditorDates(t *testing.T) {
	rows := []row.Row{{"tanggal": "2026-12-03", "tanggal_manual": nil}}
	editorDates(rows)
	if rows[0]["tanggal"] != "December 3, 2026" || rows[0]["tanggal_manual"] != "Invalid date" {
		t.Fatal(rows)
	}
}

func TestEditorPasswordKosongTidakMenimpa(t *testing.T) {
	repo := &editorStub{}
	if _, err := NewService(repo).RegisterEditor(context.Background(), 5, map[string]any{"nama": "a", "password": nil}); err != nil {
		t.Fatal(err)
	}
	if _, ada := repo.saved["password"]; ada || repo.saved["nama"] != "a" {
		t.Error(repo.saved)
	}
}

func TestAliasHanyaBerubahJikaDikirim(t *testing.T) {
	kosong, isi := "", "alias"
	for query, want := range map[string]*string{"": nil, "&nama_alias=": &kosong, "&nama_alias=alias": &isi} {
		repo := &editorStub{}
		router := httpx.NewRouter()
		NewHandler(NewService(repo)).registerEditor(router)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/api/migrasi/editor/update_suara?id_berita=4&judul=baru"+query, nil))
		got := repo.article.alias
		if w.Code != 200 || (got == nil) != (want == nil) || got != nil && *got != *want {
			t.Errorf("%q: %d %v", query, w.Code, got)
		}
	}
}
