package konten

import (
	"net/http"
	"strings"

	"api-investalearning-go/internal/httpx"
)

// Running text

func (h *Handler) joinRunningText(w http.ResponseWriter, r *http.Request) error {
	teks, err := h.svc.ListRunningTextAktif(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"text": strings.Join(teks, " || ")})
}

func (h *Handler) listRunningText(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ListRunningText(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, data)
}

func (h *Handler) toggleRunningText(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Update(r.Context(), TabelRunningText, in["id"], in.Pick(map[string]string{"status": "status"}))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200})
}

func (h *Handler) storeRunningText(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Insert(r.Context(), TabelRunningText, in.Pick(map[string]string{"text": "text", "status": "status"}))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200})
}

// Informasi

func (h *Handler) listInformasi(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ListInformasi(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, data)
}

func (h *Handler) storeInformasi(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	_, err := h.svc.Insert(r.Context(), TabelInfo, in.Pick(map[string]string{"idg": "idg", "judul": "judul", "info": "info"}))
	return writeNone(w, err)
}

func (h *Handler) updateInformasi(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	values, err := pickUpdate(in, map[string]string{"judul": "judul", "info": "info"})
	if err != nil {
		return err
	}
	_, err = h.svc.Update(r.Context(), TabelInfo, in["id"], values)
	return writeNone(w, err)
}

func (h *Handler) deleteInformasi(w http.ResponseWriter, r *http.Request) error {
	_, err := h.svc.Delete(r.Context(), TabelInfo, r.PathValue("id"))
	return writeNone(w, err)
}

// Agreement dan buku tamu

func (h *Handler) showAgreement(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.Find(r.Context(), TabelAgreement, idTunggal)
	return writeRow(w, data, err)
}

func (h *Handler) updateAgreement(w http.ResponseWriter, r *http.Request, in httpx.Input) error {
	n, err := h.svc.Update(r.Context(), TabelAgreement, idTunggal, in.Pick(map[string]string{"agreement": "agreement"}))
	return writeCount(w, n, err)
}

func (h *Handler) listBukuTamu(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ListBukuTamu(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, data)
}
