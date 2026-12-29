package sertifikat

import (
	"net/http"

	"api-investalearning-go/internal/httpx"
)

func (h *Handler) listSertifikat2(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListSertifikat2(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows})
}

func (h *Handler) storeSertifikat2(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	values := in.Pick(map[string]string{"nama_sertif": "nama", "sertif": "sertif"})
	if err := h.svc.InsertSertifikat2(r.Context(), values); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Sertifikat Berhasil Dibuat"})
}

func (h *Handler) editSertifikat2(w http.ResponseWriter, r *http.Request) error {
	id, err := readID(r)
	if err != nil {
		return err
	}
	data, err := h.svc.FindSertifikat2(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "response": true, "data": data})
}

func (h *Handler) updateSertifikat2(w http.ResponseWriter, r *http.Request) error {
	id, values, err := readUpdate(r, map[string]string{"nama_sertif": "nama_sertif", "sertif": "sertif"})
	if err != nil {
		return err
	}
	if err := h.svc.UpdateSertifikat2(r.Context(), id, values); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Sertifikat Berhasil DiPerbaharui"})
}

func (h *Handler) deleteSertifikat2(w http.ResponseWriter, r *http.Request) error {
	id, err := readWriteID(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteSertifikat2(r.Context(), id); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Sertifikat Berhasil Di Hapus"})
}
