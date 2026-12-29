// Package row menyimpan hasil query yang bentuk JSON-nya sama dengan API lama.
package row

import (
	"fmt"
	"strconv"
	"time"
)

// Row adalah satu baris hasil query: nama kolom ke nilai.
// Nilainya nil, int64, float64, string, atau Time.
type Row map[string]any

// Str mengembalikan nilai kolom sebagai teks; NULL menjadi "".
func (r Row) Str(col string) string {
	switch v := r[col].(type) {
	case nil:
		return ""
	case string:
		return v
	case Time:
		return time.Time(v).Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprint(v)
	}
}

// Num mengembalikan nilai kolom sebagai angka; NULL dan teks non-angka menjadi 0.
func (r Row) Num(col string) float64 {
	n, _ := strconv.ParseFloat(r.Str(col), 64)
	return n
}

// Int seperti Num, dibulatkan ke bawah.
func (r Row) Int(col string) int {
	return int(r.Num(col))
}

// Drop menghapus kolom yang tidak boleh sampai ke klien, lalu mengembalikan baris yang sama.
func (r Row) Drop(cols ...string) Row {
	for _, c := range cols {
		delete(r, c)
	}
	return r
}

// DropAll menjalankan Drop pada setiap baris.
func DropAll(rows []Row, cols ...string) []Row {
	for _, r := range rows {
		r.Drop(cols...)
	}
	return rows
}

// Time ditulis ke JSON seperti Date di JavaScript: UTC dengan milidetik.
type Time time.Time

func (t Time) MarshalJSON() ([]byte, error) {
	return []byte(time.Time(t).UTC().Format(`"2006-01-02T15:04:05.000Z"`)), nil
}

// Page adalah hasil paginate dengan bentuk yang sama seperti Lucid.
type Page struct {
	Total    int64 `json:"total"`
	PerPage  int   `json:"perPage"`
	Page     int   `json:"page"`
	LastPage int   `json:"lastPage"`
	Data     []Row `json:"data"`
}
