package sertifikat

import (
	"net/http"

	"api-investalearning-go/internal/httpx"
)

var backgroundColumns = map[string]string{"nama_background": "nama_background", "background": "background"}

func (h *Handler) listBackground(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListBackground(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) storeBackground(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := h.svc.InsertBackground(r.Context(), in.Pick(backgroundColumns)); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200})
}

func (h *Handler) editBackground(w http.ResponseWriter, r *http.Request) error {
	id, err := readID(r)
	if err != nil {
		return err
	}
	data, err := h.svc.FindBackground(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": data})
}

func (h *Handler) updateBackground(w http.ResponseWriter, r *http.Request) error {
	id, values, err := readUpdate(r, backgroundColumns)
	if err != nil {
		return err
	}
	if err := h.svc.UpdateBackground(r.Context(), id, values); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200})
}

func (h *Handler) deleteBackground(w http.ResponseWriter, r *http.Request) error {
	id, err := readWriteID(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteBackground(r.Context(), id); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Background Berhasil Di Hapus"})
}
