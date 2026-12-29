package berita

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

func TestSusunKomentar(t *testing.T) {
	created := row.Time(time.Date(2026, 12, 3, 9, 5, 7, 0, time.Local))
	data := []row.Row{
		{"id": 4, "id_parent": 2}, {"id": 3, "id_parent": 1}, {"id": 2, "id_parent": 1}, {"id": 1, "id_parent": nil, "created_at": created},
	}
	likes := []row.Row{{"id_komentar": 2, "isLike": 0}, {"id_komentar": 1, "isLike": 1}}
	roots := susunKomentar(data, likes)
	if len(roots) != 1 || roots[0]["created_at"] != "12/3/2026 9:5:7" {
		t.Fatalf("akar: %#v", roots)
	}
	replies := roots[0]["reply"].([]row.Row)
	if len(replies) != 2 || replies[0].Int("id") != 3 || replies[1]["reply"].([]row.Row)[0].Int("id") != 4 {
		t.Fatalf("balasan: %#v", replies)
	}
	if _, ok := replies[0]["reply"]; ok {
		t.Fatal("reply kosong harus hilang")
	}
	if len(roots[0]["like"].([]row.Row)) != 1 || len(replies[1]["dislike"].([]row.Row)) != 1 || replies[1]["like"].([]row.Row) == nil {
		t.Fatal("reaksi salah")
	}
	if susunKomentar(nil, nil) == nil {
		t.Fatal("hasil kosong harus berupa array")
	}
}

type komentarStub struct {
	Repository
	like     int
	inserted map[string]any
}

func (s *komentarStub) UbahLikeKomentar(_ context.Context, _ map[string]any, like int) error {
	s.like = like
	return nil
}

func TestLikeKomentar(t *testing.T) {
	stub := &komentarStub{like: -1}
	router := httpx.NewRouter()
	NewHandler(NewService(stub)).registerKomentar(router)
	for _, tc := range []struct {
		body string
		code int
		like int
	}{
		{`{"id_komentar":null,"isLike":1}`, 400, -1},
		{`{"id_komentar":"","isLike":1}`, 400, -1},
		{`{"isLike":1}`, 400, -1},
		{`{"id_komentar":2,"isLike":false}`, 200, 0},
		{`{"id_komentar":2,"isLike":"1"}`, 200, 1},
	} {
		req := httptest.NewRequest("POST", "/api/migrasi/home/komentar/like?belongs_to=guru&id_user=1", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != tc.code || stub.like != tc.like {
			t.Errorf("body %s, status %d, like %d", tc.body, res.Code, stub.like)
		}
	}
}

func (s *komentarStub) SimpanKomentar(_ context.Context, values map[string]any) error {
	s.inserted = values
	return nil
}

func (s *komentarStub) KomentarAda(_ context.Context, id, idBerita any) (bool, error) {
	return id == "9" && idBerita == "4", nil
}

func TestInsertKomentar(t *testing.T) {
	stub := &komentarStub{}
	router := httpx.NewRouter()
	NewHandler(NewService(stub)).registerKomentar(router)
	for _, tc := range []struct {
		body   string
		parent bool
	}{
		{`{"komentar":"isi"}`, false},
		{`{"komentar":"isi","id_parent":""}`, true},
	} {
		req := httptest.NewRequest("POST", "/api/migrasi/home/komentar?belongs_to=guru&id_user=1&id_berita=4&komentar=awal&status=true", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		parent, sent := stub.inserted["id_parent"]
		if res.Code != 200 || sent != tc.parent || parent != nil || stub.inserted["komentar"] != "isi" || stub.inserted["status"] != nil {
			t.Errorf("body %s, status %d, data %#v", tc.body, res.Code, stub.inserted)
		}
	}
}

func TestBalasanHarusDiBeritaYangSama(t *testing.T) {
	for parent, code := range map[string]int{"9": 200, "8": 400} {
		stub := &komentarStub{}
		router := httpx.NewRouter()
		NewHandler(NewService(stub)).registerKomentar(router)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/api/migrasi/home/komentar?belongs_to=guru&id_user=1&id_berita=4&komentar=a&id_parent="+parent, nil))
		if w.Code != code || (stub.inserted != nil) != (code == 200) {
			t.Errorf("induk %s: %d %v", parent, w.Code, stub.inserted)
		}
	}
}
