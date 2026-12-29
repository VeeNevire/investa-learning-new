// Package database membuka koneksi MySQL dan menjalankan query lewat GORM.
package database

import (
	"log"
	"maps"
	"math"
	"net"
	"strconv"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"api-investalearning-go/internal/config"
	"api-investalearning-go/internal/row"
)

func Open(c config.DB) (*gorm.DB, error) {
	dsn := mysqldriver.NewConfig()
	dsn.User, dsn.Passwd, dsn.DBName = c.User, c.Password, c.Name
	dsn.Net, dsn.Addr = "tcp", net.JoinHostPort(c.Host, c.Port)
	if c.Socket != "" {
		dsn.Net, dsn.Addr = "unix", c.Socket
	}
	dsn.ParseTime, dsn.Loc = true, time.Local
	dsn.InterpolateParams = true
	// RowsAffected pada UPDATE menghitung baris yang cocok, bukan yang berubah, seperti API lama.
	dsn.ClientFoundRows = true
	// Data lama ditulis tanpa strict mode: ada tanggal 0000-00-00, GROUP BY longgar, dan
	// INSERT yang tidak mengisi kolom NOT NULL. Hapus baris ini setelah semua INSERT lengkap.
	dsn.Params = map[string]string{"sql_mode": "'NO_ENGINE_SUBSTITUTION'"}

	db, err := gorm.Open(mysql.New(mysql.Config{DSNConfig: dsn}), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger: logger.New(log.Default(), logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true, // nilai seperti password tidak ikut tercatat
		}),
	})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(20)
	pool.SetMaxIdleConns(10)
	pool.SetConnMaxLifetime(3 * time.Minute)
	return db, nil
}

// Rows menjalankan query dan mengembalikan semua barisnya. Hasil kosong berupa slice kosong, bukan nil.
// Jika dua kolom bernama sama (mis. join dengan SELECT *), yang terakhir menang, seperti API lama.
func Rows(q *gorm.DB) ([]row.Row, error) {
	rs, err := q.Rows()
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	types, err := rs.ColumnTypes()
	if err != nil {
		return nil, err
	}
	out := []row.Row{}
	values, dest := make([]any, len(types)), make([]any, len(types))
	for i := range values {
		dest[i] = &values[i]
	}
	for rs.Next() {
		if err := rs.Scan(dest...); err != nil {
			return nil, err
		}
		r := make(row.Row, len(types))
		for i, t := range types {
			r[t.Name()] = convert(values[i], t.DatabaseTypeName())
		}
		out = append(out, r)
	}
	return out, rs.Err()
}

func convert(v any, dbType string) any {
	switch v := v.(type) {
	case time.Time:
		if !v.IsZero() {
			return row.Time(v)
		}
		if dbType == "DATE" {
			return "0000-00-00"
		}
		return "0000-00-00 00:00:00"
	case []byte:
		if dbType == "DECIMAL" {
			if f, err := strconv.ParseFloat(string(v), 64); err == nil {
				return f
			}
		}
		return string(v)
	}
	return v
}

// First mengembalikan baris pertama, atau nil jika tidak ada.
func First(q *gorm.DB) (row.Row, error) {
	if q.Statement.SQL.Len() == 0 { // query dari Raw tidak bisa ditambah LIMIT
		q = q.Limit(1)
	}
	rows, err := Rows(q)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

// Paginate menjalankan query per halaman. Total dihitung tanpa ORDER BY dan LIMIT.
func Paginate(q *gorm.DB, page, perPage int) (row.Page, error) {
	page, perPage = max(page, 1), max(perPage, 1)
	p := row.Page{Page: page, PerPage: perPage, Data: []row.Row{}}
	q = q.Session(&gorm.Session{})
	if err := q.Select("*").Count(&p.Total).Error; err != nil || p.Total == 0 {
		return p, err
	}
	p.LastPage = int(math.Ceil(float64(p.Total) / float64(perPage)))
	var err error
	p.Data, err = Rows(q.Offset(perPage * (page - 1)).Limit(perPage))
	return p, err
}

// Insert menyimpan satu baris dan mengembalikan id auto-increment-nya (0 jika tabel tidak punya).
// q menentukan tabelnya, mis. db.Model(&model.Waktu{}). Map values tidak diubah.
func Insert(q *gorm.DB, values map[string]any) (int64, error) {
	values = maps.Clone(values) // GORM menulis id baru ke map yang diterimanya
	res := q.Create(values)
	key := "@id"
	if s := res.Statement.Schema; s != nil && s.PrioritizedPrimaryField != nil {
		key = s.PrioritizedPrimaryField.DBName
	}
	id, _ := values[key].(int64)
	return id, res.Error
}
