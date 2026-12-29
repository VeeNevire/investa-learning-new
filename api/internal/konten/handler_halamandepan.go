package konten

import (
	"errors"
	"net/http"
	"time"

	"api-investalearning-go/internal/httpx"
)

func (h *Handler) listHalamanDepan(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ListHalamanDepan(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, data)
}

func (h *Handler) updateHalamanDepan(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values := in.Pick(map[string]string{
		"category_id": "category_id", "id_sub": "sub_category", "id_sektor": "sektor",
		"judul": "judul", "ringkasan": "ringkasan", "lengkap": "lengkap", "tanggal_manual": "tanggal_manual",
		"foto": "foto", "image_no": "image_no", "free": "free",
	})
	values["tanggal"] = time.Now()
	return writeNone(w, h.svc.UpdateHalamanDepan(r.Context(), in["id_berita"], values, in.Str("komentar")))
}

func (h *Handler) storeHalamanDepan(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values := in.Pick(map[string]string{
		"category_id": "category", "id_sub": "sub_category", "id_sektor": "sektor",
		"judul": "judul", "ringkasan": "ringkasan", "lengkap": "lengkap", "tanggal": "tanggal", "tanggal_manual": "tanggal",
		"foto": "foto", "image_no": "image_no", "free": "free",
	})
	return writeNone(w, h.svc.StoreHalamanDepan(r.Context(), values, in.Str("komentar")))
}

func (h *Handler) deleteHalamanDepan(w http.ResponseWriter, r *http.Request) error {
	return writeNone(w, h.svc.DeleteHalamanDepan(r.Context(), r.PathValue("id")))
}

func (h *Handler) updateFotoHalamanDepan(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Update(r.Context(), TabelBerita, in["id_berita"], in.Pick(map[string]string{"image_no": "image_no"}))
	return writeOK(w, err, nil)
}

// YouTube

var kolomYoutube = map[string]string{"nama": "nama", "link": "link", "start": "start", "finish": "finish"}

func (h *Handler) listYoutube(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.JadwalYoutube(r.Context())
	return writeOK(w, err, httpx.M{"data": data, "baru": time.Now().Format("2006-01-02 03:04")})
}

func (h *Handler) storeYoutube(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values := in.Pick(kolomYoutube)
	err := h.svc.StoreYoutube(r.Context(), values)
	return writeYoutube(w, err, values)
}

func (h *Handler) updateYoutube(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	err := h.svc.UpdateYoutube(r.Context(), in["id_youtube"], in.Pick(kolomYoutube))
	return writeYoutube(w, err, in["id_youtube"])
}

// writeYoutube menjawab hasil simpan; data dikembalikan ke klien jika link-nya ditolak.
func writeYoutube(w http.ResponseWriter, err error, data any) error {
	if errors.Is(err, ErrBukanYoutube) {
		return httpx.JSON(w, http.StatusOK, httpx.M{
			"status": false, "responses": 400, "data": data, "massage": "Harap Menggunakan Link youtube",
		})
	}
	return writeOK(w, err, nil)
}

func (h *Handler) updateStatusYoutube(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Update(r.Context(), TabelYoutube, in["id_youtube"], in.Pick(map[string]string{"status": "status"}))
	return writeOK(w, err, nil)
}

func (h *Handler) editYoutube(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.EditYoutube(r.Context(), r.PathValue("id"))
	return writeOK(w, err, httpx.M{"data": data})
}

func (h *Handler) deleteYoutube(w http.ResponseWriter, r *http.Request) error {
	_, err := h.svc.Delete(r.Context(), TabelYoutube, r.PathValue("id"))
	return writeOK(w, err, nil)
}

// News ticker

func (h *Handler) showTanggalNewsTicker(w http.ResponseWriter, r *http.Request) error {
	tanggal, err := h.svc.TanggalNewsTicker(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": "success", "code": 200, "data": httpx.M{"tanggal": tanggal}})
}

func (h *Handler) updateTanggalNewsTicker(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Update(r.Context(), TabelNewsTicker, idTunggal, in.Pick(map[string]string{"tanggal": "tanggal"}))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": "success", "code": 200})
}
