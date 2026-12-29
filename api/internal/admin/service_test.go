package admin

import (
	"context"
	"reflect"
	"testing"

	"api-investalearning-go/internal/row"
)

type repoPalsu struct {
	Repository
	guru    []row.Row
	ditulis Kolom
}

func (r *repoPalsu) ListGuru(context.Context, string) ([]row.Row, error) { return r.guru, nil }
func (r *repoPalsu) UpdateGuru(_ context.Context, _ string, g Kolom) error {
	r.ditulis = g
	return nil
}
func (r *repoPalsu) MaxKode(context.Context) (int, error) { return 99, nil }
func (r *repoPalsu) ListAnggota(context.Context, string, bool) ([]row.Row, error) {
	return []row.Row{{"uid": "A"}, {"uid": "B"}}, nil
}
func (r *repoPalsu) ListTopik(context.Context) ([]string, error) { return []string{"X01", "X02"}, nil }
func (r *repoPalsu) ListBenar(context.Context, []string) ([]row.Row, error) {
	return []row.Row{
		{"uid": "A", "noujian": "1", "topik": "X01", "jumlah": int64(2)},
		{"uid": "A", "noujian": "2", "topik": "X01", "jumlah": int64(1)},
		{"uid": "A", "noujian": "2", "topik": "X02", "jumlah": int64(4)},
	}, nil
}

func TestLogin(t *testing.T) {
	for _, c := range []struct {
		user, simpan, kirim string
		jumlah              int
	}{{"u", "p", "p", 1}, {"u", "p", "P", 0}, {"u", "", "", 0}, {"", "p", "p", 0}} {
		s := NewService(&repoPalsu{guru: []row.Row{{"idg": "PDG001", "passg": c.simpan}}})
		akun, n, err := s.Login(context.Background(), c.user, c.kirim)
		if err != nil || n != c.jumlah || (akun != nil) != (n > 0) || akun["passg"] != nil {
			t.Errorf("%+v: jumlah %d", c, n)
		}
	}
}

func TestSimpan(t *testing.T) {
	ctx := context.Background()
	repo := &repoPalsu{guru: []row.Row{{"idg": "PDG001"}}}
	s := NewService(repo)
	for _, kosong := range []any{nil, ""} { // dari body menjadi nil, dari query string tetap ""
		if tetap, err := s.Simpan(ctx, false, Kolom{"idg": "PDG001", "userg": "u", "passg": kosong}); err != nil || !tetap {
			t.Fatalf("edit tanpa ganti username: %v", err)
		}
		if _, ada := repo.ditulis["passg"]; ada {
			t.Errorf("password %#v ikut ditulis", kosong)
		}
	}
	repo.ditulis = nil
	for _, baru := range []bool{true, false} {
		if _, err := s.Simpan(ctx, baru, Kolom{"idg": "PDG002", "userg": "u", "passg": "x"}); err != ErrUsernameTerisi || repo.ditulis != nil {
			t.Errorf("username akun lain: %v", err)
		}
	}
	if kode, _ := s.KodeBaru(ctx); kode != "PDG100" {
		t.Errorf("kode %s", kode)
	}
}

func TestMateriTopik(t *testing.T) {
	_, peserta, err := NewService(&repoPalsu{}).MateriTopik(context.Background(), "PDG001")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(peserta[0]["kd_soal_statis"], []int{3, 4}) || peserta[0]["total_nilai"] != 7 {
		t.Errorf("nilai A: %v", peserta[0])
	}
	if !reflect.DeepEqual(peserta[1]["kd_soal_statis"], []int{0, 0}) || peserta[1]["total_nilai"] != 0 {
		t.Errorf("nilai B: %v", peserta[1])
	}
}
