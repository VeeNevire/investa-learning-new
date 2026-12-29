package ujian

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

// Register mendaftarkan route modul ujian.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("POST /api/migrasi/home/latihan/CekLatihan", h.cekLatihan)
	r.Handle("POST /api/migrasi/home/latihan/DataSoalLatihan", h.dataSoal)
	r.Handle("POST /api/migrasi/home/latihan/storejawaban", h.storeJawaban)
	r.Handle("POST /api/migrasi/home/latihan/hitungHasil", h.hitungHasil)
	r.Handle("GET /api/migrasi/home/latihan/list_link", h.listLink)
	r.Handle("GET /api/migrasi/home/latihan/update_vidcon", h.updateVidcon)

	r.Handle("POST /api/migrasi/home/latihan/mobile/CekLatihan", mobile(h.cekLatihanMobile))
	r.Handle("POST /api/migrasi/home/latihan/mobile/DataSoalLatihan", mobile(h.dataSoalMobile))
	r.Handle("POST /api/migrasi/home/latihan/mobile/storejawaban", mobile(h.storeJawabanMobile))
	r.Handle("POST /api/migrasi/home/latihan/mobile/hitungHasil", mobile(h.hitungHasilMobile))
}

// mobile menjaga bentuk galat versi mobile: status HTTP tetap 200, kodenya ada di "response".
func mobile(next httpx.HandlerFunc) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		err := next(w, r)
		if err == nil {
			return nil
		}
		var e httpx.Error
		if !errors.As(err, &e) {
			slog.Error("request gagal", "method", r.Method, "path", r.URL.Path, "err", err)
			e = httpx.Error{Status: http.StatusInternalServerError, Message: "Terjadi kesalahan pada server"}
		}
		return httpx.JSON(w, http.StatusOK, httpx.M{"response": e.Status, "data": []any{}, "message": e.Message})
	}
}

func readPaket(r *http.Request) (Kolom, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return nil, err
	}
	return in.Pick(map[string]string{
		"uid": "uid", "kd_pelajaran": "kd_pelajaran", "kelas": "kelas", "jenis_ujian": "jenis_ujian", "jenis": "jenis",
	}), in.Require("uid", "kd_pelajaran", "kelas", "jenis_ujian", "jenis")
}

func (h *Handler) cekLatihan(w http.ResponseWriter, r *http.Request) error {
	paket, err := readPaket(r)
	if err != nil {
		return err
	}
	out, err := h.svc.CekLatihan(r.Context(), paket)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) cekLatihanMobile(w http.ResponseWriter, r *http.Request) error {
	paket, err := readPaket(r)
	if err != nil {
		return err
	}
	out, err := h.svc.CekLatihanMobile(r.Context(), paket, time.Now())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200, "data": out})
}

// mulai membuat ujiannya dulu jika klien mengirim status "start", lalu mengembalikan nomornya.
// Kolom paket tidak diwajibkan, karena API lama melayani ujian yang sudah ada hanya dengan nomornya.
func (h *Handler) mulai(r *http.Request, in httpx.Input, tanggal any) (noujian string, start bool, err error) {
	noujian, start = in.Str("noujian"), in.Str("status") == "start"
	if noujian == "" {
		return "", false, httpx.Fail(http.StatusBadRequest, "Input noujian wajib dikirim")
	}
	if !start {
		return noujian, false, nil
	}
	ujian := in.Pick(map[string]string{
		"uid": "uid", "kd_pelajaran": "kd_pelajaran", "kelas": "kelas", "jenis_ujian": "jenis_ujian",
		"jenis": "jenis", "ujianke": "ujianke",
	})
	ujian["tanggal"] = tanggal
	return noujian, true, konflik(h.svc.Mulai(r.Context(), noujian, ujian))
}

// konflik mengubah penolakan dari service menjadi 409.
func konflik(err error) error {
	if errors.Is(err, ErrNomorDipakai) || errors.Is(err, ErrUjianSelesai) {
		return httpx.Fail(http.StatusConflict, err.Error())
	}
	return err
}

// wajibIsi menolak kunci yang kosong. Input yang tidak dikirim juga kosong.
func wajibIsi(in httpx.Input, keys ...string) error {
	for _, k := range keys {
		if in.Str(k) == "" {
			return httpx.Fail(http.StatusBadRequest, "Input "+k+" wajib dikirim")
		}
	}
	return nil
}

func (h *Handler) dataSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	noujian, start, err := h.mulai(r, in, time.Now())
	if err != nil {
		return err
	}
	rows, err := h.svc.SoalUjian(r.Context(), noujian, start)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) dataSoalMobile(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	// Versi mobile menyimpan tanggalnya saja; CekLatihanMobile mencari ujian hari ini dengan nilai itu.
	noujian, start, err := h.mulai(r, in, time.Now().Format(time.DateOnly))
	if err != nil {
		return err
	}
	page, err := h.svc.HalamanSoal(r.Context(), noujian, start, in.Int("pages"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200, "data": page})
}

func (h *Handler) saveJawaban(r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "noujian", "kd_soal"); err != nil {
		return err
	}
	if err := in.Require("jawab"); err != nil {
		return err
	}
	return konflik(h.svc.SimpanJawaban(r.Context(), in.Str("noujian"), in.Str("kd_soal"), in["jawab"]))
}

func (h *Handler) storeJawaban(w http.ResponseWriter, r *http.Request) error {
	if err := h.saveJawaban(r); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) storeJawabanMobile(w http.ResponseWriter, r *http.Request) error {
	if err := h.saveJawaban(r); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200})
}

func (h *Handler) hitungHasil(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "noujian"); err != nil {
		return err
	}
	if err := in.Require("status"); err != nil {
		return err
	}
	if err := h.svc.HitungHasil(r.Context(), in.Str("noujian"), in["status"]); err != nil {
		return konflik(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) hitungHasilMobile(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "noujian"); err != nil {
		return err
	}
	if err := h.svc.HitungHasil(r.Context(), in.Str("noujian"), selesai); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200})
}

func (h *Handler) listLink(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("uid"); err != nil {
		return err
	}
	rows, err := h.svc.JadwalVidcon(r.Context(), in["uid"])
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows})
}

func (h *Handler) updateVidcon(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := wajibIsi(in, "uid", "id_vidcon_submit", "id_vidcon"); err != nil {
		return err
	}
	for _, k := range []string{"id_vidcon_submit", "id_vidcon"} {
		if _, err := httpx.ID(in.Str(k)); err != nil {
			return err
		}
	}
	kolom := in.Pick(map[string]string{"masuk": "masuk", "keluar": "keluar"})
	if len(kolom) == 0 {
		return httpx.Fail(http.StatusBadRequest, "Input masuk atau keluar wajib dikirim")
	}
	where := in.Pick(map[string]string{"uid": "uid", "id_vidcon_submit": "id_vidcon_submit", "id_vidcon": "id_vidcon"})
	if err := h.svc.UpdateVidcon(r.Context(), where, kolom); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200})
}
