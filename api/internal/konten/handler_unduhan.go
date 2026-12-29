package konten

import (
	"net/http"
	"time"

	"api-investalearning-go/internal/httpx"
)

// Materi, peraturan, dan dokumentasi berbagi handler; bedanya hanya tabel yang diberikan saat Register.

var kolomUnduhan = map[string]string{
	"jenis_ujian": "jenis_ujian", "topik": "topik", "file_name": "file_name", "link_url": "link_url",
}

func (h *Handler) listUnduhan(t Tabel) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		page, err := h.svc.ListUnduhan(r.Context(), t, httpx.ParamInt(r, "page"))
		if err != nil {
			return err
		}
		return httpx.JSON(w, http.StatusOK, page)
	}
}

func (h *Handler) updateStatusUnduhan(t Tabel) httpx.HandlerFunc {
	return withID("no_materi", func(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
		_, err := h.svc.Update(r.Context(), t, in["no_materi"], in.Pick(map[string]string{"status_materi": "status"}))
		return writeNone(w, err)
	}, "status")
}

func (h *Handler) storeUnduhan(t Tabel) httpx.HandlerFunc {
	return withInput(func(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
		values := in.Pick(kolomUnduhan)
		values["status_materi"] = 1
		_, err := h.svc.Insert(r.Context(), t, values)
		return writeNone(w, err)
	})
}

// updateUnduhan juga menampilkan lagi dokumen yang sedang disembunyikan, seperti API lama.
func (h *Handler) updateUnduhan(t Tabel) httpx.HandlerFunc {
	return withID("no_materi", func(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
		values := in.Pick(kolomUnduhan)
		values["status_materi"] = 1
		_, err := h.svc.Update(r.Context(), t, in["no_materi"], values)
		return writeNone(w, err)
	})
}

func (h *Handler) unduhanAktif(t Tabel) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.UnduhanAktif(r.Context(), t, r.PathValue("id"))
		if err != nil {
			return writeFailure(w, r, err, httpx.M{"response": 201, "data": httpx.M{}})
		}
		return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200, "data": data})
	}
}

func (h *Handler) materiPeserta(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	data, err := h.svc.MateriPeserta(r.Context(), in.Str("jenis_ujian"), in.Str("uid"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200, "data": data})
}

func (h *Handler) mulaiMateri(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values := in.Pick(map[string]string{"no_materi": "no_materi", "uid": "uid"})
	values["masuk"] = time.Now()
	id, err := h.svc.Insert(r.Context(), TabelMateriSubmit, values)
	return writeOK(w, err, httpx.M{"data": id})
}

func (h *Handler) selesaiMateri(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Update(r.Context(), TabelMateriSubmit, in["id_materi_submit"], map[string]any{"keluar": time.Now()})
	return writeOK(w, err, nil)
}
