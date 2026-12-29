package ujian

import (
	"context"
	"errors"
	"testing"
	"time"

	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
)

var ctx = context.Background()

// palsu adalah Repository di memori untuk satu nomor ujian.
type palsu struct {
	Repository
	ujian    *model.Ujian
	riwayat  []row.Row // urut dari yang terbaru
	max      int
	hasil    row.Row
	detail   []string
	paket    []string
	soal     []row.Row
	jawaban  []Jawaban
	benar    int
	ditulis  []string
	jumlahDi int64
}

func (p *palsu) LastUjian(_ context.Context, where Kolom) (row.Row, error) {
	for _, u := range p.riwayat {
		cocok := true
		for k, v := range where {
			cocok = cocok && u[k] == v
		}
		if cocok {
			return u, nil
		}
	}
	return nil, nil
}
func (p *palsu) FindUjian(context.Context, string) (*model.Ujian, error) { return p.ujian, nil }
func (p *palsu) MaxNomor(context.Context) (int, error)                   { return p.max, nil }
func (p *palsu) FindHasil(context.Context, string) (row.Row, error)      { return p.hasil, nil }
func (p *palsu) FindWaktu(context.Context, Kolom) (row.Row, error)       { return nil, nil }
func (p *palsu) CountSoal(context.Context, Kolom) (int64, error)         { return int64(len(p.paket)), nil }
func (p *palsu) RandomSoal(context.Context, Kolom) ([]string, error)     { return p.paket, nil }
func (p *palsu) CountDetail(context.Context, string) (int64, error)      { return int64(len(p.detail)), nil }
func (p *palsu) ListJawaban(context.Context, string) ([]Jawaban, error)  { return p.jawaban, nil }
func (p *palsu) ListSoal(context.Context, string, bool) ([]row.Row, error) {
	return p.soal, nil
}
func (p *palsu) LockUjian(_ context.Context, _ string, fn func(Repository) error) error { return fn(p) }
func (p *palsu) InsertUjian(context.Context, Kolom) error {
	p.ditulis = append(p.ditulis, "ujian")
	return nil
}
func (p *palsu) InsertDetail(_ context.Context, _ string, kd []string) error {
	p.ditulis, p.detail = append(p.ditulis, "detail"), kd
	return nil
}
func (p *palsu) InsertHasil(_ context.Context, _ string, n int64, _ any) error {
	p.ditulis, p.jumlahDi = append(p.ditulis, "hasil"), n
	return nil
}
func (p *palsu) UpdateJawaban(context.Context, string, string, any) error {
	p.ditulis = append(p.ditulis, "jawaban")
	return nil
}
func (p *palsu) SaveHasil(_ context.Context, _ string, _ any, benar int) error {
	p.ditulis, p.benar = append(p.ditulis, "nilai"), benar
	return nil
}

func TestNomorBerikutnya(t *testing.T) {
	for max, want := range map[int]string{0: "U00001", 8999: "U09000", 9999: "U10000", 12586: "U12587", 99999: "U100000"} {
		got, err := NewService(&palsu{max: max}).nomor(ctx, Kolom{})
		if got != want || err != nil {
			t.Errorf("setelah %d: dapat %s (%v), harusnya %s", max, got, err, want)
		}
	}
}

func TestMulai(t *testing.T) {
	uid, soal := "UID1", []string{"S1", "S2"}
	milikUID1 := &model.Ujian{UID: &uid}
	for nama, c := range map[string]struct {
		repo   palsu
		ujian  Kolom
		err    error
		tulis  int
		jumlah int64
	}{
		"ujian baru":                {palsu{paket: soal}, Kolom{"uid": "UID1"}, nil, 3, 2},
		"sudah lengkap":             {palsu{paket: soal, ujian: milikUID1, detail: soal, hasil: row.Row{}}, Kolom{"uid": "uid1"}, nil, 0, 0},
		"terputus sebelum detail":   {palsu{paket: soal, ujian: milikUID1}, Kolom{"uid": "UID1"}, nil, 2, 2},
		"terputus sebelum hasil":    {palsu{ujian: milikUID1, detail: soal}, Kolom{"uid": "UID1"}, nil, 1, 2},
		"klien tidak mengirim uid":  {palsu{ujian: milikUID1, detail: soal, hasil: row.Row{}}, Kolom{}, nil, 0, 0},
		"nomor milik peserta lain":  {palsu{paket: soal, ujian: milikUID1}, Kolom{"uid": "UID2"}, ErrNomorDipakai, 0, 0},
		"nomor milik peserta, null": {palsu{paket: soal, ujian: milikUID1}, Kolom{"uid": nil}, ErrNomorDipakai, 0, 0},
	} {
		err := NewService(&c.repo).Mulai(ctx, "U1", c.ujian)
		if !errors.Is(err, c.err) || len(c.repo.ditulis) != c.tulis || c.repo.jumlahDi != c.jumlah {
			t.Errorf("%s: err %v, menulis %v, jumlah_soal %d", nama, err, c.repo.ditulis, c.repo.jumlahDi)
		}
	}
}

func TestKunciHanyaDikirimSetelahSelesai(t *testing.T) {
	for _, c := range []struct {
		ujian  *model.Ujian
		dikrim bool
	}{
		{&model.Ujian{Jenis: "tryout", Status: "AKTIF"}, false},
		{&model.Ujian{Jenis: "tryout", Status: "SELESAI"}, true},
		{&model.Ujian{Jenis: "latihan", Status: "AKTIF"}, true},
		{nil, false}, // ada detail tanpa ujian: jenisnya tidak diketahui
	} {
		repo := &palsu{ujian: c.ujian, soal: []row.Row{{"soal": "x", "kunci": "A", "solusi": "karena"}}}
		rows, err := NewService(repo).SoalUjian(ctx, "U1", true)
		if err != nil || (rows[0]["kunci"] == "A") != c.dikrim || (rows[0]["solusi"] != nil) != c.dikrim || rows[0]["soal"] != "x" {
			t.Errorf("%+v: %v %v", c.ujian, rows, err)
		}
	}
}

func TestHitungHasil(t *testing.T) {
	a, b, kosong := "A", "B", ""
	repo := &palsu{jawaban: []Jawaban{{&a, &a}, {&b, &a}, {nil, &a}, {&kosong, &a}, {&b, &b}, {nil, nil}, {&kosong, &kosong}}}
	if err := NewService(repo).HitungHasil(ctx, "U1", selesai); err != nil || repo.benar != 2 {
		t.Errorf("benar %d (%v), harusnya 2", repo.benar, err)
	}
}

func TestStatusCekLatihan(t *testing.T) {
	ujian := func(jenis, status string, ke int) row.Row {
		return row.Row{"noujian": "U" + status, "jenis": jenis, "status": status, "ujianke": int64(ke)}
	}
	for nama, c := range map[string]struct {
		jenis            string
		riwayat          []row.Row
		web, mobile      string
		ujianke, ujianmo int
	}{
		"belum pernah":        {"tryout", nil, "start", "start", 1, 1},
		"latihan selesai":     {"latihan", []row.Row{ujian("latihan", selesai, 1)}, "view", "view", 2, 1},
		"tryout pertama":      {"tryout", []row.Row{ujian("tryout", selesai, 1)}, "view", "start", 2, 1},
		"tryout ketiga":       {"tryout", []row.Row{ujian("tryout", selesai, 3)}, "view", "view", 4, 3},
		"tryout keempat":      {"tryout", []row.Row{ujian("tryout", selesai, 4)}, "view", "view", 5, 3},
		"kedua masih dikerja": {"tryout", []row.Row{ujian("tryout", aktif, 2), ujian("tryout", selesai, 1)}, "view", "start", 2, 2},
	} {
		s := NewService(&palsu{riwayat: c.riwayat, hasil: row.Row{"nilai": 7}, max: 1})
		web, err := s.CekLatihan(ctx, Kolom{"jenis": c.jenis})
		if err != nil || web["status"] != c.web || web["ujianke"] != c.ujianke {
			t.Errorf("%s, web: %v %v", nama, web, err)
		}
		mobile, err := s.CekLatihanMobile(ctx, Kolom{"jenis": c.jenis}, time.Now())
		if err != nil || mobile["status"] != c.mobile || mobile["ujianke"] != c.ujianmo {
			t.Errorf("%s, mobile: %v %v", nama, mobile, err)
		}
	}
}

func TestUjianSelesaiTidakBisaDiubah(t *testing.T) {
	for _, c := range []struct {
		ujian                   string
		simpan, tutup, bukaLagi error
		tulis                   int
	}{
		{aktif, nil, nil, nil, 3},
		{selesai, ErrUjianSelesai, nil, ErrUjianSelesai, 0},
	} {
		repo := &palsu{ujian: &model.Ujian{Status: c.ujian}}
		s := NewService(repo)
		if err := s.SimpanJawaban(ctx, "U1", "S1", "A"); !errors.Is(err, c.simpan) {
			t.Errorf("%s, simpan jawaban: %v", c.ujian, err)
		}
		if err := s.HitungHasil(ctx, "U1", selesai); !errors.Is(err, c.tutup) {
			t.Errorf("%s, selesaikan: %v", c.ujian, err)
		}
		if err := s.HitungHasil(ctx, "U1", aktif); !errors.Is(err, c.bukaLagi) {
			t.Errorf("%s, buka lagi: %v", c.ujian, err)
		}
		if len(repo.ditulis) != c.tulis {
			t.Errorf("%s: menulis %v", c.ujian, repo.ditulis)
		}
	}
}
