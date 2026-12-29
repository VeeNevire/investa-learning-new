package berita

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

type adminStub struct {
	Repository
	fields map[string]any
	hilang bool // invoice tidak ada
}

func (s *adminStub) UpdateOrder(_ context.Context, _ string, fields map[string]any) (int64, error) {
	if s.hilang {
		return 0, nil
	}
	s.fields = fields
	return 1, nil
}
func (s *adminStub) OrderDuration(context.Context, string) (int, string, error) {
	return 1, "bulan", nil
}
func (s *adminStub) CreatePackage(_ context.Context, pkg, _ map[string]any) (int64, int64, error) {
	s.fields = pkg
	return 1, 1, nil
}
func (s *adminStub) UpdatePackage(_ context.Context, _, _ string, pkg, _ map[string]any) error {
	s.fields = pkg
	return nil
}

func (s *adminStub) PackagePrice(context.Context, string, string) (row.Row, error) { return nil, nil }

func TestAdminKeys(t *testing.T) {
	router := httpx.NewRouter()
	NewHandler(NewService(&adminStub{})).Register(router)
	for _, path := range []string{"Update_transaksi", "Update_transaksi?invoice=%20", "set_status_aktif?id_berita=", "update_paket?id_price=1&nama_paket=test&kategori=gratis", "update_saham?kategori=saham&t=2&t_1=1&id_dagang=", "update_saham?kategori=saham&t=2&t_1=1&id_dagang=1a", "set_status_aktif?id_berita=1a", "TambahAkses/abc", "update_paket?id_price=abc&id_berita_paket=1&nama_paket=test&kategori=gratis"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/migrasi/admin/berita/"+path, nil))
		if w.Code != 400 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}

func TestAdminProof(t *testing.T) {
	repo := &adminStub{}
	router := httpx.NewRouter()
	NewHandler(NewService(repo)).Register(router)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/migrasi/admin/berita/bukti_bayar?invoice=test&start=2026-01-01", strings.NewReader(`{"expired":"","submit":"approved","price":1}`))
	r.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, r)
	f := repo.fields
	if expired, ok := f["expired"]; w.Code != 200 || !ok || expired != nil || f["updated_at"] != "2026-01-01" || f["tab_order"] != "selesai" || f["status_order"] != "approved" || len(f) != 4 {
		t.Fatal(w.Code, f)
	}
}

func TestMissingPackage(t *testing.T) {
	router := httpx.NewRouter()
	NewHandler(NewService(&adminStub{})).Register(router)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/migrasi/admin/berita/edit_paket?id_price=1&id_berita_paket=1", nil))
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"responses":200,"status":true}` {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestOrderDates(t *testing.T) {
	data := row.Row{"expired": "2026-12-03", "created_at": "2026-11-02 13:05:00", "updated_at": nil}
	formatOrder(data, moment.LLL)
	if data["expired"] != "December 3, 2026" || data["created_at"] != "November 2, 2026 1:05 PM" || data["updated_at"] != "Invalid date" {
		t.Fatal(data)
	}
	for unit, want := range map[string]int{"hari": 2, "minggu": 14, "bulan": 60, "tahun": 730, "": 1} {
		if got := subscriptionDays(2, unit); got != want {
			t.Errorf("%s: %d", unit, got)
		}
	}
}

func TestTradeChanges(t *testing.T) {
	fields := map[string]any{}
	tradeChanges(fields, 80, 100)
	if fields["selisih"] != -20.0 || fields["persentase"] != -25.0 {
		t.Fatal(fields)
	}
	tradeChanges(fields, 0, 1)
	if fields["persentase"] != nil {
		t.Fatal(fields)
	}
}

func TestOrderDanPaketDitolak(t *testing.T) {
	const ubah = "GET update_paket?id_price=1&id_berita_paket=1&nama_paket=a&kategori=berbayar"
	for _, c := range []struct {
		request string
		hilang  bool
		code    int
	}{
		{"GET Update_transaksi?invoice=X", true, 404},
		{"GET Update_transaksi?invoice=X", false, 200},
		{"POST bukti_bayar?invoice=X&bukti_pembayaran=a.jpg", true, 404},
		{"POST bukti_bayar?invoice=X&bukti_pembayaran=a.jpg", false, 200},
		{"POST bukti_bayar?invoice=X", false, 400},
		{"POST bukti_bayar?invoice=X&submit=approved&bukti_pembayaran=", false, 400},
		{"GET store_paket?nama_paket=a", false, 400},
		{"GET store_paket?nama_paket=a&price=", false, 400},
		{"GET store_paket?nama_paket=a&price=0", false, 200},
		{ubah + "&price=", false, 400},
		{ubah + "&price=5", false, 204},
		{ubah, false, 204},
	} {
		repo := &adminStub{hilang: c.hilang}
		router := httpx.NewRouter()
		NewHandler(NewService(repo)).Register(router)
		method, path, _ := strings.Cut(c.request, " ")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/migrasi/admin/berita/"+path, nil))
		if w.Code != c.code || (repo.fields != nil) != (c.code < 400) {
			t.Errorf("%s: %d, menulis %v", c.request, w.Code, repo.fields)
		}
	}
}
