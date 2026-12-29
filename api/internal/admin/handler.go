package admin

import (
	"errors"
	"net/http"

	"api-investalearning-go/internal/httpx"
)

// Handler membaca request, memanggil Service, dan menulis JSON.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register mendaftarkan route modul admin.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("POST /api/migrasi/admin/login", h.login)
	r.Handle("GET /api/migrasi/admin/listAdmin/{page}", h.list)
	r.Handle("GET /api/migrasi/admin/detailAdmin", h.detail)
	r.Handle("GET /api/migrasi/admin/lastCode", h.lastCode)
	r.Handle("POST /api/migrasi/admin/updateStatus", h.updateStatus)
	r.Handle("POST /api/migrasi/admin/StoreAdmin", h.store)
	r.Handle("GET /api/migrasi/admin/DeleteAdmin/{id}", h.delete)
	r.Handle("GET /api/migrasi/admin/Store-guru/{id}/{idg}", h.storeKoordinasi)
	r.Handle("GET /api/migrasi/admin/Del-Detail-Peserta/{id}/{idg}", h.deleteKoordinasi)
	r.Handle("GET /api/migrasi/admin/filter", h.filter)

	r.Handle("GET /api/migrasi/home/koor/MateriTopik/{id}", h.materiTopik)
	r.Handle("GET /api/migrasi/home/koor/SumHasil/{id}", h.sumHasil)
	r.Handle("GET /api/migrasi/home/koor/vidcon", h.vidcon)
	r.Handle("GET /api/migrasi/home/koor/MateritopikDetail/{id}", h.materiTopikDetail)
}

func wajibIsi(in httpx.Input, keys ...string) error {
	for _, k := range keys {
		if in.Str(k) == "" {
			return httpx.Fail(http.StatusBadRequest, "Input "+k+" wajib diisi")
		}
	}
	return nil
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("username", "password"); err != nil {
		return err
	}
	akun, jumlah, err := h.svc.Login(r.Context(), in.Str("username"), in.Str("password"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"data": akun, "count": jumlah})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	page, err := h.svc.PageGuru(r.Context(), httpx.ParamInt(r, "page"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, page)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "idg"); err != nil {
		return err
	}
	// Klien mengirim 0 untuk "semua".
	pilih := func(key string) string {
		if v := in.Str(key); v != "0" {
			return v
		}
		return ""
	}
	idg := in.Str("idg")
	peserta, err := h.svc.ListPesertaBebas(r.Context(), idg, Filter{
		Kelas: pilih("kelas"), JenisUjian: pilih("mujian"), Institusi: pilih("institusi"), Nama: pilih("search"),
	})
	if err != nil {
		return err
	}
	koor, err := h.svc.ListPesertaKoor(r.Context(), idg)
	if err != nil {
		return err
	}
	guru, err := h.svc.FindGuru(r.Context(), idg)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{
		"status": true, "responses": 200, "update": guru, "data": peserta, "datakoor": koor,
	})
}

func (h *Handler) lastCode(w http.ResponseWriter, r *http.Request) error {
	kode, err := h.svc.KodeBaru(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"number": kode})
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "idg", "status"); err != nil {
		return err
	}
	if err := h.svc.UpdateGuru(r.Context(), in.Str("idg"), Kolom{"statusaktif": in.Str("status")}); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "responses": true})
}

func (h *Handler) store(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "idg", "userg"); err != nil {
		return err
	}
	baru := in.Str("submit") == "store"
	if baru {
		if err := wajibIsi(in, "passg"); err != nil {
			return err
		}
	}
	guru := in.Pick(map[string]string{"namag": "namag", "passg": "passg", "access": "access"})
	guru["idg"], guru["userg"] = in.Str("idg"), in.Str("userg")
	usernameTetap, err := h.svc.Simpan(r.Context(), baru, guru)
	if errors.Is(err, ErrUsernameTerisi) {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": false, "responses": 201})
	}
	if err != nil {
		return err
	}
	if baru || (!usernameTetap && in.Str("passg") == "") { // API lama tidak menulis balasan di sini
		return httpx.NoContent(w)
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteGuru(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) storeKoordinasi(w http.ResponseWriter, r *http.Request) error {
	ditambah, err := h.svc.TambahKoordinasi(r.Context(), r.PathValue("idg"), r.PathValue("id"))
	if err != nil {
		return err
	}
	status := 200
	if !ditambah {
		status = 500
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": status, "responses": ditambah})
}

func (h *Handler) deleteKoordinasi(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteKoordinasi(r.Context(), r.PathValue("idg"), r.PathValue("id")); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) filter(w http.ResponseWriter, r *http.Request) error {
	jenis, err := h.svc.ListPilihanJenis(r.Context())
	if err != nil {
		return err
	}
	kelas, err := h.svc.ListPilihanKelas(r.Context())
	if err != nil {
		return err
	}
	institusi, err := h.svc.ListPilihanInstitusi(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{
		"status": 200, "responses": true, "jenis_ujian": jenis, "kelas": kelas, "institusi": institusi,
	})
}

func (h *Handler) materiTopik(w http.ResponseWriter, r *http.Request) error {
	topik, peserta, err := h.svc.MateriTopik(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return sukses(w, httpx.M{"field": topik, "jumlah": len(topik), "data": peserta})
}

func (h *Handler) sumHasil(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.SumHasil(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return sukses(w, data)
}

func (h *Handler) vidcon(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("idg"); err != nil {
		return err
	}
	data, err := h.svc.Vidcon(r.Context(), in.Str("idg"))
	if err != nil {
		return err
	}
	return sukses(w, data)
}

func (h *Handler) materiTopikDetail(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.MateriTopikDetail(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return sukses(w, data)
}

func sukses(w http.ResponseWriter, data any) error {
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": data})
}
