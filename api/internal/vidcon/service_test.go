package vidcon

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

type repoPalsu struct {
	Repository
	filter  FilterVideo
	menulis string
}

var sore = row.Time(time.Date(2026, 12, 3, 15, 5, 7, 0, time.Local))

func video1() row.Row {
	return row.Row{"link": "https://youtu.be/abcdefghijk", "start": sore, "finish": nil}
}

func (r *repoPalsu) ListJadwal(context.Context) ([]row.Row, error) {
	return []row.Row{{"jadwal": row.Time(time.Date(2021, 3, 24, 0, 0, 0, 0, time.Local))}}, nil
}
func (r *repoPalsu) ListGuru(context.Context) ([]row.Row, error)       { return []row.Row{}, nil }
func (r *repoPalsu) ListKelas(context.Context) ([]row.Row, error)      { return []row.Row{}, nil }
func (r *repoPalsu) ListJenisUjian(context.Context) ([]row.Row, error) { return []row.Row{}, nil }
func (r *repoPalsu) FindVidcon(_ context.Context, id string) (row.Row, error) {
	if id == "9" {
		return nil, nil
	}
	return row.Row{"jadwal": sore}, nil
}
func (r *repoPalsu) InsertVidcon(context.Context, map[string]any) (int64, error) {
	r.menulis = "insert"
	return 5, nil
}
func (r *repoPalsu) UpdateVidcon(context.Context, int, map[string]any) error {
	r.menulis = "update"
	return nil
}
func (r *repoPalsu) DeleteVidcon(context.Context, int) error { r.menulis = "delete"; return nil }
func (r *repoPalsu) ListPeserta(context.Context, string) ([]row.Row, error) {
	return []row.Row{}, nil
}
func (r *repoPalsu) ListBukanPeserta(context.Context, string) ([]row.Row, error) {
	return []row.Row{}, nil
}
func (r *repoPalsu) InsertPeserta(context.Context, int, string) (int64, error) {
	r.menulis = "insert peserta"
	return 6, nil
}
func (r *repoPalsu) DeletePeserta(context.Context, int, string) error {
	r.menulis = "delete peserta"
	return nil
}
func (r *repoPalsu) ListVideo(_ context.Context, f FilterVideo) ([]row.Row, error) {
	r.filter = f
	return []row.Row{}, nil
}
func (r *repoPalsu) FindLive(context.Context, time.Time) (row.Row, error) { return video1(), nil }
func (r *repoPalsu) ListTerjadwal(context.Context, time.Time) ([]row.Row, error) {
	return []row.Row{video1()}, nil
}
func (r *repoPalsu) PageSelesai(_ context.Context, f FilterVideo, _ time.Time) (row.Page, error) {
	r.filter = f
	return row.Page{Total: 1, LastPage: 1, Data: []row.Row{video1()}}, nil
}

func panggil(repo *repoPalsu, request string) (int, map[string]any) {
	router := httpx.NewRouter()
	NewHandler(NewService(repo)).Register(router)
	method, path, _ := strings.Cut(request, " ")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, "/api/migrasi/"+path, nil))
	body := map[string]any{}
	json.Unmarshal(w.Body.Bytes(), &body)
	return w.Code, body
}

func TestSemuaRoute(t *testing.T) {
	for _, c := range []struct{ request, menulis string }{
		{"GET admin/vidcon/TampilJadwal", ""}, {"GET admin/vidcon/Get_Guru", ""}, {"GET admin/vidcon/Get_kelas", ""},
		{"GET admin/vidcon/Get_jenis_ujian", ""}, {"POST admin/vidcon/store_vidcon?idg=G1", "insert"},
		{"GET admin/vidcon/list_peserta?id=1", ""}, {"GET admin/vidcon/add_peserta?uid=U&id_vidcon=1", "insert peserta"},
		{"GET admin/vidcon/remove_peserta?uid=U&id_vidcon=1", "delete peserta"}, {"GET admin/vidcon/del_vidcon?id_vidcon=1", "delete"},
		{"GET admin/vidcon/edit_vidcon?id_vidcon=1", ""}, {"POST admin/vidcon/update_vidcon?id_vidcon=1&title=a", "update"},
		{"GET live", ""}, {"GET live/now", ""}, {"GET live/recent", ""}, {"GET live/scheduled", ""},
	} {
		repo := &repoPalsu{}
		if code, body := panggil(repo, c.request); code != 200 || body["status"] != true || repo.menulis != c.menulis {
			t.Errorf("%s: %d %v, menulis %q", c.request, code, body, repo.menulis)
		}
	}
}

func TestKunciKosongDitolak(t *testing.T) {
	for _, request := range []string{
		"GET admin/vidcon/del_vidcon", "GET admin/vidcon/del_vidcon?id_vidcon=", "GET admin/vidcon/del_vidcon?id_vidcon=1a",
		"GET admin/vidcon/remove_peserta?uid=&id_vidcon=1", "GET admin/vidcon/remove_peserta?uid=U",
		"GET admin/vidcon/add_peserta?id_vidcon=1", "POST admin/vidcon/update_vidcon?title=a",
		"POST admin/vidcon/update_vidcon?id_vidcon=1", "POST admin/vidcon/update_vidcon?id_vidcon=1&idg=",
		"POST admin/vidcon/store_vidcon?title=a", "GET admin/vidcon/list_peserta", "GET admin/vidcon/edit_vidcon",
	} {
		repo := &repoPalsu{}
		if code, _ := panggil(repo, request); code != 400 || repo.menulis != "" {
			t.Errorf("%s: %d, menulis %q", request, code, repo.menulis)
		}
	}
}

func TestFormatWaktu(t *testing.T) {
	repo := &repoPalsu{}
	if _, b := panggil(repo, "GET admin/vidcon/TampilJadwal"); b["data"].([]any)[0].(map[string]any)["jadwal"] != "Wednesday, March 24, 2021 12:00 AM" {
		t.Error(b)
	}
	if _, b := panggil(repo, "GET admin/vidcon/edit_vidcon?id_vidcon=1"); b["data"].(map[string]any)["jadwal"] != "2026-12-03T03:05" {
		t.Error(b)
	}
	if _, b := panggil(repo, "GET admin/vidcon/edit_vidcon?id_vidcon=9"); len(b) != 2 {
		t.Errorf("data harus hilang jika barisnya tidak ada: %v", b)
	}
	if _, b := panggil(repo, "GET live/now"); b["data"].(map[string]any)["start"] != "12/3/2026 15:5:7" || b["data"].(map[string]any)["link"] != "abcdefghijk" {
		t.Error(b)
	}
	if _, b := panggil(repo, "GET live/scheduled"); b["data"].([]any)[0].(map[string]any)["link"] != "https://youtu.be/abcdefghijk" {
		t.Error(b)
	}
	if got := jam(time.Date(2026, 12, 3, 9, 5, 7, 0, time.Local)); got != "9:5:7" {
		t.Error(got)
	}
}

func TestFilterVideo(t *testing.T) {
	for query, want := range map[string]FilterVideo{
		"":                                      {Page: 1, Limit: 10},
		"?page=-2&limit=abc":                    {Page: 1, Limit: 10},
		"?page=3&limit=5&search=a&status=Aktif": {Page: 3, Limit: 5, Cari: "a", Status: "Aktif"},
	} {
		repo := &repoPalsu{}
		if panggil(repo, "GET live"+query); repo.filter != want {
			t.Errorf("%q: %+v", query, repo.filter)
		}
	}
}
