package banksoal

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

type repoPalsu struct {
	Repository
	max     int
	ada     bool
	ditulis Kolom
}

func (r *repoPalsu) MaxSoal(context.Context) (int, error)         { return r.max, nil }
func (r *repoPalsu) MaxPelajaran(context.Context) (int, error)    { return r.max, nil }
func (r *repoPalsu) MaxPaket(context.Context, Tabel) (int, error) { return r.max, nil }
func (r *repoPalsu) InsertSoal(_ context.Context, s Kolom) error  { r.ditulis = s; return nil }
func (r *repoPalsu) AdaDiPaket(context.Context, Tabel, Paket, string) (bool, error) {
	return r.ada, nil
}
func (r *repoPalsu) InsertIsiPaket(_ context.Context, _ Tabel, isi Kolom) error {
	r.ditulis = isi
	return nil
}
func (r *repoPalsu) ListIsiPaket(context.Context, Tabel, Paket) ([]row.Row, error) {
	return []row.Row{{"kd_soal": "U1"}, {"kd_soal": "U2"}}, nil
}
func (r *repoPalsu) LengkapSoal(context.Context, []string) (map[string]row.Row, error) {
	return map[string]row.Row{"U1": {"kunci": "A"}}, nil
}

func TestTabelDariKlien(t *testing.T) {
	for nama, sah := range map[string]bool{
		"soal_latihan": true, "soal_ujian": true, "": false, "peserta": false, "soal_ujian; DROP TABLE soal": false,
	} {
		if _, ok := TabelSah(nama); ok != sah {
			t.Errorf("%q: %v", nama, ok)
		}
	}
}

func TestKodeBerikutnya(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		max                    int
		soal, paket, pelajaran string
	}{{0, "U00001", "L000000001", "P001"}, {99, "U00100", "L000000100", "P100"}, {9999, "U10000", "L000010000", "P10000"}} {
		repo := &repoPalsu{max: c.max}
		s := NewService(repo)
		if err := s.TambahSoal(ctx, Kolom{}); err != nil || repo.ditulis["kd_soal"] != c.soal || repo.ditulis["pil_e"] != "" {
			t.Errorf("soal: %v %v", repo.ditulis, err)
		}
		if err := s.TambahKePaket(ctx, Latihan, Paket{}, "U1", Kolom{}, time.Now()); err != nil || repo.ditulis["kd_soal_latihan"] != c.paket {
			t.Errorf("paket: %v %v", repo.ditulis, err)
		}
		if kode, _ := s.KodePelajaranBaru(ctx); kode != c.pelajaran {
			t.Errorf("pelajaran: %s", kode)
		}
	}
	repo := &repoPalsu{ada: true}
	if err := NewService(repo).TambahKePaket(ctx, Tryout, Paket{}, "U1", Kolom{}, time.Now()); err != nil || repo.ditulis != nil {
		t.Error("soal yang sudah ada di paket ditulis lagi")
	}
}

func TestEksporPaketSoalHilang(t *testing.T) {
	isi, err := NewService(&repoPalsu{}).EksporPaket(context.Background(), Latihan, Paket{})
	if err != nil || isi[0]["Soal"] == nil || isi[1]["Soal"] != nil {
		t.Errorf("%v %v", isi, err)
	}
}

func (r *repoPalsu) DeletePaket(_ context.Context, t Tabel, _ Paket) error {
	r.ditulis = Kolom{"tabel": t}
	return nil
}
func (r *repoPalsu) DeleteDariPaket(_ context.Context, t Tabel, _ string) (int64, error) {
	r.ditulis = Kolom{"tabel": t}
	return 1, nil
}

func TestUbahPaketWajibMenyebutTabel(t *testing.T) {
	const dasar = "/api/migrasi/admin/data/soal/"
	const paket = "?pelajaran=P001&jenis=1&kelas=I&kd_soal=U00001&table="
	for table, want := range map[string]any{"": nil, "soal_latihan": nil, "ujian": nil, "latihan": Latihan, "tryout": Tryout} {
		for _, c := range []struct{ method, path string }{
			{"POST", "DeleteSoal" + paket + table}, {"POST", "tambahSoal" + paket + table}, {"GET", "HapusSoal/" + table + "/U00001"},
		} {
			repo := &repoPalsu{}
			router := httpx.NewRouter()
			NewHandler(NewService(repo)).Register(router)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(c.method, dasar+c.path, nil))
			if (want == nil) != (repo.ditulis == nil) || want == nil && table != "" && w.Code != 400 {
				t.Errorf("%s: %d, menulis %v", c.path, w.Code, repo.ditulis)
			}
			if tabel, ada := repo.ditulis["tabel"]; ada && tabel != want {
				t.Errorf("%s: tabel %v", c.path, tabel)
			}
		}
	}
}
