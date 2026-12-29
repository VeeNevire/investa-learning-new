package langganan

import (
	"context"
	"time"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MySQLRepository struct{ db *gorm.DB }

var _ Repository = (*MySQLRepository)(nil)

func NewMySQLRepository(db *gorm.DB) *MySQLRepository { return &MySQLRepository{db} }

func (r *MySQLRepository) orders(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("berita_order AS o").
		Joins("LEFT JOIN berita_paket AS p ON p.id_berita_paket=o.id_berita_paket").
		Joins("LEFT JOIN berita_price AS b ON b.id_price=o.id_price").Order("o.id_order DESC")
}

func (r *MySQLRepository) Payments(ctx context.Context, id, tab string) ([]row.Row, error) {
	return database.Rows(r.orders(ctx).Select("p.nama_paket,o.*,l.nama,b.duration,b.type").
		Joins("LEFT JOIN langganan_berita AS l ON l.id_langganan=o.id_langganan").
		Where("o.id_langganan=? AND o.tab_order=? AND o.id_price <> 5", id, tab))
}

func (r *MySQLRepository) Packages(ctx context.Context, id string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("berita_order AS o").
		Select("o.*,d.total_payment,p.nama_paket,b.duration,b.type").
		Joins("JOIN berita_order_deal AS d ON d.invoice=o.invoice").
		Joins("JOIN berita_paket AS p ON p.id_berita_paket=o.id_berita_paket").
		Joins("JOIN berita_price AS b ON b.id_price=o.id_price").Where("o.id_langganan=?", id))
}

func (r *MySQLRepository) AddPackage(ctx context.Context, id, priceID string, now time.Time) (string, error) {
	var invoice string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var price model.BeritaPrice
		// Kunci harga selama pembuatan invoice untuk pembelian paket yang sama.
		err := tx.Model(&model.BeritaPrice{}).Select("berita_price.*").
			Joins("JOIN berita_paket AS p ON p.id_berita_paket=berita_price.id_berita_paket").
			Where("berita_price.id_price=?", priceID).Clauses(clause.Locking{Strength: "UPDATE"}).Take(&price).Error
		if err != nil {
			return err
		}
		// count.count di JS selalu jatuh ke 001. Pertahankan jika masih tersedia.
		invoice = invoiceCode(now, id, 1, *price.IDBeritaPaket, price.IDPrice)
		var existing int64
		if err := tx.Model(&model.BeritaOrder{}).Where("invoice=?", invoice).Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			var next int64
			if err := tx.Model(&model.BeritaOrder{}).Select("COALESCE(MAX(id_order),0)+1").Scan(&next).Error; err != nil {
				return err
			}
			invoice = invoiceCode(now, id, next, *price.IDBeritaPaket, price.IDPrice)
		}
		_, err = database.Insert(tx.Model(&model.BeritaOrder{}), map[string]any{
			"invoice": invoice, "id_langganan": id, "id_berita_paket": *price.IDBeritaPaket, "id_price": price.IDPrice,
			"expired": now.Add(14 * 24 * time.Hour), "created_at": now, "updated_at": now,
		})
		if err != nil {
			return err
		}
		_, err = database.Insert(tx.Model(&model.BeritaOrderDeal{}), map[string]any{
			"invoice": invoice, "price": price.Price, "total_payment": price.Price, "created_at": now, "updated_at": now,
		})
		return err
	})
	return invoice, err
}

func (r *MySQLRepository) SaveProof(ctx context.Context, invoice string, values map[string]any) (int64, error) {
	result := r.db.WithContext(ctx).Model(&model.BeritaOrder{}).Where("invoice=?", invoice).Updates(values)
	return result.RowsAffected, result.Error
}

func (r *MySQLRepository) Prices(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("berita_price AS b").Select("p.*,b.*").
		Joins("LEFT JOIN berita_paket AS p ON p.id_berita_paket=b.id_berita_paket").
		Where("p.kategori='berbayar' AND p.aktif='true' AND b.price IS NOT NULL").Order("p.id_berita_paket ASC"))
}

func byOwner(q *gorm.DB, kind owner, id string) *gorm.DB {
	switch kind {
	case allOrders:
		return q
	case subscriber:
		return q.Where("o.id_langganan=?", id)
	default:
		return q.Where("o.id_peserta=?", id)
	}
}

func (r *MySQLRepository) Latest(ctx context.Context, kind owner, id string) (row.Row, error) {
	return database.First(byOwner(r.orders(ctx).Select("p.*,o.*,b.*"), kind, id))
}

func (r *MySQLRepository) Approved(ctx context.Context, kind owner, id string) (row.Row, error) {
	q := r.db.WithContext(ctx).Table("berita_order AS o").Where("o.status_order='approved'").Order("o.id_order DESC")
	return database.First(byOwner(q, kind, id))
}

func (r *MySQLRepository) Profile(ctx context.Context, kind owner, id string) (row.Row, error) {
	q := r.db.WithContext(ctx)
	if kind == subscriber {
		return database.First(q.Model(&model.LanggananBerita{}).Select("id_langganan,nama,pekerjaan,institusi,email,no_telp,username,statusaktif,created_at").Where("id_langganan=?", id))
	}
	return database.First(q.Model(&model.Peserta{}).Select("uid,userid,noinduk,nama,institusi,profesi,kelamin,tgl_lahir,alamat,telepon,email,tgl_daftar,foto,statusaktif,kelas,kelas_temp,jenis_ujian,jenis_ujian_temp,waktu").Where("uid=?", id))
}

func (r *MySQLRepository) InsertOrder(ctx context.Context, values map[string]any) error {
	_, err := database.Insert(r.db.WithContext(ctx).Model(&model.BeritaOrder{}), values)
	return err
}

func (r *MySQLRepository) UpdateOrder(ctx context.Context, id string, values map[string]any) (int64, error) {
	result := r.db.WithContext(ctx).Model(&model.BeritaOrder{}).Where("id_order=?", id).Updates(values)
	return result.RowsAffected, result.Error
}
