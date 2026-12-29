package vidcon

import (
	"net/http"
	"strings"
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

// Register mendaftarkan route modul vidcon.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/admin/vidcon/TampilJadwal", h.jadwal)
	r.Handle("GET /api/migrasi/admin/vidcon/Get_Guru", h.guru)
	r.Handle("GET /api/migrasi/admin/vidcon/Get_kelas", h.kelas)
	r.Handle("GET /api/migrasi/admin/vidcon/Get_jenis_ujian", h.jenisUjian)
	r.Handle("POST /api/migrasi/admin/vidcon/store_vidcon", h.store)
	r.Handle("GET /api/migrasi/admin/vidcon/list_peserta", h.peserta)
	r.Handle("GET /api/migrasi/admin/vidcon/add_peserta", h.addPeserta)
	r.Handle("GET /api/migrasi/admin/vidcon/remove_peserta", h.removePeserta)
	r.Handle("GET /api/migrasi/admin/vidcon/del_vidcon", h.delete)
	r.Handle("GET /api/migrasi/admin/vidcon/edit_vidcon", h.edit)
	r.Handle("POST /api/migrasi/admin/vidcon/update_vidcon", h.update)

	r.Handle("GET /api/migrasi/live", h.listVideo)
	r.Handle("GET /api/migrasi/live/now", h.live)
	r.Handle("GET /api/migrasi/live/recent", h.recent)
	r.Handle("GET /api/migrasi/live/scheduled", h.scheduled)
}

var kolomVidcon = map[string]string{
	"title": "title", "jenis_ujian_id": "jenis_ujian", "id_kelas": "kelas", "idg": "idg", "jadwal": "jadwal", "code": "code",
}

// sukses menjawab bentuk yang dipakai semua route admin/vidcon. data nil berarti key-nya tidak dikirim.
func sukses(w http.ResponseWriter, data any, err error) error {
	if err != nil {
		return err
	}
	body := httpx.M{"status": true, "responses": 200}
	if data != nil {
		body["data"] = data
	}
	return httpx.JSON(w, http.StatusOK, body)
}

// wajibIsi menolak kunci yang kosong. Input yang tidak dikirim juga kosong.
func wajibIsi(in httpx.Input, key string) error {
	if strings.TrimSpace(in.Str(key)) == "" {
		return httpx.Fail(http.StatusBadRequest, "Input "+key+" wajib diisi")
	}
	return nil
}

func (h *Handler) jadwal(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListJadwal(r.Context())
	return sukses(w, rows, err)
}

func (h *Handler) guru(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListGuru(r.Context())
	return sukses(w, rows, err)
}

func (h *Handler) kelas(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListKelas(r.Context())
	return sukses(w, rows, err)
}

func (h *Handler) jenisUjian(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListJenisUjian(r.Context())
	return sukses(w, rows, err)
}

func (h *Handler) store(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "idg"); err != nil {
		return err
	}
	id, err := h.svc.InsertVidcon(r.Context(), in.Pick(kolomVidcon))
	return sukses(w, id, err)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	id, err := httpx.ID(in.Str("id_vidcon"))
	if err != nil {
		return err
	}
	values := in.Pick(kolomVidcon)
	if len(values) == 0 {
		return httpx.Fail(http.StatusBadRequest, "Tidak ada data yang diubah")
	}
	if in.Has("idg") {
		if err := wajibIsi(in, "idg"); err != nil {
			return err
		}
	}
	return sukses(w, nil, h.svc.UpdateVidcon(r.Context(), id, values))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	id, err := httpx.ID(in.Str("id_vidcon"))
	if err != nil {
		return err
	}
	return sukses(w, nil, h.svc.DeleteVidcon(r.Context(), id))
}

func (h *Handler) edit(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("id_vidcon"); err != nil {
		return err
	}
	data, err := h.svc.EditVidcon(r.Context(), in.Str("id_vidcon"))
	if data == nil {
		return sukses(w, nil, err)
	}
	return sukses(w, data, err)
}

func (h *Handler) peserta(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("id"); err != nil {
		return err
	}
	ikut, err := h.svc.ListPeserta(r.Context(), in.Str("id"))
	if err != nil {
		return err
	}
	belum, err := h.svc.ListBukanPeserta(r.Context(), in.Str("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": ikut, "peserta": belum})
}

func readPeserta(r *http.Request) (idVidcon int, uid string, err error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return 0, "", err
	}
	if err := wajibIsi(in, "uid"); err != nil {
		return 0, "", err
	}
	idVidcon, err = httpx.ID(in.Str("id_vidcon"))
	return idVidcon, in.Str("uid"), err
}

func (h *Handler) addPeserta(w http.ResponseWriter, r *http.Request) error {
	idVidcon, uid, err := readPeserta(r)
	if err != nil {
		return err
	}
	id, err := h.svc.InsertPeserta(r.Context(), idVidcon, uid)
	return sukses(w, id, err)
}

func (h *Handler) removePeserta(w http.ResponseWriter, r *http.Request) error {
	idVidcon, uid, err := readPeserta(r)
	if err != nil {
		return err
	}
	return sukses(w, nil, h.svc.DeletePeserta(r.Context(), idVidcon, uid))
}

// Live video

// readFilter memakai halaman 1 dan 10 baris jika page dan limit kosong atau bukan angka.
func readFilter(r *http.Request) (FilterVideo, error) {
	in, err := httpx.ReadInput(r)
	f := FilterVideo{Status: in.Str("status"), Cari: in.Str("search"), Page: max(in.Int("page"), 1), Limit: in.Int("limit")}
	if f.Limit < 1 {
		f.Limit = 10
	}
	return f, err
}

// sekarang dibulatkan ke detik, karena API lama membandingkan jadwal tanpa pecahan detik.
func sekarang() time.Time { return time.Now().Truncate(time.Second) }

func video(w http.ResponseWriter, err error, extra httpx.M) error {
	if err != nil {
		return err
	}
	extra["status"], extra["response"] = true, 200
	return httpx.JSON(w, http.StatusOK, extra)
}

func (h *Handler) listVideo(w http.ResponseWriter, r *http.Request) error {
	f, err := readFilter(r)
	if err != nil {
		return err
	}
	rows, err := h.svc.ListVideo(r.Context(), f)
	return video(w, err, httpx.M{"data": rows})
}

func (h *Handler) live(w http.ResponseWriter, r *http.Request) error {
	now := sekarang()
	data, err := h.svc.Live(r.Context(), now)
	body := httpx.M{"now": now.Format("2006-1-2 ") + jam(now)}
	if data != nil {
		body["data"] = data
	}
	return video(w, err, body)
}

func (h *Handler) recent(w http.ResponseWriter, r *http.Request) error {
	f, err := readFilter(r)
	if err != nil {
		return err
	}
	p, err := h.svc.Selesai(r.Context(), f, sekarang())
	return video(w, err, httpx.M{"total": p.Total, "lastPage": p.LastPage, "data": p.Data})
}

func (h *Handler) scheduled(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.Terjadwal(r.Context(), sekarang())
	return video(w, err, httpx.M{"data": rows})
}
