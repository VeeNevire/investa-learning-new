package berita

import (
	"context"
	"errors"
	"time"

	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/model"
	"api-investalearning-go/internal/row"
	"gorm.io/gorm"
)

type MySQLRepository struct{ db *gorm.DB }

var _ Repository = (*MySQLRepository)(nil)

func NewMySQLRepository(db *gorm.DB) *MySQLRepository { return &MySQLRepository{db: db} }

func (r *MySQLRepository) Articles(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("berita AS b").
		Select("b.*, c.category_desc, e.nama AS editor, sub.sub_category, s.sektor").
		Joins("LEFT JOIN t_category c ON c.category_id=b.category_id").
		Joins("LEFT JOIN user_editor e ON e.id_editor=b.created_by").
		Joins("LEFT JOIN t_sub_category sub ON sub.id_sub=b.id_sub").
		Joins("LEFT JOIN t_sektor s ON s.id_sektor=b.id_sektor").
		Where("b.category_id IN (1,2,3)").Order("b.id_berita DESC").Limit(3000))
}

func (r *MySQLRepository) Article(ctx context.Context, id string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("berita AS b").
		Select("b.*, a.nama_alias, k.status AS komentar").
		Joins("LEFT JOIN berita_alias a ON a.id_berita=b.id_berita").
		Joins("LEFT JOIN berita_komentar k ON k.id_berita=b.id_berita").
		Where("b.id_berita = ?", id).Limit(1))
}

func (r *MySQLRepository) Categories(ctx context.Context) ([]row.Row, []row.Row, []row.Row, error) {
	db := r.db.WithContext(ctx)
	cats, err := database.Rows(db.Table("t_category").Select("category_id, category_desc").Where("category_id IN (1,2,3)"))
	if err != nil {
		return nil, nil, nil, err
	}
	sub, err := database.Rows(db.Table("t_sub_category"))
	if err != nil {
		return nil, nil, nil, err
	}
	sectors, err := database.Rows(db.Table("t_sektor"))
	return cats, sub, sectors, err
}

func (r *MySQLRepository) TouchArticle(ctx context.Context, id string) error {
	// TambahAkses lama hanya mengganti NULL dengan nol.
	return r.db.WithContext(ctx).Model(&model.Berita{}).Where("id_berita = ?", id).Updates(map[string]any{"total_akses": gorm.Expr("COALESCE(total_akses, 0)")}).Error
}

func (r *MySQLRepository) SetActive(ctx context.Context, id string, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.Berita{}).Where("id_berita = ?", id).Updates(fields).Error
}

const subscriberFields = "id_langganan,nama,pekerjaan,institusi,email,no_telp,username,statusaktif,created_at"

func (r *MySQLRepository) Subscribers(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("langganan_berita").Select(subscriberFields).Order("id_langganan DESC"))
}

func (r *MySQLRepository) Subscriber(ctx context.Context, id string) (row.Row, []row.Row, error) {
	db := r.db.WithContext(ctx)
	user, err := database.First(db.Table("langganan_berita").Select(subscriberFields).Where("id_langganan = ?", id))
	if err != nil {
		return nil, nil, err
	}
	orders, err := database.Rows(db.Table("berita_order AS o").Select("o.*, p.nama_paket, h.duration, h.type, h.price").
		Joins("JOIN berita_paket p ON p.id_berita_paket=o.id_berita_paket").
		Joins("JOIN berita_price h ON h.id_price=o.id_price").
		Where("o.id_langganan = ?", id).Order("o.id_order DESC"))
	return user, orders, err
}

func (r *MySQLRepository) orders(ctx context.Context, peserta bool) *gorm.DB {
	q := r.db.WithContext(ctx).Table("berita_order AS o").
		Joins("LEFT JOIN berita_paket p ON p.id_berita_paket=o.id_berita_paket")
	if peserta {
		return q.Joins("LEFT JOIN peserta u ON u.uid=o.id_peserta")
	}
	return q.Joins("LEFT JOIN langganan_berita u ON u.id_langganan=o.id_langganan")
}

func (r *MySQLRepository) Payments(ctx context.Context, tab string) ([]row.Row, error) {
	return database.Rows(r.orders(ctx, false).Select("p.nama_paket, o.*, u.nama").
		Where("o.tab_order = ? AND o.id_price <> 5", tab).Order("o.id_order DESC"))
}

func (r *MySQLRepository) Purchases(ctx context.Context, peserta bool) ([]row.Row, error) {
	q := r.orders(ctx, peserta).Select("p.nama_paket, o.*, h.duration, h.type, u.nama").
		Joins("LEFT JOIN berita_price h ON h.id_price=o.id_price").
		Where("o.id_price <> 5").Order("o.id_order DESC")
	if peserta {
		q = q.Where("o.id_peserta = 0")
	} else {
		q = q.Where("o.id_langganan <> 0")
	}
	return database.Rows(q)
}

func (r *MySQLRepository) Order(ctx context.Context, id string, peserta bool) (row.Row, error) {
	cols := "o.*, p.nama_paket, h.duration, h.type, u.username, u.nama, u.email, u.no_telp"
	if peserta {
		cols = "o.*, p.nama_paket, h.duration, h.type, u.userid, u.nama, u.email, u.telepon"
	}
	return database.First(r.orders(ctx, peserta).Select(cols).Joins("LEFT JOIN berita_price h ON h.id_price=o.id_price").Where("o.id_order = ?", id))
}

func (r *MySQLRepository) Invoice(ctx context.Context, invoice string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("berita_order AS o").
		Select("u.username, o.bukti_pembayaran, o.id_price, o.id_berita_paket, o.invoice, o.tab_order, o.status_order, o.expired, d.total_payment, h.duration, h.type, u.nama, u.email, u.no_telp, o.updated_at, o.created_at, p.nama_paket").
		Joins("JOIN langganan_berita u ON u.id_langganan=o.id_langganan").
		Joins("JOIN berita_order_deal d ON d.invoice=o.invoice").
		Joins("JOIN berita_price h ON h.id_price=o.id_price").
		Joins("JOIN berita_paket p ON p.id_berita_paket=o.id_berita_paket").
		Where("o.invoice = ?", invoice))
}

func (r *MySQLRepository) OrderDuration(ctx context.Context, invoice string) (int, string, error) {
	var price model.BeritaPrice
	err := r.db.WithContext(ctx).Model(&price).Select("berita_price.duration, berita_price.type").
		Joins("JOIN berita_order o ON o.id_price=berita_price.id_price").
		Joins("JOIN berita_paket p ON p.id_berita_paket=o.id_berita_paket").
		Where("o.invoice = ?", invoice).Take(&price).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrInvoice
	}
	var n int
	var unit string
	if price.Duration != nil {
		n = *price.Duration
	}
	if price.Type != nil {
		unit = *price.Type
	}
	return n, unit, err
}

func (r *MySQLRepository) UpdateOrder(ctx context.Context, invoice string, fields map[string]any) (int64, error) {
	res := r.db.WithContext(ctx).Model(&model.BeritaOrder{}).Where("invoice = ?", invoice).Updates(fields)
	return res.RowsAffected, res.Error
}

func (r *MySQLRepository) packages(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("berita_paket AS p").Joins("JOIN berita_price h ON h.id_berita_paket=p.id_berita_paket")
}

func (r *MySQLRepository) Packages(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.packages(ctx).Select("p.*, h.*"))
}

func (r *MySQLRepository) PackageNames(ctx context.Context) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("berita_paket").Select("nama_paket, id_berita_paket"))
}

func (r *MySQLRepository) PackageCategory(ctx context.Context, id string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("berita_paket").Select("kategori").Where("id_berita_paket = ?", id))
}

func (r *MySQLRepository) PackagePrice(ctx context.Context, id, price string) (row.Row, error) {
	return database.First(r.packages(ctx).Select("p.*, h.id_price, h.duration, h.type, h.price").Where("p.id_berita_paket = ? AND h.id_price = ?", id, price))
}

func (r *MySQLRepository) CreatePackage(ctx context.Context, pkg, price map[string]any) (int64, int64, error) {
	var packageID, priceID int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// nama_paket dapat berisi ID paket lama atau nama baru.
		var existing model.BeritaPaket
		err := tx.Where("id_berita_paket = ?", pkg["nama_paket"]).Take(&existing).Error
		now := time.Now()
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			pkg["created_at"], pkg["updated_at"] = now, now
			packageID, err = database.Insert(tx.Model(&model.BeritaPaket{}), pkg)
			if err != nil {
				return err
			}
			price["id_berita_paket"] = packageID
		case err != nil:
			return err
		default:
			price["id_berita_paket"] = existing.IDBeritaPaket
		}
		price["created_at"], price["updated_at"] = now, now
		priceID, err = database.Insert(tx.Model(&model.BeritaPrice{}), price)
		return err
	})
	return packageID, priceID, err
}

// UpdatePackage membatalkan semuanya jika harga itu bukan milik paketnya, supaya tidak ada paket baru tanpa harga.
func (r *MySQLRepository) UpdatePackage(ctx context.Context, id, priceID string, pkg, price map[string]any) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.BeritaPaket
		err := tx.Where(map[string]any{"nama_paket": pkg["nama_paket"], "kategori": pkg["kategori"]}).Take(&existing).Error
		now := time.Now()
		pkg["updated_at"], price["updated_at"] = now, now
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			pkg["created_at"] = now
			newID, err := database.Insert(tx.Model(&model.BeritaPaket{}), pkg)
			if err != nil {
				return err
			}
			price["id_berita_paket"] = newID
		case err != nil:
			return err
		default:
			delete(pkg, "nama_paket")
			if err := tx.Model(&model.BeritaPaket{}).Where("id_berita_paket = ?", id).Updates(pkg).Error; err != nil {
				return err
			}
		}
		res := tx.Model(&model.BeritaPrice{}).Where("id_price = ? AND id_berita_paket = ?", priceID, id).Updates(price)
		if res.Error == nil && res.RowsAffected == 0 {
			return ErrPackage
		}
		return res.Error
	})
}

func (r *MySQLRepository) Trades(ctx context.Context, category string) ([]row.Row, error) {
	return database.Rows(r.db.WithContext(ctx).Table("ringkasan_dagang").Where("kategori = ?", category))
}

func (r *MySQLRepository) Trade(ctx context.Context, category, id string) (row.Row, error) {
	return database.First(r.db.WithContext(ctx).Table("ringkasan_dagang").Where("kategori = ? AND id_dagang = ?", category, id))
}

func (r *MySQLRepository) CreateTrade(ctx context.Context, fields map[string]any) (int64, error) {
	now := time.Now()
	fields["created_at"], fields["updated_at"] = now, now
	return database.Insert(r.db.WithContext(ctx).Model(&model.RingkasanDagang{}), fields)
}

func (r *MySQLRepository) UpdateTrade(ctx context.Context, category, id string, fields map[string]any) error {
	fields["updated_at"] = time.Now()
	return r.db.WithContext(ctx).Model(&model.RingkasanDagang{}).Where("kategori = ? AND id_dagang = ?", category, id).Updates(fields).Error
}
