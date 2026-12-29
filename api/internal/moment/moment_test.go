package moment

import (
	"encoding/json"
	"testing"
	"time"

	"api-investalearning-go/internal/row"
)

func TestFormat(t *testing.T) {
	at := time.Date(2026, 1, 5, 14, 7, 9, 0, time.Local)
	for _, c := range []struct {
		v            any
		layout, want string
	}{
		{row.Time(at), LL, "January 5, 2026"},
		{row.Time(at), LLL, "January 5, 2026 2:07 PM"},
		{at, LLLL, "Monday, January 5, 2026 2:07 PM"},
		{"2026-01-05", "02 January 2006", "05 January 2026"},
		{nil, LL, "Invalid date"},
		{"0000-00-00", LL, "Invalid date"},
	} {
		if got := Format(c.v, c.layout); got != c.want {
			t.Errorf("Format(%v): dapat %q, harusnya %q", c.v, got, c.want)
		}
	}
	js, _ := json.Marshal(row.Row{"t": row.Time(time.Date(2026, 1, 5, 7, 7, 9, 0, time.UTC))})
	if string(js) != `{"t":"2026-01-05T07:07:09.000Z"}` {
		t.Errorf("tanggal JSON: %s", js)
	}
}
