// Package auth: Login, registrasi, logout, reset password.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

const (
	hargaGratis = 5 // berita_price.id_price untuk langganan gratis
	umurToken   = time.Hour

	Peserta   Akun = "p"
	Pelanggan Akun = "l"
)

var (
	ErrPaketTidakAda  = errors.New("Paket tidak ditemukan")
	ErrAkunTidakAda   = errors.New("Account not found")
	ErrTokenSalah     = errors.New("Tautan reset password tidak berlaku atau sudah kedaluwarsa")
	ErrUsernameTerisi = errors.New("User Telah Terdaftar")
	ErrUIDGanda       = errors.New("Duplicate UID please call development")
)

// Akun adalah jenis akun yang bisa mereset password.
type Akun string

// Kolom memetakan nama kolom ke nilainya. Nilai nil berarti NULL.
type Kolom = map[string]any

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	// ListAkun mengembalikan peserta lalu koordinator dengan username itu, beserta kolom password.
	ListAkun(ctx context.Context, username string) ([]row.Row, error)
	InsertWaktu(ctx context.Context, waktu Kolom) (int64, error)
	UpdateWaktu(ctx context.Context, id string, waktu Kolom) error

	CountPeserta(ctx context.Context) (int64, error)
	PesertaAda(ctx context.Context, kolom, nilai string) (bool, error)
	InsertPeserta(ctx context.Context, peserta Kolom) error
	// NamaPilihan mengembalikan nama jenis ujian dan nama kelas, "" jika tidak ada.
	NamaPilihan(ctx context.Context, jenisUjian, kelas string) (string, string, error)

	ListPaket(ctx context.Context) ([]row.Row, error)
	FindPaket(ctx context.Context, idPrice any) (row.Row, error)
	ListPelanggan(ctx context.Context, username string) ([]row.Row, error)
	FindEditor(ctx context.Context, username string) (row.Row, error)
	LastOrder(ctx context.Context, idLangganan any) (row.Row, error)
	// InsertPelanggan menyimpan pelanggan, order, dan tagihannya dalam satu transaksi.
	InsertPelanggan(ctx context.Context, pelanggan Kolom, order func(id int64) (order, deal Kolom)) error

	// FindReset mencari akun aktif; kolomnya key, username, email, password. Nil jika tidak ada.
	FindReset(ctx context.Context, akun Akun, username, email string) (row.Row, error)
	// FindPassword mengembalikan password akun aktif; false jika akunnya tidak ada.
	FindPassword(ctx context.Context, akun Akun, key string) (string, bool, error)
	// GantiPassword hanya berhasil jika passwordnya masih sama dengan lama.
	GantiPassword(ctx context.Context, akun Akun, key, lama, baru string) (bool, error)
}

// Mailer mengirim email dari template.
type Mailer interface {
	Send(ctx context.Context, to, subject, template string, data map[string]any) error
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
	mail    Mailer
	appKey  []byte
	siteURL string
}

func NewService(repo Repository, mail Mailer, appKey, siteURL string) *Service {
	return &Service{Repository: repo, mail: mail, appKey: []byte(appKey), siteURL: strings.TrimRight(siteURL, "/") + "/"}
}

// cocok membandingkan password apa adanya; klien sudah mengirimnya sebagai MD5.
// Password kosong tidak pernah cocok, juga dengan akun yang passwordnya NULL.
func cocok(akun row.Row, password string) bool {
	return password != "" && subtle.ConstantTimeCompare([]byte(akun.Str("password")), []byte(password)) == 1
}

// Login mencatat waktu belajar 15 menit untuk setiap login yang berhasil.
func (s *Service) Login(ctx context.Context, username, password string, waktu Kolom) (map[string]any, error) {
	var daftar []row.Row
	if username != "" {
		var err error
		if daftar, err = s.ListAkun(ctx, username); err != nil {
			return nil, err
		}
	}
	if len(daftar) == 0 {
		return map[string]any{"status": 201, "data": "Akun Belum Terdaftar", "count": []any{}}, nil
	}
	if daftar[0].Str("statusaktif") != "YES" {
		return map[string]any{"status": 204, "data": "Akun Belum Di Aktifkan", "count": 0}, nil
	}
	for _, akun := range daftar {
		if akun.Str("stt") == "peserta" && akun.Str("statusaktif") != "YES" || !cocok(akun, password) {
			continue
		}
		waktu["uid"], waktu["waktu"] = akun["uid"], "0 jam, 15 menit, 0 detik"
		waktu["jam"], waktu["menit"], waktu["detik"] = 0, 15, 0
		id, err := s.InsertWaktu(ctx, waktu)
		if err != nil {
			return nil, err
		}
		return map[string]any{"status": 200, "data": akun.Drop("password", "statusaktif"), "count": 1, "id_waktu": id}, nil
	}
	return map[string]any{"status": 500, "data": "Username Dan Password Salah", "count": 0}, nil
}

// kirim mencatat email yang gagal tanpa menggagalkan permintaan, karena akunnya sudah tersimpan.
func (s *Service) kirim(ctx context.Context, to, template string, data map[string]any) {
	if err := s.mail.Send(ctx, to, "Investalearning Account Activation", template, data); err != nil {
		slog.Error("email registrasi gagal", "template", template, "err", err)
	}
}

// Registrasi membuat peserta yang belum aktif, dengan kelas I sampai admin menyetujui kelas pilihannya.
func (s *Service) Registrasi(ctx context.Context, peserta Kolom, now time.Time) error {
	userid := teks(peserta["userid"])
	ada, err := s.PesertaAda(ctx, "userid", userid)
	if err != nil {
		return err
	}
	if ada {
		return ErrUsernameTerisi
	}
	jumlah, err := s.CountPeserta(ctx)
	if err != nil {
		return err
	}
	uid := fmt.Sprintf("UID%d%s", jumlah+16, now.Format("2006012150405"))
	if ada, err = s.PesertaAda(ctx, "uid", uid); err != nil {
		return err
	}
	if ada {
		return ErrUIDGanda
	}
	peserta["uid"], peserta["tgl_daftar"] = uid, now
	peserta["statusaktif"], peserta["kelas"] = "NO", "I"
	if err := s.InsertPeserta(ctx, peserta); err != nil {
		return err
	}

	jenis, kelas, err := s.NamaPilihan(ctx, teks(peserta["jenis_ujian"]), teks(peserta["kelas_temp"]))
	if err != nil {
		slog.Error("nama jenis ujian untuk email gagal dibaca", "err", err)
	}
	s.kirim(ctx, teks(peserta["email"]), "registrasi", map[string]any{
		"nama": teks(peserta["nama"]), "kelamin": map[string]string{"P": "Pria", "W": "Wanita"}[teks(peserta["kelamin"])],
		"institusi": teks(peserta["institusi"]), "alamat": teks(peserta["alamat"]), "telepon": teks(peserta["telepon"]),
		"email": teks(peserta["email"]), "jenis": jenis, "kelas": kelas, "uid": uid, "userid": userid,
	})
	return nil
}

func teks(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// RegistrasiBerita mendaftarkan pelanggan berita. Paket gratis langsung aktif, selain itu menunggu pembayaran.
func (s *Service) RegistrasiBerita(ctx context.Context, pelanggan Kolom, gratis bool, idPrice any, now time.Time) (map[string]any, error) {
	username := teks(pelanggan["username"])
	lama, err := s.ListPelanggan(ctx, username)
	if err != nil {
		return nil, err
	}
	editor, err := s.FindEditor(ctx, username)
	if err != nil {
		return nil, err
	}
	if len(lama) > 0 || editor != nil {
		return nil, ErrUsernameTerisi
	}
	if gratis {
		idPrice = hargaGratis
	}
	paket, err := s.FindPaket(ctx, idPrice)
	if err != nil {
		return nil, err
	}
	if paket == nil {
		return nil, ErrPaketTidakAda
	}

	pelanggan["created_at"] = now
	err = s.InsertPelanggan(ctx, pelanggan, func(id int64) (Kolom, Kolom) {
		invoice := fmt.Sprintf("PB%s%d0010%s0%sBRTIL", now.Format("060102"), id, paket.Str("id_berita_paket"), paket.Str("id_price"))
		order := Kolom{
			"invoice": invoice, "id_langganan": id, "id_berita_paket": paket["id_berita_paket"], "id_price": paket["id_price"],
			"created_at": now, "updated_at": now,
		}
		if gratis {
			order["tab_order"], order["status_order"] = "selesai", "approved"
			order["expired"] = now.Add(time.Duration(masaAktif(paket)) * 24 * time.Hour)
		} else {
			order["tanggal_order"] = now
		}
		return order, Kolom{
			"invoice": invoice, "price": paket["price"], "total_payment": paket["price"], "created_at": now, "updated_at": now,
		}
	})
	if err != nil {
		return nil, err
	}

	data := map[string]any{
		"nama": pelanggan["nama"], "institusi": pelanggan["institusi"], "telepon": pelanggan["no_telp"],
		"pekerjaan": pelanggan["pekerjaan"], "email": pelanggan["email"], "username": pelanggan["username"],
	}
	status, template := 200, "registrasi_gratis"
	if !gratis {
		status, template = 300, "registrasi_berbayar"
		for _, k := range []string{"nama_paket", "duration", "type", "price"} {
			data[k] = paket[k]
		}
	}
	isi := map[string]any{}
	for k, v := range data {
		isi[k] = teks(v)
	}
	s.kirim(ctx, teks(pelanggan["email"]), template, isi)
	return map[string]any{"status": status, "title": "data telah disimpan", "data": data}, nil
}

// masaAktif mengembalikan lama paket dalam hari.
func masaAktif(paket row.Row) int {
	kali, ok := map[string]int{"hari": 1, "minggu": 7, "bulan": 30, "tahun": 365}[paket.Str("type")]
	if !ok {
		return 1
	}
	return paket.Int("duration") * kali
}

// LoginBerita mendahulukan pelanggan; editor hanya diperiksa jika username-nya bukan pelanggan.
func (s *Service) LoginBerita(ctx context.Context, username, password string) (map[string]any, error) {
	salah := map[string]any{"status": 300, "data": "Password yang anda masukkan salah"}
	tidakAda := map[string]any{"status": 400, "data": "Username yang anda masukkan salah"}
	if username == "" {
		return tidakAda, nil
	}
	pelanggan, err := s.ListPelanggan(ctx, username)
	if err != nil {
		return nil, err
	}
	for _, p := range pelanggan {
		if !cocok(p, password) {
			continue
		}
		order, err := s.LastOrder(ctx, p["id_langganan"])
		if err != nil {
			return nil, err
		}
		out := map[string]any{"status": 200, "data": p.Drop("password", "verification"), "berbayar": false, "paket": []any{}}
		if order != nil {
			order["expired"] = moment.Format(order["expired"], moment.LL)
			out["berbayar"], out["paket"] = order["status_order"] == "approved", order
		}
		return out, nil
	}
	if len(pelanggan) > 0 {
		return salah, nil
	}

	editor, err := s.FindEditor(ctx, username)
	switch {
	case err != nil:
		return nil, err
	case editor == nil:
		return tidakAda, nil
	case !cocok(editor, password):
		return salah, nil
	case editor["statusaktif"] != "true":
		return map[string]any{"status": 400, "data": "Akun anda belum aktif, silahkan hubungi admin untuk mengaktifkan akun"}, nil
	}
	return map[string]any{"status": 205, "data": editor.Drop("password")}, nil
}

// MintaReset mengirim tautan reset ke email yang tersimpan dan mengembalikan key akunnya.
func (s *Service) MintaReset(ctx context.Context, akun Akun, username, email string, now time.Time) (any, error) {
	data, err := s.FindReset(ctx, akun, username, email)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, ErrAkunTidakAda
	}
	key := data.Str("key")
	q := "verification=" + s.token(akun, key, data.Str("password"), now.Add(umurToken).Unix()) + "&key=" + url.QueryEscape(key)
	return data["key"], s.mail.Send(ctx, data.Str("email"), "Investalearning Reset Password", "reset", map[string]any{
		"username": data.Str("username"), "link": s.siteURL + "login/change-password?" + q,
	})
}

// token berbentuk <jenis akun>.<kedaluwarsa>.<tanda tangan>. Password saat ini ikut ditandatangani,
// sehingga token mati sendiri setelah dipakai.
func (s *Service) token(akun Akun, key, password string, exp int64) string {
	mac := hmac.New(sha256.New, s.appKey)
	fmt.Fprintf(mac, "reset-password %q %q %d %q", akun, key, exp, password)
	return fmt.Sprintf("%s.%d.%s", akun, exp, base64.RawURLEncoding.EncodeToString(mac.Sum(nil)))
}

// UbahPassword mengembalikan ErrTokenSalah untuk token palsu, kedaluwarsa, sudah dipakai, atau milik akun lain.
func (s *Service) UbahPassword(ctx context.Context, key, token, password string, now time.Time) error {
	jenis, sisa, _ := strings.Cut(token, ".")
	waktu, _, _ := strings.Cut(sisa, ".")
	exp, err := strconv.ParseInt(waktu, 10, 64)
	akun := Akun(jenis)
	if err != nil || now.Unix() > exp || (akun != Peserta && akun != Pelanggan) {
		return ErrTokenSalah
	}
	lama, ada, err := s.FindPassword(ctx, akun, key)
	if err != nil {
		return err
	}
	if !ada || !hmac.Equal([]byte(token), []byte(s.token(akun, key, lama, exp))) {
		return ErrTokenSalah
	}
	diganti, err := s.GantiPassword(ctx, akun, key, lama, password)
	if err == nil && !diganti {
		return ErrTokenSalah
	}
	return err
}
