package berita

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r *httpx.Router) {
	h.registerKomentar(r)
	h.registerEditor(r)
	const get = "GET /api/migrasi/admin/berita/"
	r.Handle(get+"BeritaTampil", adminList(h.svc.ListArticles, false))
	r.Handle(get+"BeritaView/{id}", h.article)
	r.Handle(get+"Category", h.categories)
	r.Handle(get+"TambahAkses/{id}", h.touch)
	r.Handle(get+"pelanggan", adminList(h.svc.Subscribers, true))
	r.Handle(get+"pembelianberita1", h.purchases(true))
	r.Handle(get+"pembelianberita2", h.purchases(false))
	r.Handle(get+"pembayaranberhasil", h.payments("selesai"))
	r.Handle(get+"pembayaranverifikasi", h.payments("pembayaran"))
	r.Handle(get+"pembayaranbelum", h.payments("checkout"))
	r.Handle(get+"edit_transaksi1/{id}", h.order(true))
	r.Handle(get+"edit_transaksi2/{id}", h.order(false))
	r.Handle(get+"edit_transaksi", adminInput(h.invoice, "invoice"))
	r.Handle(get+"Update_transaksi", adminInput(h.approve, "invoice"))
	r.Handle(get+"paket_berita", adminList(h.svc.Packages, true))
	r.Handle(get+"get_paket", adminList(h.svc.PackageNames, false))
	r.Handle(get+"store_paket", adminInput(h.storePackage, "nama_paket"))
	r.Handle(get+"get_kategori", adminInput(h.packageCategory, "id_berita_paket"))
	r.Handle(get+"edit_paket", adminInput(h.editPackage, "id_price", "id_berita_paket"))
	r.Handle(get+"update_paket", adminInput(h.updatePackage, "id_price", "id_berita_paket", "nama_paket", "kategori"))
	r.Handle("POST /api/migrasi/admin/berita/bukti_bayar", adminInput(h.proof, "invoice"))
	r.Handle(get+"detail_langganan", adminInput(h.subscriber, "id_langganan"))
	r.Handle(get+"set_status_aktif", adminInput(h.setActive, "id_berita"))
	r.Handle(get+"get_saham", h.trades)
	r.Handle(get+"store_saham", adminInput(h.saveTrade, "t", "t_1"))
	r.Handle(get+"edit_saham", adminInput(h.editTrade, "kategori", "id_dagang"))
	r.Handle(get+"update_saham", adminInput(h.updateTrade, "kategori", "id_dagang", "t", "t_1"))
}

func adminInput(fn func(context.Context, httpx.Input) (httpx.M, error), keys ...string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := httpx.ReadInput(r)
		if err != nil {
			return err
		}
		if err := in.Require(keys...); err != nil {
			return err
		}
		for k, v := range in {
			if v == "" {
				in[k] = nil
			}
		}
		for _, key := range keys {
			switch in[key].(type) {
			case string, json.Number:
				if strings.TrimSpace(in.Str(key)) != "" {
					continue
				}
			}
			return httpx.Fail(400, "Input "+key+" tidak valid")
		}
		body, err := fn(r.Context(), in)
		switch {
		case errors.Is(err, ErrInvoice), errors.Is(err, ErrPackage):
			return httpx.Fail(404, err.Error())
		case errors.Is(err, ErrPrice):
			return httpx.Fail(400, err.Error())
		case err != nil:
			return err
		}
		if body == nil {
			return httpx.NoContent(w)
		}
		return httpx.JSON(w, 200, body)
	}
}

func validIDs(in httpx.Input, keys ...string) error {
	for _, k := range keys {
		if _, err := httpx.ID(in.Str(k)); err != nil {
			return err
		}
	}
	return nil
}

func adminOK() httpx.M { return httpx.M{"status": true, "responses": 200} }
func adminDetail(data row.Row) httpx.M {
	body := adminOK()
	if data != nil {
		body["data"] = data
	}
	return body
}

func adminList(list func(context.Context) ([]row.Row, error), wrapped bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := list(r.Context())
		if err != nil {
			return err
		}
		if wrapped {
			return httpx.JSON(w, 200, httpx.M{"status": true, "responses": 200, "data": data})
		}
		return httpx.JSON(w, 200, data)
	}
}

func (h *Handler) article(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.ViewArticle(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, 200, data)
}

func (h *Handler) touch(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if _, err := httpx.ID(id); err != nil {
		return err
	}
	if err := h.svc.TouchArticle(r.Context(), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) categories(w http.ResponseWriter, r *http.Request) error {
	cats, sub, sectors, err := h.svc.Categories(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, 200, httpx.M{"status": true, "responses": 200, "category": cats, "sub": sub, "sektor": sectors})
}

func (h *Handler) purchases(peserta bool) httpx.HandlerFunc {
	return adminList(func(ctx context.Context) ([]row.Row, error) { return h.svc.Purchases(ctx, peserta) }, false)
}

func (h *Handler) payments(tab string) httpx.HandlerFunc {
	return adminList(func(ctx context.Context) ([]row.Row, error) { return h.svc.Payments(ctx, tab) }, false)
}

func (h *Handler) order(peserta bool) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		data, err := h.svc.OrderDetail(r.Context(), r.PathValue("id"), peserta)
		if err != nil {
			return err
		}
		if data == nil {
			return nil // response.json(undefined) menghasilkan 200 tanpa body.
		}
		return httpx.JSON(w, 200, data)
	}
}

func (h *Handler) invoice(ctx context.Context, in httpx.Input) (httpx.M, error) {
	data, err := h.svc.InvoiceDetail(ctx, in.Str("invoice"))
	return adminDetail(data), err
}

func (h *Handler) approve(ctx context.Context, in httpx.Input) (httpx.M, error) {
	return adminOK(), h.svc.Approve(ctx, in.Str("invoice"))
}

// proof menolak bukti kosong. Admin yang menyetujui boleh tidak mengirim bukti sama sekali, dan bukti lama tetap.
func (h *Handler) proof(ctx context.Context, in httpx.Input) (httpx.M, error) {
	if strings.TrimSpace(in.Str("bukti_pembayaran")) == "" && (in.Has("bukti_pembayaran") || in.Str("submit") != "approved") {
		return nil, httpx.Fail(400, "Input bukti_pembayaran wajib diisi")
	}
	fields := in.Pick(map[string]string{"expired": "expired", "bukti_pembayaran": "bukti_pembayaran", "updated_at": "start"})
	return adminOK(), h.svc.SubmitProof(ctx, in.Str("invoice"), in.Str("submit"), fields)
}

func (h *Handler) subscriber(ctx context.Context, in httpx.Input) (httpx.M, error) {
	data, orders, err := h.svc.SubscriberDetail(ctx, in.Str("id_langganan"))
	result := adminDetail(data)
	result["transaksi"] = orders
	return result, err
}

func (h *Handler) setActive(ctx context.Context, in httpx.Input) (httpx.M, error) {
	if err := validIDs(in, "id_berita"); err != nil {
		return nil, err
	}
	return nil, h.svc.SetActive(ctx, in.Str("id_berita"), in.Pick(map[string]string{"status_aktif": "status_aktif"}))
}

func (h *Handler) packageCategory(ctx context.Context, in httpx.Input) (httpx.M, error) {
	data, err := h.svc.PackageCategory(ctx, in.Str("id_berita_paket"))
	if data == nil {
		return httpx.M{"status": false, "responses": 500, "data": httpx.M{}}, err
	}
	return adminDetail(data), err
}

func (h *Handler) editPackage(ctx context.Context, in httpx.Input) (httpx.M, error) {
	data, err := h.svc.PackagePrice(ctx, in.Str("id_berita_paket"), in.Str("id_price"))
	return adminDetail(data), err
}

func priceFields(in httpx.Input) httpx.M {
	return in.Pick(map[string]string{"duration": "duration", "type": "type", "price": "price"})
}

func (h *Handler) storePackage(ctx context.Context, in httpx.Input) (httpx.M, error) {
	pkg := in.Pick(map[string]string{"nama_paket": "nama_paket", "kategori": "kategori"})
	id, price, err := h.svc.CreatePackage(ctx, pkg, priceFields(in))
	body := adminOK()
	if id == 0 {
		body["data"], body["dataa"] = price, httpx.M{}
	} else {
		body["data"], body["dataa"] = id, price
	}
	return body, err
}

func (h *Handler) updatePackage(ctx context.Context, in httpx.Input) (httpx.M, error) {
	if err := validIDs(in, "id_berita_paket", "id_price"); err != nil {
		return nil, err
	}
	pkg := in.Pick(map[string]string{"nama_paket": "nama_paket", "kategori": "kategori", "aktif": "aktif"})
	return nil, h.svc.UpdatePackage(ctx, in.Str("id_berita_paket"), in.Str("id_price"), pkg, priceFields(in))
}

func (h *Handler) trades(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.TradeSummary(r.Context())
	if err != nil {
		return err
	}
	body := adminOK()
	for k, v := range data {
		body[k] = v
	}
	return httpx.JSON(w, 200, body)
}

func (h *Handler) editTrade(ctx context.Context, in httpx.Input) (httpx.M, error) {
	data, err := h.svc.TradeDetail(ctx, in.Str("kategori"), in.Str("id_dagang"))
	return adminDetail(data), err
}

func tradeFields(in httpx.Input) (httpx.M, error) {
	fields := in.Pick(map[string]string{"nama": "nama", "mulai": "mulai", "selesai": "selesai", "t_1": "t_1", "t": "t"})
	current, e1 := strconv.ParseFloat(in.Str("t"), 64)
	previous, e2 := strconv.ParseFloat(in.Str("t_1"), 64)
	if e1 != nil || e2 != nil || math.IsInf(current-previous, 0) || math.IsNaN(current-previous) {
		return nil, httpx.Fail(400, "Nilai perdagangan tidak valid")
	}
	tradeChanges(fields, current, previous)
	return fields, nil
}

func (h *Handler) saveTrade(ctx context.Context, in httpx.Input) (httpx.M, error) {
	fields, err := tradeFields(in)
	if err != nil {
		return nil, err
	}
	if in.Has("kategori") {
		fields["kategori"] = in["kategori"]
	}
	id, err := h.svc.CreateTrade(ctx, fields)
	return httpx.M{"status": true, "responses": 200, "data": id}, err
}

func (h *Handler) updateTrade(ctx context.Context, in httpx.Input) (httpx.M, error) {
	if err := validIDs(in, "id_dagang"); err != nil {
		return nil, err
	}
	fields, err := tradeFields(in)
	if err != nil {
		return nil, err
	}
	return adminOK(), h.svc.UpdateTrade(ctx, in.Str("kategori"), in.Str("id_dagang"), fields)
}
