package auth

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"api-investalearning-go/internal/row"
)

type repoPalsu struct {
	Repository
	akun     []row.Row
	password map[string]string // jenis akun + key ke password
	peserta  Kolom
	waktu    int
	order    Kolom
}

func (r *repoPalsu) ListAkun(context.Context, string) ([]row.Row, error) { return r.akun, nil }
func (r *repoPalsu) InsertWaktu(context.Context, Kolom) (int64, error)   { r.waktu++; return 9, nil }
func (r *repoPalsu) CountPeserta(context.Context) (int64, error)         { return 5, nil }
func (r *repoPalsu) PesertaAda(context.Context, string, string) (bool, error) {
	return false, nil
}
func (r *repoPalsu) InsertPeserta(_ context.Context, p Kolom) error { r.peserta = p; return nil }
func (r *repoPalsu) NamaPilihan(context.Context, string, string) (string, string, error) {
	return "WPPE", "Khusus A", nil
}
func (r *repoPalsu) ListPelanggan(context.Context, string) ([]row.Row, error) { return nil, nil }
func (r *repoPalsu) FindEditor(context.Context, string) (row.Row, error)      { return nil, nil }
func (r *repoPalsu) FindPaket(context.Context, any) (row.Row, error) {
	return row.Row{"id_price": int64(5), "id_berita_paket": int64(3), "duration": int64(2), "type": "bulan", "price": int64(0)}, nil
}
func (r *repoPalsu) InsertPelanggan(_ context.Context, _ Kolom, order func(int64) (Kolom, Kolom)) error {
	r.order, _ = order(77)
	return nil
}
func (r *repoPalsu) FindReset(_ context.Context, a Akun, _, _ string) (row.Row, error) {
	return row.Row{"key": "1", "username": "uji", "email": "uji@example.com", "password": r.password[string(a)+"1"]}, nil
}
func (r *repoPalsu) FindPassword(_ context.Context, a Akun, key string) (string, bool, error) {
	p, ok := r.password[string(a)+key]
	return p, ok, nil
}
func (r *repoPalsu) GantiPassword(_ context.Context, a Akun, key, lama, baru string) (bool, error) {
	if r.password[string(a)+key] != lama {
		return false, nil
	}
	r.password[string(a)+key] = baru
	return true, nil
}

type mailPalsu struct {
	data map[string]any
	err  error
}

func (m *mailPalsu) Send(_ context.Context, _, _, _ string, data map[string]any) error {
	m.data = data
	return m.err
}

const kunciUji = "kunci-uji-yang-panjangnya-32-huruf"

func TestTokenReset(t *testing.T) {
	ctx, now := context.Background(), time.Now()
	siapkan := func() (*Service, *repoPalsu, string) {
		repo := &repoPalsu{password: map[string]string{"p1": "lama", "l1": "lama", "p2": "lama"}}
		mail := &mailPalsu{}
		s := NewService(repo, mail, kunciUji, "https://example.com/")
		if _, err := s.MintaReset(ctx, Peserta, "uji", "uji@example.com", now); err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(mail.data["link"].(string))
		if err != nil || !strings.HasPrefix(u.String(), "https://example.com/login/change-password?verification=") {
			t.Fatalf("tautan salah: %v", u)
		}
		return s, repo, u.Query().Get("verification")
	}

	s, repo, tok := siapkan()
	if err := s.UbahPassword(ctx, "1", tok, "baru", now); err != nil || repo.password["p1"] != "baru" {
		t.Fatalf("token sah ditolak: %v", err)
	}
	if err := s.UbahPassword(ctx, "1", tok, "lagi", now); err != ErrTokenSalah {
		t.Error("token bisa dipakai dua kali")
	}

	s, repo, tok = siapkan()
	for nama, coba := range map[string]struct {
		key, tok string
		now      time.Time
	}{
		"akun lain":         {"2", tok, now},
		"jenis akun lain":   {"1", "l" + tok[1:], now},
		"kedaluwarsa":       {"1", tok, now.Add(umurToken + 2*time.Second)},
		"tanda tangan lain": {"1", tok[:len(tok)-3] + "---", now},
		"teks bebas":        {"1", "token-palsu", now},
	} {
		if err := s.UbahPassword(ctx, coba.key, coba.tok, "baru", coba.now); err != ErrTokenSalah {
			t.Errorf("%s: %v", nama, err)
		}
	}
	for k, p := range repo.password {
		if p != "lama" {
			t.Errorf("password %s berubah", k)
		}
	}
}

func TestLogin(t *testing.T) {
	akun := func(status, password string) []row.Row {
		return []row.Row{{"stt": "peserta", "uid": "UID1", "statusaktif": status, "password": password}}
	}
	for _, c := range []struct {
		nama, user, password string
		akun                 []row.Row
		status               int
	}{
		{"berhasil", "u", "p", akun("YES", "p"), 200},
		{"salah", "u", "x", akun("YES", "p"), 500},
		{"password kosong", "u", "", akun("YES", ""), 500},
		{"belum aktif", "u", "p", akun("NO", "p"), 204},
		{"username kosong", "", "p", akun("YES", "p"), 201},
	} {
		repo := &repoPalsu{akun: c.akun}
		out, err := NewService(repo, &mailPalsu{}, kunciUji, "").Login(context.Background(), c.user, c.password, Kolom{})
		if err != nil || out["status"] != c.status || (repo.waktu == 1) != (c.status == 200) {
			t.Errorf("%s: %v %v", c.nama, out["status"], err)
		}
		if data, ok := out["data"].(row.Row); ok && data["password"] != nil {
			t.Errorf("%s: password ikut terkirim", c.nama)
		}
	}
}

func TestRegistrasiTetapSuksesJikaEmailGagal(t *testing.T) {
	now := time.Date(2026, 3, 4, 15, 6, 7, 0, time.Local)
	repo, mail := &repoPalsu{}, &mailPalsu{err: context.DeadlineExceeded}
	s := NewService(repo, mail, kunciUji, "")
	if err := s.Registrasi(context.Background(), Kolom{"userid": "uji", "password": "rahasia"}, now); err != nil {
		t.Fatal(err)
	}
	if repo.peserta["uid"] != "UID212026034150607" || repo.peserta["statusaktif"] != "NO" {
		t.Errorf("uid atau status salah: %v", repo.peserta["uid"])
	}
	if _, err := s.RegistrasiBerita(context.Background(), Kolom{"username": "uji", "password": "rahasia"}, true, nil, now); err != nil {
		t.Fatal(err)
	}
	if repo.order["invoice"] != "PB260304770010305BRTIL" || !repo.order["expired"].(time.Time).Equal(now.Add(60*24*time.Hour)) {
		t.Errorf("order salah: %v", repo.order)
	}
	for k, v := range mail.data {
		if v == "rahasia" {
			t.Errorf("password ikut di email: %s", k)
		}
	}
}
