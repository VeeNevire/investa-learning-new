// Package langganan menangani paket, order, dan pembayaran berita.
package langganan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

type owner int

const (
	allOrders owner = iota
	participant
	subscriber
)

type Repository interface {
	Payments(context.Context, string, string) ([]row.Row, error)
	Packages(context.Context, string) ([]row.Row, error)
	AddPackage(context.Context, string, string, time.Time) (string, error)
	SaveProof(context.Context, string, map[string]any) (int64, error)
	Prices(context.Context) ([]row.Row, error)
	Latest(context.Context, owner, string) (row.Row, error)
	Approved(context.Context, owner, string) (row.Row, error)
	Profile(context.Context, owner, string) (row.Row, error)
	InsertOrder(context.Context, map[string]any) error
	UpdateOrder(context.Context, string, map[string]any) (int64, error)
}

// ErrInvoice berarti tidak ada order dengan invoice itu.
var ErrInvoice = errors.New("Invoice tidak ditemukan")

type Service struct{ Repository }

func NewService(repo Repository) *Service { return &Service{repo} }

func (s *Service) Subscriptions(ctx context.Context, id string) ([]row.Row, error) {
	data, err := s.Packages(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, d := range data {
		for _, key := range []string{"updated_at", "tanggal_order", "expired"} {
			d[key] = moment.Format(d[key], "02 January 2006")
		}
	}
	return data, nil
}

func invoiceCode(now time.Time, id string, seq int64, paket, price int) string {
	return fmt.Sprintf("PB%s%s%03d0%d0%dBRTIL", now.Format("060102"), id, seq, paket, price)
}

func (s *Service) Proof(ctx context.Context, invoice string, values map[string]any, now time.Time) error {
	values["updated_at"] = now
	values["expired"] = now.Add(48 * time.Hour)
	n, err := s.SaveProof(ctx, invoice, values)
	if err == nil && n == 0 {
		err = ErrInvoice
	}
	return err
}

// Flag mobile mengikuti truthiness JavaScript, termasuk teks "0".
func truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case json.Number:
		n, _ := v.Float64()
		return n != 0
	default:
		return true
	}
}

// orderInvoice memberi kode untuk order yang datang tanpa invoice. Nomor urutnya milidetik hari itu,
// karena order mobile tidak disimpan di sini sehingga tidak bisa memakai id_order.
// ponytail: dua order pemilik yang sama dalam satu milidetik bentrok; indeks UNIQUE menolak yang kedua.
func orderInvoice(kind owner, values map[string]any, now time.Time) string {
	number := func(key string) int {
		n, _ := strconv.Atoi(fmt.Sprint(values[key]))
		return n
	}
	id := values["id_peserta"]
	if kind == subscriber {
		id = values["id_langganan"]
	}
	if id == nil {
		id = ""
	}
	return invoiceCode(now, fmt.Sprint(id), now.UnixMilli()%(24*60*60*1000), number("id_berita_paket"), number("id_price"))
}

func (s *Service) Store(ctx context.Context, kind owner, values map[string]any, now time.Time) (map[string]any, error) {
	if !truthy(values["invoice"]) {
		values["invoice"] = orderInvoice(kind, values, now)
	}
	if kind == participant {
		if truthy(values["mobile"]) {
			values["message"] = "mobile request"
			return values, nil
		}
		delete(values, "mobile")
	}
	// Controller lama selalu mengambil tanggal_order dari created_at.
	delete(values, "tanggal_order")
	if created, ok := values["created_at"]; ok {
		values["tanggal_order"] = created
	}
	return nil, s.InsertOrder(ctx, values)
}
