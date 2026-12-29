package konten

import (
	"net/http"

	"api-investalearning-go/internal/httpx"
)

var kolomSlider = map[string]string{
	"file_name": "file_name", "link_url": "link_url", "status_image": "status_image",
}

func (h *Handler) sliderAktif(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ListSliderAktif(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, data)
}

func (h *Handler) listSlider(w http.ResponseWriter, r *http.Request) error {
	page, err := h.svc.ListSlider(r.Context(), httpx.ParamInt(r, "page"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, page)
}

func (h *Handler) updateStatusSlider(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Update(r.Context(), TabelSlider, in["no_image"], in.Pick(map[string]string{"status_image": "status"}))
	return writeNone(w, err)
}

func (h *Handler) storeSlider(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Insert(r.Context(), TabelSlider, in.Pick(kolomSlider))
	return writeOK(w, err, nil)
}

func (h *Handler) editSlider(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	data, err := h.svc.Find(r.Context(), TabelSlider, in["no_image"])
	return writeOK(w, err, httpx.M{"data": data})
}

func (h *Handler) updateSlider(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values, err := pickUpdate(in, kolomSlider)
	if err != nil {
		return err
	}
	_, err = h.svc.Update(r.Context(), TabelSlider, in["no_image"], values)
	return writeOK(w, err, nil)
}
