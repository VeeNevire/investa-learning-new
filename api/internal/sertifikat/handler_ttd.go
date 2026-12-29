package sertifikat

import (
	"net/http"

	"api-investalearning-go/internal/httpx"
)

var ttdColumns = map[string]string{"nama_ttd": "nama_ttd", "ttd": "ttd", "jabatan": "jabatan"}

func (h *Handler) listTtd(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListTtd(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) listTtd2(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListTtd2(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) storeTtd(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := h.svc.InsertTtd(r.Context(), in.Pick(ttdColumns)); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200})
}

func (h *Handler) editTtd(w http.ResponseWriter, r *http.Request) error {
	id, err := readID(r)
	if err != nil {
		return err
	}
	data, err := h.svc.FindTtd(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": data})
}

func (h *Handler) updateTtd(w http.ResponseWriter, r *http.Request) error {
	id, values, err := readUpdate(r, ttdColumns)
	if err != nil {
		return err
	}
	if err := h.svc.UpdateTtd(r.Context(), id, values); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200})
}

func (h *Handler) deleteTtd(w http.ResponseWriter, r *http.Request) error {
	id, err := readWriteID(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteTtd(r.Context(), id); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "massage": "Data Tanda Tangan Berhasil Di Hapus"})
}
