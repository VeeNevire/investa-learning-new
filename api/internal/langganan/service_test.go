package langganan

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

type stub struct {
	Repository
	values map[string]any
	hilang bool // invoice tidak ada
}

func (s *stub) Packages(context.Context, string) ([]row.Row, error) {
	return []row.Row{{"updated_at": "2026-12-03 10:20:30", "tanggal_order": "2026-01-01", "expired": nil}}, nil
}
func (s *stub) UpdateOrder(_ context.Context, _ string, values map[string]any) (int64, error) {
	s.values = values
	return 1, nil
}
func (s *stub) SaveProof(_ context.Context, _ string, values map[string]any) (int64, error) {
	if s.hilang {
		return 0, nil
	}
	s.values = values
	return 1, nil
}
func (s *stub) InsertOrder(_ context.Context, values map[string]any) error {
	s.values = values
	return nil
}

func TestSubscriptions(t *testing.T) {
	data, err := NewService(&stub{}).Subscriptions(context.Background(), "1")
	if err != nil || len(data) != 1 {
		t.Fatalf("data=%v err=%v", data, err)
	}
	d := data[0]
	if d["updated_at"] != "03 December 2026" || d["tanggal_order"] != "01 January 2026" || d["expired"] != "Invalid date" {
		t.Fatal(d)
	}
}

func TestInvoiceAndProof(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 5, 7, 0, time.Local)
	if code := invoiceCode(now, "42", 1, 3, 4); code != "PB261203420010304BRTIL" {
		t.Fatal(code)
	}
	repo := &stub{}
	err := NewService(repo).Proof(context.Background(), "invoice", map[string]any{}, now)
	if err != nil || repo.values["updated_at"] != now || repo.values["expired"] != now.AddDate(0, 0, 2) {
		t.Fatal(repo.values, err)
	}
}

func request(repo Repository, path, body string) *httptest.ResponseRecorder {
	router := httpx.NewRouter()
	NewHandler(NewService(repo)).Register(router)
	r := httptest.NewRequest("POST", "/api/migrasi/langganan/"+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w
}

func TestMissingKeys(t *testing.T) {
	for _, path := range []string{"bukti_bayar", "updateorderberita", "pembayaranberita", "settlementberita"} {
		for _, body := range []string{`{}`, `{"invoice":" ","id_order":null}`, `{"invoice":false,"id_order":[]}`, `{"invoice":" ","id_order":"12abc"}`} {
			if w := request(nil, path+"?tab_order=selesai", body); w.Code != 400 {
				t.Errorf("%s %s = %d", path, body, w.Code)
			}
		}
	}
}

func TestUpdateOnly(t *testing.T) {
	repo := &stub{}
	w := request(repo, "updateorderberita?id_order=1&midtrans=1&status_order=approved", `{"status_order":"","expired":"2026-01-01"}`)
	status, ok := repo.values["status_order"]
	if w.Code != 204 || !ok || status != nil || len(repo.values) != 2 || repo.values["midtrans"] != "1" {
		t.Fatal(w.Code, repo.values)
	}
}

func TestMobileDoesNotInsert(t *testing.T) {
	w := request(nil, "storeorderberita", `{"mobile":true,"password":"ignored"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"message":"mobile request","mobile":true}`) || strings.Contains(w.Body.String(), `"INV-"`) {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestProofDitolak(t *testing.T) {
	for _, c := range []struct {
		body   string
		hilang bool
		code   int
	}{
		{`{"invoice":"PB1"}`, false, 400},
		{`{"invoice":"PB1","bukti_pembayaran":""}`, false, 400},
		{`{"invoice":"PB1","bukti_pembayaran":"bukti.jpg"}`, true, 404},
		{`{"invoice":"PB1","bukti_pembayaran":"bukti.jpg"}`, false, 200},
	} {
		repo := &stub{hilang: c.hilang}
		if w := request(repo, "bukti_bayar", c.body); w.Code != c.code || (repo.values != nil) != (c.code == 200) {
			t.Errorf("%s: %d, menulis %v", c.body, w.Code, repo.values)
		}
	}
}

func TestOrderTanpaInvoice(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 5, 7, 0, time.Local)
	for _, kind := range []owner{participant, subscriber} {
		sudah := map[any]bool{}
		for i := range 3 {
			repo := &stub{}
			values := map[string]any{"id_peserta": "UID132420210819130803", "id_langganan": "42", "id_berita_paket": "3", "id_price": json.Number("4")}
			if _, err := NewService(repo).Store(context.Background(), kind, values, now.Add(time.Duration(i)*time.Millisecond)); err != nil {
				t.Fatal(err)
			}
			kode, _ := repo.values["invoice"].(string)
			if sudah[kode] || !strings.HasPrefix(kode, "PB261203") || !strings.HasSuffix(kode, "0304BRTIL") || len(kode) > 50 { // kolomnya VARCHAR(50)
				t.Errorf("invoice %q", kode)
			}
			sudah[kode] = true
		}
	}
	repo := &stub{}
	NewService(repo).Store(context.Background(), participant, map[string]any{"invoice": "INV-7"}, now)
	if repo.values["invoice"] != "INV-7" {
		t.Errorf("invoice dari klien diganti: %v", repo.values)
	}
}
