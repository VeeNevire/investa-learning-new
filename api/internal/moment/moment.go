// Package moment meniru format tanggal moment.js (bahasa Inggris) di API lama.
package moment

import (
	"time"

	"api-investalearning-go/internal/row"
)

const (
	LL   = "January 2, 2006"
	LLL  = "January 2, 2006 3:04 PM"
	LLLL = "Monday, January 2, 2006 3:04 PM"
)

// Format sama dengan moment(v).format(layout), dengan layout gaya Go.
// Nilai kosong atau bukan tanggal menghasilkan "Invalid date".
func Format(v any, layout string) string {
	switch t := v.(type) {
	case row.Time:
		return time.Time(t).In(time.Local).Format(layout)
	case time.Time:
		return t.In(time.Local).Format(layout)
	case string:
		for _, l := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
			if p, err := time.ParseInLocation(l, t, time.Local); err == nil {
				return p.In(time.Local).Format(layout)
			}
		}
	}
	return "Invalid date"
}
