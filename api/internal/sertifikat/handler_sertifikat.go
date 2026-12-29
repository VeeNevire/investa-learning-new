package sertifikat

import (
	"log/slog"
	"net/http"

	"api-investalearning-go/internal/httpx"
)

var sertifikatColumns = map[string]string{
	"uid_peserta": "uid_peserta",
	"judul":       "judul",
	"pengajar":    "pengajar",
	"noujian":     "noujian",
	"sertif2":     "sertif2",
	"id_ttd_1":    "id_ttd_1",
	"id_ttd_2":    "id_ttd_2",
	"logo1":       "logo1",
	"logo2":       "logo2",
	"background":  "background",
	"qr_code":     "qr_code",
}

func (h *Handler) listSertifikat(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListSertifikat(r.Context())
	if err != nil {
		slog.Error("daftar sertifikat gagal", "err", err)
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": false, "responses": 500})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows})
}

func (h *Handler) listSertifikatPeserta(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("uid_peserta"); err != nil {
		return err
	}
	rows, err := h.svc.ListSertifikatPeserta(r.Context(), in.Str("uid_peserta"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows})
}

func (h *Handler) listSertifikat2Peserta(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListSertifikat2Peserta(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows})
}

func (h *Handler) listKoordinator(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListKoordinator(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "data": rows})
}

func (h *Handler) listPesertaKoordinator(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListPesertaKoordinator(r.Context(), r.PathValue("idg"), httpx.ParamInt(r, "id_template"))
	if err != nil {
		return err
	}
	for _, p := range rows {
		if id := p["sertifikat"]; id != nil {
			p["sertifikat"] = httpx.M{"id": id}
		}
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "data": rows})
}

func (h *Handler) listPeserta(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListPeserta(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) listTryoutSelesai(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListTryoutSelesai(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

// storeSertifikat selalu menjawab HTTP 200, juga saat gagal, karena klien membaca massage.
func (h *Handler) storeSertifikat(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	err = in.Require("idg", "id_template", "id_sertifikat2")
	if err == nil {
		err = h.svc.CreateSertifikat(r.Context(), in.Str("idg"), in.Int("id_template"), in.Int("id_sertifikat2"))
	}
	if err != nil {
		slog.Error("sertifikat gagal dibuat", "err", err)
		return httpx.JSON(w, http.StatusOK, httpx.M{
			"status":  200,
			"massage": "Data Sertifikat Gagal Dibuat",
			"data":    httpx.M{},
		})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Sertifikat Berhasil Dibuat"})
}

func (h *Handler) editSertifikat(w http.ResponseWriter, r *http.Request) error {
	id, err := readID(r)
	if err != nil {
		return err
	}
	data, err := h.svc.FindSertifikat(r.Context(), map[string]any{"id": id})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "response": true, "data": data})
}

func (h *Handler) updateSertifikat(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	id, err := httpx.ID(in.Str("id"))
	if err != nil {
		return err
	}
	if err := h.svc.UpdateSertifikat(r.Context(), id, in.Pick(sertifikatColumns)); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Sertifikat Berhasil DiPerbaharui"})
}

func (h *Handler) deleteSertifikat(w http.ResponseWriter, r *http.Request) error {
	id, err := readWriteID(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteSertifikat(r.Context(), id); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Sertifikat Berhasil Di Hapus"})
}

func (h *Handler) addProfessionalDoc(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	where := in.Pick(map[string]string{"uid_peserta": "uid_peserta", "id": "id"})
	if len(where) == 0 { // tanpa filter, sertifikat pertama di tabel yang akan tersalin
		return httpx.Fail(http.StatusBadRequest, "Input uid_peserta atau id wajib dikirim")
	}
	if err := h.svc.AddProfessionalDoc(r.Context(), where); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200})
}
