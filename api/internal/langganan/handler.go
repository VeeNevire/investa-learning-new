package langganan

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc} }

func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/langganan/pembayaranberhasil", h.payments("selesai"))
	r.Handle("GET /api/migrasi/langganan/pembayaranverifikasi", h.payments("pembayaran"))
	r.Handle("GET /api/migrasi/langganan/pembayaranbelum", h.payments("checkout"))
	r.Handle("GET /api/migrasi/langganan/paket_subscribe", h.subscriptions)
	r.Handle("GET /api/migrasi/langganan/tambah_paket", h.addPackage)
	r.Handle("POST /api/migrasi/langganan/bukti_bayar", h.proof)
	r.Handle("GET /api/migrasi/langganan/beritaprice", h.prices)
	r.Handle("GET /api/migrasi/langganan/noinvoice", h.latest(allOrders))
	r.Handle("GET /api/migrasi/langganan/expireddatalb/{id}", h.approved(subscriber))
	r.Handle("GET /api/migrasi/langganan/expireddataps/{id}", h.approved(participant))
	r.Handle("GET /api/migrasi/langganan/buynews/{id}", h.latest(participant))
	r.Handle("GET /api/migrasi/langganan/newslb/{id}", h.latest(subscriber))
	r.Handle("POST /api/migrasi/langganan/storeorderberita", h.store(participant))
	r.Handle("POST /api/migrasi/langganan/storeorderberitalb", h.store(subscriber))
	r.Handle("GET /api/migrasi/langganan/infouserlangganan/{id}", h.profile(subscriber))
	r.Handle("GET /api/migrasi/langganan/infouserpeserta1/{id}", h.profile(participant))
	r.Handle("GET /api/migrasi/langganan/pembelianberita/{id}", h.latest(participant))
	r.Handle("GET /api/migrasi/langganan/pembelianberitalb/{id}", h.latest(subscriber))
	r.Handle("POST /api/migrasi/langganan/updateorderberita", h.update("midtrans"))
	r.Handle("POST /api/migrasi/langganan/pembayaranberita", h.update("expired"))
	r.Handle("POST /api/migrasi/langganan/settlementberita", h.update(""))
}

func readInput(r *http.Request, keys ...string) (httpx.Input, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return nil, err
	}
	for k, v := range in {
		if v == "" {
			in[k] = nil
		}
	}
	if err := in.Require(keys...); err != nil {
		return nil, err
	}
	for _, key := range keys {
		switch in[key].(type) {
		case string, json.Number:
			if strings.TrimSpace(in.Str(key)) != "" {
				continue
			}
		}
		return nil, httpx.Fail(400, "Input "+key+" tidak valid")
	}
	return in, nil
}

func pick(in httpx.Input, keys ...string) map[string]any {
	cols := make(map[string]string, len(keys))
	for _, k := range keys {
		cols[k] = k
	}
	return in.Pick(cols)
}

func (h *Handler) payments(tab string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := readInput(r, "id_langganan")
		if err != nil {
			return err
		}
		data, err := h.svc.Payments(r.Context(), in.Str("id_langganan"), tab)
		if err != nil {
			return err
		}
		return httpx.JSON(w, 200, data)
	}
}

func (h *Handler) subscriptions(w http.ResponseWriter, r *http.Request) error {
	in, err := readInput(r, "id_langganan")
	if err != nil {
		return err
	}
	data, err := h.svc.Subscriptions(r.Context(), in.Str("id_langganan"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, 200, httpx.M{"status": 200, "data": data})
}

func (h *Handler) addPackage(w http.ResponseWriter, r *http.Request) error {
	in, err := readInput(r, "id_langganan", "id_price")
	if err != nil {
		return err
	}
	invoice, err := h.svc.AddPackage(r.Context(), in.Str("id_langganan"), in.Str("id_price"), time.Now())
	if err != nil {
		return err
	}
	return httpx.JSON(w, 200, httpx.M{"status": 200, "data": invoice})
}

func (h *Handler) proof(w http.ResponseWriter, r *http.Request) error {
	in, err := readInput(r, "invoice", "bukti_pembayaran")
	if err != nil {
		return err
	}
	err = h.svc.Proof(r.Context(), in.Str("invoice"), pick(in, "bukti_pembayaran"), time.Now())
	if errors.Is(err, ErrInvoice) {
		return httpx.Fail(404, err.Error())
	}
	if err != nil {
		return err
	}
	return httpx.JSON(w, 200, httpx.M{"status": 200, "message": "Bukti telah Ter-Upload silahkan tunggu approve dari admin"})
}

func (h *Handler) prices(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.Prices(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, 200, httpx.M{"status": true, "responses": 200, "data": data})
}

func first(w http.ResponseWriter, data row.Row, err error) error {
	if err != nil {
		return err
	}
	if data == nil {
		return nil // response.json(undefined) menjawab 200 tanpa body.
	}
	return httpx.JSON(w, 200, data)
}

func (h *Handler) latest(kind owner) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.Latest(r.Context(), kind, r.PathValue("id"))
		return first(w, data, err)
	}
}

func (h *Handler) profile(kind owner) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.Profile(r.Context(), kind, r.PathValue("id"))
		return first(w, data, err)
	}
}

func (h *Handler) approved(kind owner) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.Approved(r.Context(), kind, r.PathValue("id"))
		if err != nil {
			return err
		}
		body := httpx.M{"status": true, "responses": 200}
		if data != nil {
			body["expireddata"] = data
		}
		return httpx.JSON(w, 200, body)
	}
}

func (h *Handler) store(kind owner) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := readInput(r)
		if err != nil {
			return err
		}
		fields := []string{"invoice", "tanggal_order", "id_berita_paket", "id_price", "tab_order", "status_order", "total_harga", "created_at", "updated_at"}
		if kind == participant {
			fields = append(fields, "id_peserta", "mobile")
		} else {
			fields = append(fields, "id_langganan")
		}
		data, err := h.svc.Store(r.Context(), kind, pick(in, fields...), time.Now())
		if err != nil {
			return err
		}
		if data != nil {
			return httpx.JSON(w, 200, data)
		}
		return httpx.NoContent(w)
	}
}

func (h *Handler) update(extra string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := readInput(r, "id_order")
		if err != nil {
			return err
		}
		if _, err := httpx.ID(in.Str("id_order")); err != nil {
			return err
		}
		keys := []string{"id_berita_paket", "id_price", "tab_order", "status_order"}
		if extra != "" {
			keys = append(keys, extra)
		}
		values := pick(in, keys...)
		if len(values) == 0 {
			return httpx.Fail(400, "Tidak ada data yang diubah")
		}
		n, err := h.svc.UpdateOrder(r.Context(), in.Str("id_order"), values)
		if err != nil {
			return err
		}
		if extra != "" {
			return httpx.NoContent(w)
		}
		return httpx.JSON(w, 200, httpx.M{"status": true, "response": 200, "data": n})
	}
}
