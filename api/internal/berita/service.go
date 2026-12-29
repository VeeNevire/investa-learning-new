// Package berita menangani berita, editor, dan komentar.
package berita

import (
	"context"
	"errors"
	"time"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

type Repository interface {
	editorRepository
	komentarRepository
	Articles(context.Context) ([]row.Row, error)
	Article(context.Context, string) ([]row.Row, error)
	Categories(context.Context) ([]row.Row, []row.Row, []row.Row, error)
	TouchArticle(context.Context, string) error
	SetActive(context.Context, string, map[string]any) error
	Subscribers(context.Context) ([]row.Row, error)
	Subscriber(context.Context, string) (row.Row, []row.Row, error)
	Purchases(context.Context, bool) ([]row.Row, error)
	Payments(context.Context, string) ([]row.Row, error)
	Order(context.Context, string, bool) (row.Row, error)
	Invoice(context.Context, string) (row.Row, error)
	OrderDuration(context.Context, string) (int, string, error)
	UpdateOrder(context.Context, string, map[string]any) (int64, error)
	Packages(context.Context) ([]row.Row, error)
	PackageNames(context.Context) ([]row.Row, error)
	PackageCategory(context.Context, string) (row.Row, error)
	PackagePrice(context.Context, string, string) (row.Row, error)
	CreatePackage(context.Context, map[string]any, map[string]any) (int64, int64, error)
	UpdatePackage(context.Context, string, string, map[string]any, map[string]any) error
	Trades(context.Context, string) ([]row.Row, error)
	Trade(context.Context, string, string) (row.Row, error)
	CreateTrade(context.Context, map[string]any) (int64, error)
	UpdateTrade(context.Context, string, string, map[string]any) error
}

var (
	ErrInvoice = errors.New("Invoice tidak ditemukan")
	ErrPrice   = errors.New("Harga paket wajib diisi")
	ErrPackage = errors.New("Harga paket tidak ditemukan")
	ErrParent  = errors.New("Komentar induk tidak ada di berita ini")
)

type Service struct{ Repository }

func NewService(repo Repository) *Service { return &Service{Repository: repo} }

func formatDates(data row.Row, layout string, keys ...string) {
	for _, k := range keys {
		if v, ok := data[k]; ok {
			data[k] = moment.Format(v, layout)
		}
	}
}

func (s *Service) ListArticles(ctx context.Context) ([]row.Row, error) {
	data, err := s.Articles(ctx)
	for _, d := range data {
		formatDates(d, moment.LL, "tanggal", "tanggal_manual")
	}
	return data, err
}

func (s *Service) ViewArticle(ctx context.Context, id string) ([]row.Row, error) {
	data, err := s.Article(ctx, id)
	for _, d := range data {
		formatDates(d, "02 January 2006", "tanggal_manual")
	}
	return data, err
}

func formatOrder(d row.Row, layout string) {
	formatDates(d, moment.LL, "expired")
	formatDates(d, layout, "created_at", "updated_at")
}

func (s *Service) OrderDetail(ctx context.Context, id string, peserta bool) (row.Row, error) {
	d, err := s.Order(ctx, id, peserta)
	if !peserta {
		formatOrder(d, moment.LL)
	}
	return d, err
}

func (s *Service) InvoiceDetail(ctx context.Context, invoice string) (row.Row, error) {
	d, err := s.Invoice(ctx, invoice)
	formatOrder(d, moment.LLL)
	return d, err
}

func (s *Service) SubscriberDetail(ctx context.Context, id string) (row.Row, []row.Row, error) {
	d, orders, err := s.Subscriber(ctx, id)
	for _, o := range orders {
		formatOrder(o, moment.LL)
	}
	return d, orders, err
}

func subscriptionDays(n int, unit string) int {
	switch unit {
	case "hari":
		return n
	case "minggu":
		return n * 7
	case "bulan":
		return n * 30
	case "tahun":
		return n * 365
	}
	return 1
}

func (s *Service) Approve(ctx context.Context, invoice string) error {
	n, unit, err := s.OrderDuration(ctx, invoice)
	if err != nil {
		return err
	}
	return s.saveOrder(ctx, invoice, map[string]any{"tab_order": "selesai", "status_order": "approved", "expired": time.Now().AddDate(0, 0, subscriptionDays(n, unit))})
}

func (s *Service) SubmitProof(ctx context.Context, invoice, submit string, fields map[string]any) error {
	fields["tab_order"], fields["status_order"] = "checkout", "requested"
	if submit == "approved" {
		fields["tab_order"], fields["status_order"] = "selesai", "approved"
	}
	// Admin mengirim tanggal mulai dan kedaluwarsa secara eksplisit.
	return s.saveOrder(ctx, invoice, fields)
}

func (s *Service) saveOrder(ctx context.Context, invoice string, fields map[string]any) error {
	n, err := s.UpdateOrder(ctx, invoice, fields)
	if err == nil && n == 0 {
		err = ErrInvoice
	}
	return err
}

func empty(v any) bool { return v == nil || v == "" }

func (s *Service) CreatePackage(ctx context.Context, pkg, price map[string]any) (int64, int64, error) {
	if empty(price["price"]) {
		return 0, 0, ErrPrice
	}
	return s.Repository.CreatePackage(ctx, pkg, price)
}

// UpdatePackage membiarkan harga lama jika price tidak dikirim, tetapi menolak price kosong.
func (s *Service) UpdatePackage(ctx context.Context, id, priceID string, pkg, price map[string]any) error {
	if v, sent := price["price"]; sent && empty(v) {
		return ErrPrice
	}
	return s.Repository.UpdatePackage(ctx, id, priceID, pkg, price)
}

func (s *Service) TradeSummary(ctx context.Context) (map[string][]row.Row, error) {
	out := map[string][]row.Row{}
	for _, category := range []string{"saham", "komoditas", "currency"} {
		data, err := s.Trades(ctx, category)
		if err != nil {
			return nil, err
		}
		for _, d := range data {
			formatDates(d, moment.LL, "mulai", "selesai")
		}
		out[category] = data
	}
	return out, nil
}

func (s *Service) TradeDetail(ctx context.Context, category, id string) (row.Row, error) {
	d, err := s.Trade(ctx, category, id)
	formatDates(d, moment.LLL, "mulai", "selesai")
	return d, err
}

func tradeChanges(fields map[string]any, current, previous float64) {
	diff := current - previous
	fields["selisih"] = diff
	fields["persentase"] = nil
	if current != 0 {
		fields["persentase"] = diff / current * 100
	}
}
