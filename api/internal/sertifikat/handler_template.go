package sertifikat

import (
	"net/http"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

var templateColumns = map[string]string{
	"judul":      "judul",
	"pengajar":   "pengajar",
	"ttd_1":      "ttd_1",
	"ttd_2":      "ttd_2",
	"logo_1":     "logo_1",
	"logo_2":     "logo_2",
	"background": "background",
	"status":     "status",
}

func (h *Handler) listTemplate(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListTemplate(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "data": rows})
}

// getTemplate mengirim isi template apa adanya untuk form edit, selain itu
// beserta nama dan gambar tanda tangan, logo, dan background-nya.
func (h *Handler) getTemplate(w http.ResponseWriter, r *http.Request) error {
	id := httpx.ParamInt(r, "id")
	var data row.Row
	var err error
	if r.PathValue("action") == "edit" {
		data, err = h.svc.FindTemplate(r.Context(), id)
	} else {
		data, err = h.svc.FindTemplateDetail(r.Context(), id)
	}
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "data": data})
}

func (h *Handler) saveTemplate(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	id := 0 // tanpa id berarti template baru
	if in.Str("id") != "" {
		if id, err = httpx.ID(in.Str("id")); err != nil {
			return err
		}
	}
	newID, err := h.svc.SaveTemplate(r.Context(), id, in.Pick(templateColumns))
	if err != nil {
		return err
	}
	body := httpx.M{"status": 200, "massage": "Data Sertifikat Berhasil Diinput"}
	if newID != 0 {
		body["data"] = newID
	}
	return httpx.JSON(w, http.StatusOK, body)
}
