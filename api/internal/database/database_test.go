package database

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"api-investalearning-go/internal/config"
)

// Socket yang tidak ada harus gagal di socket itu, bukan diam-diam pindah ke TCP.
func TestOpenMemakaiSocket(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "tidak-ada.sock")
	_, err := Open(config.DB{Host: "127.0.0.1", Port: "1", Socket: socket})
	if err == nil || !strings.Contains(err.Error(), "dial unix "+socket) {
		t.Fatalf("harus mencoba socket %s, dapat: %v", socket, err)
	}
}

// Butuh MySQL kosong untuk uji: TEST_DB_PORT, TEST_DB_USER, TEST_DB_PASSWORD, TEST_DB_NAME.
func TestBentukJSONSepertiAPILama(t *testing.T) {
	if os.Getenv("TEST_DB_PORT") == "" {
		t.Skip("TEST_DB_PORT tidak diisi")
	}
	db, err := Open(config.DB{Host: "127.0.0.1", Port: os.Getenv("TEST_DB_PORT"), User: os.Getenv("TEST_DB_USER"),
		Password: os.Getenv("TEST_DB_PASSWORD"), Name: os.Getenv("TEST_DB_NAME")})
	if err != nil {
		t.Fatal(err)
	}
	db.Exec("DROP TABLE IF EXISTS uji_row")
	defer db.Exec("DROP TABLE uji_row")
	if err := db.Exec(`CREATE TABLE uji_row (id INT AUTO_INCREMENT PRIMARY KEY, nama VARCHAR(20) NULL, wajib VARCHAR(9) NOT NULL,
		harga DECIMAL(10,2), tgl DATE, jam DATETIME, aktif TINYINT) DEFAULT CHARSET=latin1`).Error; err != nil {
		t.Fatal(err)
	}
	for want, values := range []map[string]any{
		{"nama": "a'b\"é", "harga": "12.50", "tgl": "2026-01-05", "jam": "2026-01-05 07:00:00", "aktif": 1},
		{"nama": nil, "tgl": "0000-00-00", "jam": "0000-00-00 00:00:00"},
		{"nama": "c"},
	} {
		id, err := Insert(db.Table("uji_row"), values)
		if err != nil || id != int64(want+1) {
			t.Fatalf("Insert: id %d, err %v", id, err)
		}
	}
	page, err := Paginate(db.Table("uji_row").Select("nama, harga, tgl, jam, aktif, wajib").Order("id"), 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(page)
	want := `{"total":3,"perPage":2,"page":1,"lastPage":2,"data":[` +
		`{"aktif":1,"harga":12.5,"jam":"2026-01-05T00:00:00.000Z","nama":"a'b\"é","tgl":"2026-01-04T17:00:00.000Z","wajib":""},` +
		`{"aktif":null,"harga":null,"jam":"0000-00-00 00:00:00","nama":null,"tgl":"0000-00-00","wajib":""}]}`
	if string(got) != want {
		t.Errorf("dapat    %s\nharusnya %s", got, want)
	}
	sum, err := First(db.Raw("SELECT SUM(harga) AS total, COUNT(*) AS n FROM uji_row WHERE id < ?", 9))
	if js, _ := json.Marshal(sum); err != nil || string(js) != `{"n":3,"total":12.5}` {
		t.Errorf("agregat: %s %v", js, err)
	}
	if none, err := First(db.Table("uji_row").Where("id = ?", 99)); none != nil || err != nil {
		t.Errorf("baris kosong: %v %v", none, err)
	}
	if n := db.Table("uji_row").Where("id = ?", 3).Updates(map[string]any{"nama": "c"}).RowsAffected; n != 1 {
		t.Errorf("RowsAffected harus menghitung baris yang cocok, dapat %d", n)
	}
}
