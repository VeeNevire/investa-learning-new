package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"api-investalearning-go/internal/httpx"
)

// Handler membaca request, memanggil Service, dan menulis JSON.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register mendaftarkan route modul auth.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("POST /api/migrasi/login/registrasi", h.registrasi)
	r.Handle("POST /api/migrasi/login/login_api", h.login)
	r.Handle("POST /api/migrasi/login/logOut", h.logout)
	r.Handle("POST /api/migrasi/login/registrasi_berita", h.registrasiBerita)
	r.Handle("GET /api/migrasi/login/get_paket", h.listPaket)
	r.Handle("POST /api/migrasi/login/login_berita_api", h.loginBerita)
	r.Handle("POST /api/migrasi/login/reset-password", h.mintaReset)
	r.Handle("POST /api/migrasi/login/change-password", h.ubahPassword)
}

// wajibIsi menolak input yang tidak dikirim atau kosong.
func wajibIsi(in httpx.Input, message string, keys ...string) error {
	for _, k := range keys {
		if in.Str(k) == "" {
			return httpx.Fail(http.StatusBadRequest, message)
		}
	}
	return nil
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	waktu := in.Pick(map[string]string{"start_time": "WaktuMulai", "end_time": "WaktuEnd", "IP": "ip"})
	out, err := h.svc.Login(r.Context(), in.Str("username"), in.Str("password"), waktu)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if in.Str("endtime") == "" {
		return httpx.NoContent(w)
	}
	if _, err := httpx.ID(in.Str("id")); err != nil {
		return err
	}
	err = h.svc.UpdateWaktu(r.Context(), in.Str("id"), in.Pick(map[string]string{
		"end_time": "endtime", "start_time": "startime", "waktu": "waktu", "jam": "jam", "menit": "menit", "detik": "detik",
	}))
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) registrasi(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "Username dan password wajib diisi", "userid", "password"); err != nil {
		return err
	}
	err = h.svc.Registrasi(r.Context(), in.Pick(map[string]string{
		"nama": "nama", "kelamin": "kelamin", "institusi": "institusi", "profesi": "profesi", "alamat": "alamat",
		"tgl_lahir": "tgl", "telepon": "telepon", "email": "email", "kelas_temp": "kelas_temp",
		"jenis_ujian_temp": "jenis", "jenis_ujian": "jenis", "verification": "verification",
		"userid": "userid", "password": "password",
	}), time.Now())
	switch {
	case errors.Is(err, ErrUsernameTerisi):
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 201, "title": err.Error()})
	case errors.Is(err, ErrUIDGanda):
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 201, "title": err.Error(), "data": in.Pick(map[string]string{
			"nama": "nama", "kelamin": "kelamin", "institusi": "institusi", "profesi": "profesi", "alamat": "alamat", "tgl": "tgl",
			"statusaktif": "statusaktif", "telepon": "telepon", "email": "email", "jenis": "jenis", "kelas": "kelas",
			"kelas_temp": "kelas_temp", "userid": "userid",
		})})
	case err != nil: // status HTTP tetap 200 seperti API lama, tetapi tanpa rincian SQL
		slog.Error("registrasi gagal", "err", err)
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 500, "title": "error query"})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "title": "data telah disimpan"})
}

func (h *Handler) registrasiBerita(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "Username dan password wajib diisi", "userid", "password"); err != nil {
		return err
	}
	out, err := h.svc.RegistrasiBerita(r.Context(), in.Pick(map[string]string{
		"nama": "nama", "pekerjaan": "pekerjaan", "institusi": "institusi", "no_telp": "telepon", "email": "email",
		"verification": "verification", "username": "userid", "password": "password",
	}), in.Str("status") == "gratis", in["paket"], time.Now())
	switch {
	case errors.Is(err, ErrUsernameTerisi):
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 201, "title": err.Error()})
	case errors.Is(err, ErrPaketTidakAda):
		return httpx.Fail(http.StatusBadRequest, err.Error())
	case err != nil:
		return err
	}
	return httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) listPaket(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListPaket(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) loginBerita(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("username", "password"); err != nil {
		return err
	}
	out, err := h.svc.LoginBerita(r.Context(), in.Str("username"), in.Str("password"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) mintaReset(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "user and email required", "username", "email", "akun"); err != nil {
		return err
	}
	akun := Pelanggan
	if in.Str("akun") == "peserta" {
		akun = Peserta
	}
	key, err := h.svc.MintaReset(r.Context(), akun, in.Str("username"), in.Str("email"), time.Now())
	if errors.Is(err, ErrAkunTidakAda) {
		return httpx.Fail(http.StatusBadRequest, err.Error())
	}
	if err != nil {
		return err
	}
	// Token dan tautannya hanya ada di email.
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "data": httpx.M{"key": key}})
}

func (h *Handler) ubahPassword(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "Missing required data", "key", "verification", "password"); err != nil {
		return err
	}
	err = h.svc.UbahPassword(r.Context(), in.Str("key"), in.Str("verification"), in.Str("password"), time.Now())
	if errors.Is(err, ErrTokenSalah) {
		return httpx.Fail(http.StatusBadRequest, err.Error())
	}
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "message": "Password Changed"})
}
