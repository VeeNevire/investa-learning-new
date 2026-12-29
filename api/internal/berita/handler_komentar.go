package berita

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"api-investalearning-go/internal/httpx"
)

func (h *Handler) registerKomentar(r *httpx.Router) {
	r.Handle("GET /api/migrasi/home/komentar/{id}", h.listKomentar)
	r.Handle("POST /api/migrasi/home/komentar", h.insertKomentar)
	r.Handle("POST /api/migrasi/home/komentar/like", h.likeKomentar)
}

func (h *Handler) listKomentar(w http.ResponseWriter, r *http.Request) error {
	now := waktuKomentar(time.Now())
	data, err := h.svc.DaftarKomentar(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"status": true, "response": 200, "now": now, "data": data})
}

func inputKomentar(r *http.Request, keys ...string) (httpx.Input, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return nil, err
	}
	if err = in.Require(keys...); err != nil {
		return nil, err
	}
	for _, k := range keys {
		switch in[k].(type) {
		case string, json.Number:
			if strings.TrimSpace(in.Str(k)) != "" {
				continue
			}
		case bool:
			if k == "isLike" {
				continue
			}
		}
		return nil, httpx.Fail(http.StatusBadRequest, "Input "+k+" tidak valid")
	}
	return in, nil
}

func (h *Handler) insertKomentar(w http.ResponseWriter, r *http.Request) error {
	in, err := inputKomentar(r, "id_berita", "id_user", "belongs_to", "komentar")
	if err != nil {
		return err
	}
	data := in.Pick(map[string]string{"id_parent": "id_parent", "id_berita": "id_berita", "id_user": "id_user", "belongs_to": "belongs_to", "komentar": "komentar"})
	if data["id_parent"] == "" {
		data["id_parent"] = nil
	}
	err = h.svc.SimpanKomentar(r.Context(), data)
	if errors.Is(err, ErrParent) {
		return httpx.Fail(http.StatusBadRequest, err.Error())
	}
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"status": true, "responses": 200})
}

func (h *Handler) likeKomentar(w http.ResponseWriter, r *http.Request) error {
	in, err := inputKomentar(r, "id_user", "belongs_to", "id_komentar", "isLike")
	if err != nil {
		return err
	}
	data := in.Pick(map[string]string{"id_user": "id_user", "belongs_to": "belongs_to", "id_komentar": "id_komentar", "isLike": "isLike"})
	like, ok := nilaiLike(in.Str("isLike"))
	if !ok {
		return httpx.Fail(http.StatusBadRequest, "isLike tidak valid")
	}
	if err := h.svc.UbahLikeKomentar(r.Context(), data, like); err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"data": data})
}
