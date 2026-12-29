package laporan

import (
	"context"
	"net/http/httptest"
	"testing"

	"api-investalearning-go/internal/row"
)

type repoPalsu struct {
	Repository
	berjalan int64
	saring   Saring
}

func (r *repoPalsu) DaftarTryout(_ context.Context, _ int, f Saring) (row.Page, error) {
	r.saring = f
	return row.Page{Data: []row.Row{{"noujian": "U1", "status": "AKTIF"}, {"noujian": "U2", "status": "SELESAI"}}}, nil
}
func (r *repoPalsu) Jawaban(context.Context, []string) ([]row.Row, error) {
	return []row.Row{
		{"noujian": "U1", "jawab": "A", "kunci": "A"},
		{"noujian": "U2", "jawab": "A", "kunci": "A"},
		{"noujian": "U2", "jawab": nil, "kunci": nil},
	}, nil
}
func (r *repoPalsu) SoalTryout(context.Context, Paket) ([]row.Row, error) {
	return []row.Row{{"kd_soal": "S1", "kunci": "A"}}, nil
}
func (r *repoPalsu) JumlahTryout(context.Context, Paket) (int64, error)       { return 1, nil }
func (r *repoPalsu) JumlahBerjalan(context.Context, Paket) (int64, error)     { return r.berjalan, nil }
func (r *repoPalsu) JawabanPerSoal(context.Context, Paket) ([]row.Row, error) { return nil, nil }

func TestDaftarTryoutMenyembunyikanKunci(t *testing.T) {
	p, err := NewService(&repoPalsu{}).DaftarTryout(context.Background(), 1, Saring{})
	if err != nil {
		t.Fatal(err)
	}
	berjalan, selesai := p.Data[0]["nilai"].([]row.Row), p.Data[1]["nilai"].([]row.Row)
	if kunci, ada := berjalan[0]["kunci"].(row.Row)["kunci"]; kunci != nil || !ada || berjalan[0]["jawaban"] != 1 {
		t.Errorf("tryout berjalan: %v", berjalan)
	}
	if selesai[0]["kunci"].(row.Row)["kunci"] != "A" || selesai[0]["jawaban"] != 1 {
		t.Errorf("tryout selesai: %v", selesai)
	}
	if selesai[1]["jawaban"] != 0 {
		t.Error("jawaban kosong dengan kunci NULL dihitung benar")
	}
	if _, ada := p.Data[0]["status"]; ada {
		t.Error("status ikut dikirim")
	}
}

func TestSaringanDaftarTryoutDariQuery(t *testing.T) {
	for query, want := range map[string]Saring{
		"": {},
		"?q=siti&jenis_ujian=1&kelas=I&urut=-nama": {Kata: "siti", JenisUjian: "1", Kelas: "I", Urut: "-nama"},
	} {
		repo := &repoPalsu{}
		r := httptest.NewRequest("GET", "/api/migrasi/admin/hasil/ujian/tampil/1"+query, nil)
		if err := NewHandler(NewService(repo)).tampilHasilUjian(httptest.NewRecorder(), r); err != nil || repo.saring != want {
			t.Errorf("%q: %+v (%v)", query, repo.saring, err)
		}
	}
}

func TestSoalTryoutMenyembunyikanKunci(t *testing.T) {
	for berjalan, want := range map[int64]any{0: "A", 1: nil} {
		soal, err := NewService(&repoPalsu{berjalan: berjalan}).SoalTryout(context.Background(), Paket{})
		if err != nil || soal[0]["kunci"] != want {
			t.Errorf("%d berjalan: %v (%v)", berjalan, soal, err)
		}
	}
}

func TestAnalisaTopik(t *testing.T) {
	hasil := analisaTopik([]row.Row{
		{"noujian": "U1", "ujianke": int64(2), "topik": "ABC", "jumlah": int64(5), "betul": 3.0},
		{"noujian": "U2", "ujianke": int64(0), "topik": "ABC", "jumlah": int64(5), "betul": 1.0},
	})
	baris := func(i int) []any { return hasil[i]["table"].(row.Row)["data"].([]any)[0].([]any) }
	if b := baris(0); b[2] != int64(5) || b[3] != 1.5 || b[4] != 3.0 {
		t.Errorf("nilai per topik: %v", b)
	}
	if b := baris(1); b[3] != nil || b[4] != 1.0 {
		t.Errorf("ujianke 0: %v", b)
	}
	grafik := hasil[0]["chart"].(row.Row)["data"].([]row.Row)
	if grafik[0]["values"].([]any)[0].(row.Row)["y"] != 1.5 || grafik[1]["values"].([]any)[0].(row.Row)["y"] != 3.0 {
		t.Errorf("grafik: %v", grafik)
	}
	if _, ada := hasil[0]["betul"]; ada {
		t.Error("kolom bantu ikut dikirim")
	}
}
