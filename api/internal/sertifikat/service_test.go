package sertifikat

import (
	"context"
	"errors"
	"net/http/httptest"
	"reflect"
	"testing"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

// fakeRepo mencatat apa yang ditulis service. Method yang tidak diisi akan panic jika dipanggil.
type fakeRepo struct {
	Repository
	templateErr, sertifikat2Err error
	uids                        []string
	sertifikat                  row.Row
	docExists                   bool

	inserted []model.Sertifikat
	updated  map[string]any
	doc      map[string]any
	calls    []string
}

func (f *fakeRepo) TakeTemplate(context.Context, int) (model.TemplateSertifikat, error) {
	return model.TemplateSertifikat{ID: 7, Judul: "Pasar Modal", Pengajar: "Guru", Ttd1: 1, Ttd2: 2, Logo1: 3, Logo2: 4, Background: 5}, f.templateErr
}

func (f *fakeRepo) TakeSertifikat2(context.Context, int) (model.Sertifikat2, error) {
	return model.Sertifikat2{ID: 9}, f.sertifikat2Err
}

func (f *fakeRepo) UIDTanpaSertifikat(context.Context, string, int) ([]string, error) {
	return f.uids, nil
}

func (f *fakeRepo) InsertSertifikat(_ context.Context, rows []model.Sertifikat) error {
	f.inserted = rows
	return nil
}

func (f *fakeRepo) UpdateSertifikat(_ context.Context, _ int, values map[string]any) error {
	f.updated = values
	return nil
}

func (f *fakeRepo) FindSertifikat(context.Context, map[string]any) (row.Row, error) {
	return f.sertifikat, nil
}

func (f *fakeRepo) HasProfessionalDoc(context.Context, map[string]any) (bool, error) {
	return f.docExists, nil
}

func (f *fakeRepo) InsertProfessionalDoc(_ context.Context, doc map[string]any) error {
	f.doc = doc
	return nil
}

func (f *fakeRepo) InsertTemplate(context.Context, map[string]any) (int64, error) {
	f.calls = append(f.calls, "insert")
	return 60, nil
}

func (f *fakeRepo) UpdateTemplate(context.Context, int, map[string]any) error {
	f.calls = append(f.calls, "update")
	return nil
}

func TestCreateSertifikat(t *testing.T) {
	ctx, notFound := context.Background(), errors.New("tidak ada")

	repo := &fakeRepo{uids: []string{"A", "B"}}
	if err := NewService(repo).CreateSertifikat(ctx, "G01", 7, 9); err != nil {
		t.Fatal(err)
	}
	if len(repo.inserted) != 2 {
		t.Fatalf("harus 2 sertifikat, dapat %d", len(repo.inserted))
	}
	got := repo.inserted[1]
	if got.CreatedAt.IsZero() {
		t.Error("created_at harus terisi")
	}
	template := 7
	want := model.Sertifikat{UIDPeserta: "B", Template: &template, Judul: "Pasar Modal", Pengajar: "Guru",
		IDTtd1: 1, IDTtd2: 2, Logo1: 3, Logo2: 4, Background: 5, Sertif2: 9, CreatedAt: got.CreatedAt, Status: 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("isi sertifikat salah:\n%+v\n%+v", got, want)
	}

	for name, repo := range map[string]*fakeRepo{
		"template tidak ada":    {uids: []string{"A"}, templateErr: notFound},
		"sertifikat2 tidak ada": {uids: []string{"A"}, sertifikat2Err: notFound},
	} {
		if err := NewService(repo).CreateSertifikat(ctx, "G01", 7, 9); !errors.Is(err, notFound) || repo.inserted != nil {
			t.Errorf("%s: harus gagal tanpa menyimpan, err=%v", name, err)
		}
	}

	repo = &fakeRepo{}
	if err := NewService(repo).CreateSertifikat(ctx, "G01", 7, 9); err != nil || repo.inserted != nil {
		t.Errorf("semua peserta sudah punya: harus berhasil tanpa menyimpan, err=%v", err)
	}
}

func TestUpdateDanDeleteSertifikat(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo)

	svc.UpdateSertifikat(context.Background(), 1, map[string]any{"judul": "Baru"})
	if repo.updated["judul"] != "Baru" || repo.updated["status"] != 1 || repo.updated["updated_at"] == nil {
		t.Errorf("update harus mengaktifkan dan mencatat waktu: %v", repo.updated)
	}
	svc.DeleteSertifikat(context.Background(), 1)
	if repo.updated["status"] != 0 || repo.updated["deleted_at"] == nil {
		t.Errorf("delete harus menonaktifkan dan mencatat waktu: %v", repo.updated)
	}
}

func TestAddProfessionalDoc(t *testing.T) {
	sertifikat := row.Row{"id": int64(5), "uid_peserta": "A", "judul": "Pasar Modal", "status": int64(1)}
	want := map[string]any{"uid_peserta": "A", "judul": "Pasar Modal", "sertifikat": int64(5), "acara": "Investalearning"}
	for name, c := range map[string]struct {
		repo fakeRepo
		want map[string]any
	}{
		"disalin":              {fakeRepo{sertifikat: sertifikat}, want},
		"sudah ada":            {fakeRepo{sertifikat: sertifikat, docExists: true}, nil},
		"sertifikat tidak ada": {fakeRepo{}, nil},
	} {
		if err := NewService(&c.repo).AddProfessionalDoc(context.Background(), nil); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(c.repo.doc, c.want) {
			t.Errorf("%s: tersimpan %v, harusnya %v", name, c.repo.doc, c.want)
		}
	}
}

func TestSaveTemplate(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo)
	baru, _ := svc.SaveTemplate(context.Background(), 0, nil)
	lama, _ := svc.SaveTemplate(context.Background(), 5, nil)
	if baru != 60 || lama != 0 || !reflect.DeepEqual(repo.calls, []string{"insert", "update"}) {
		t.Errorf("id 0 harus insert dan id lain update: %d %d %v", baru, lama, repo.calls)
	}
}

func TestTulisMenolakIDTidakSah(t *testing.T) {
	const admin = "/api/migrasi/admin/"
	for _, id := range []string{"", "0", "abc", "1a"} {
		for _, c := range []struct{ method, path string }{
			{"DELETE", "sertifikat/delete?"}, {"DELETE", "sertifikat2/delete?"}, {"DELETE", "background/delete?"},
			{"DELETE", "logo/delete?"}, {"DELETE", "ttd/delete?"},
			{"POST", "sertifikat/store_update?judul=a&"}, {"POST", "sertifikat2/store_update?sertif=a&"},
			{"POST", "background/update_background?background=a&"}, {"POST", "logo/update_logo?logo=a&"},
			{"POST", "ttd/update_ttd?ttd=a&"}, {"POST", "sertifikat/template?judul=a&"},
		} {
			if id == "" && c.path == "sertifikat/template?judul=a&" {
				continue // id kosong di sini berarti template baru
			}
			router := httpx.NewRouter()
			NewHandler(NewService(&fakeRepo{})).Register(router) // repo panic jika ada yang ditulis
			w := httptest.NewRecorder()
			func() {
				defer func() { recover() }()
				router.ServeHTTP(w, httptest.NewRequest(c.method, admin+c.path+"id="+id, nil))
			}()
			if w.Code != 400 {
				t.Errorf("%s id=%q: %d", c.path, id, w.Code)
			}
		}
	}
}
