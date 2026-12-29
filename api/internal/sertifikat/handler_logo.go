package sertifikat

import (
	"net/http"

	"api-investalearning-go/internal/httpx"
)

var logoColumns = map[string]string{"nama_logo": "nama_logo", "logo": "logo"}

func (h *Handler) listLogo(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListLogo(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) listLogo2(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListLogo2(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) storeLogo(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := h.svc.InsertLogo(r.Context(), in.Pick(logoColumns)); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200})
}

func (h *Handler) editLogo(w http.ResponseWriter, r *http.Request) error {
	id, err := readID(r)
	if err != nil {
		return err
	}
	data, err := h.svc.FindLogo(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": data})
}

func (h *Handler) updateLogo(w http.ResponseWriter, r *http.Request) error {
	id, values, err := readUpdate(r, logoColumns)
	if err != nil {
		return err
	}
	if err := h.svc.UpdateLogo(r.Context(), id, values); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200})
}

func (h *Handler) deleteLogo(w http.ResponseWriter, r *http.Request) error {
	id, err := readWriteID(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteLogo(r.Context(), id); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Logo Berhasil Di Hapus"})
}
