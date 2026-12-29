package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"api-investalearning-go/internal/config"
	"api-investalearning-go/internal/database"
	"api-investalearning-go/internal/httpx"
)

// Butuh salinan database lengkap yang boleh diubah: TEST_DB_PORT, TEST_DB_USER, TEST_DB_PASSWORD,
// dan TEST_SALINAN_DB sebagai namanya. Semua baris uji buatan sendiri dan dihapus lagi.
func buka(t *testing.T) (*gorm.DB, *httpx.Router) {
	if os.Getenv("TEST_SALINAN_DB") == "" {
		t.Skip("TEST_SALINAN_DB tidak diisi")
	}
	db, err := database.Open(config.DB{Host: "127.0.0.1", Port: os.Getenv("TEST_DB_PORT"), User: os.Getenv("TEST_DB_USER"),
		Password: os.Getenv("TEST_DB_PASSWORD"), Name: os.Getenv("TEST_SALINAN_DB")})
	if err != nil {
		t.Fatal(err)
	}
	bersihkan := func() {
		for _, q := range []string{
			"DELETE FROM ujian_detail WHERE noujian LIKE 'ZZ%'", "DELETE FROM ujianhasil WHERE noujian LIKE 'ZZ%'",
			"DELETE FROM ujian WHERE noujian LIKE 'ZZ%'", "DELETE FROM soal WHERE kd_soal LIKE 'ZZ%'",
			"DELETE FROM soal_ujian WHERE kd_pelajaran = 'ZZP'", "DELETE FROM soal_latihan WHERE kd_pelajaran = 'ZZP'",
			"DELETE FROM pelajaran WHERE kd_pelajaran = 'ZZP'", "DELETE FROM peserta WHERE uid LIKE 'ZZ%'",
			"DELETE FROM guru WHERE idg = 'ZZG'", "DELETE FROM guru_koordinasi WHERE idg = 'ZZG'",
			"DELETE FROM vidcon_submit WHERE uid LIKE 'ZZ%'", "DELETE FROM vidcon WHERE idg = 'ZZG'",
			"DELETE FROM berita_order WHERE id_peserta LIKE 'ZZ%' OR invoice LIKE 'ZZ%'",
			"DELETE h FROM berita_price h JOIN berita_paket p USING (id_berita_paket) WHERE p.nama_paket LIKE 'ZZ%'",
			"DELETE FROM berita_paket WHERE nama_paket LIKE 'ZZ%'",
			"DELETE FROM komentar WHERE id_user = 'ZZ'", "DELETE FROM berita_komentar WHERE id_berita IN (900001, 900002)",
			"DELETE FROM berita_alias WHERE id_berita = 900001", "DELETE FROM berita WHERE id_berita IN (900001, 900002)",
			"DELETE FROM youtube WHERE nama LIKE 'ZZ%'",
		} {
			jalankan(t, db, q)
		}
	}
	bersihkan()
	t.Cleanup(bersihkan)
	return db, routes(config.Config{}, db)
}

// Jalankan juga dengan TZ=UTC: jam harus tetap WIB di server mana pun.
func TestJamSelaluWIB(t *testing.T) {
	if got := time.Unix(0, 0).Format("15:04 MST"); got != "07:00 WIB" {
		t.Errorf("jam 00:00 UTC ditulis %s, harusnya 07:00 WIB", got)
	}
}

func jalankan(t *testing.T, db *gorm.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func nilai(t *testing.T, db *gorm.DB, sql string, args ...any) string {
	t.Helper()
	r, err := database.First(db.Raw(sql, args...))
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return r.Str("n")
}

func panggil(rt *httpx.Router, method, path string) (int, string) {
	w := httptest.NewRecorder()
	rt.ServeHTTP(w, httptest.NewRequest(method, "/api/migrasi/"+path, nil))
	return w.Code, w.Body.String()
}

func siapkanUjian(t *testing.T, db *gorm.DB) {
	jalankan(t, db, "INSERT INTO peserta (uid, userid, nama, password, verification, statusaktif, kelas, jenis_ujian) VALUES ('ZZ1', 'zz1', 'Uji', 'rahasiapw', 'rahasiaver', 'YES', 'I', 1), ('ZZ2', 'zz2', 'Uji2', 'rahasiapw', 'rahasiaver', 'YES', 'I', 1)")
	jalankan(t, db, "INSERT INTO pelajaran (kd_pelajaran, nm_pelajaran, status_pelajaran) VALUES ('ZZP', 'TryOut Uji', 1)")
	jalankan(t, db, "INSERT INTO soal (kd_soal, kd_soal_statis, soal, kunci) VALUES ('ZZ1', 'ZZA1', 'x', 'A'), ('ZZ2', 'ZZA2', 'x', 'B'), ('ZZ3', 'ZZB1', 'x', 'C'), ('ZZ4', 'ZZB2', 'x', 'D')")
	jalankan(t, db, "INSERT INTO soal_latihan (kd_soal_latihan, kd_soal, kd_pelajaran, kelas, jenis_ujian, no_urut, waktu) VALUES ('ZZL1', 'ZZ1', 'ZZP', 'I', 1, 1, 60)")
	jalankan(t, db, "INSERT INTO soal_ujian (kd_soal_ujian, kd_soal, kd_pelajaran, kelas, jenis_ujian, no_urut, waktu) VALUES ('ZZU1', 'ZZ1', 'ZZP', 'I', 1, 1, 60)")
	jalankan(t, db, "INSERT INTO ujian (noujian, uid, ujianke, tanggal, status, kd_pelajaran, kelas, jenis_ujian, jenis) VALUES ('ZZ000001', 'ZZ1', 2, CONCAT(CURDATE(), ' 10:11:12'), 'AKTIF', 'ZZP', 'I', 1, 'tryout')")
	jalankan(t, db, "INSERT INTO ujianhasil (noujian, jumbenar, nilai, jumlah_soal, tgl_ambil) VALUES ('ZZ000001', 0, 0, 4, NOW())")
	jalankan(t, db, "INSERT INTO ujian_detail (noujian, kd_soal, jawab, no) VALUES ('ZZ000001', 'ZZ1', NULL, 0), ('ZZ000001', 'ZZ2', NULL, 1), ('ZZ000001', 'ZZ3', NULL, 2), ('ZZ000001', 'ZZ4', NULL, 3)")
}

func TestUjianDanLaporan(t *testing.T) {
	db, rt := buka(t)
	siapkanUjian(t, db)
	const latihan = "home/latihan/"
	harus := func(method, path string, code int) string {
		t.Helper()
		c, body := panggil(rt, method, path)
		if c != code {
			t.Errorf("%s %s: %d %s", method, path, c, body)
		}
		return body
	}

	const paketDetail = "admin/hasil/ujian/tryout/detail?kd_pelajaran=ZZP&jenis_ujian=1&kelas=I&ke=2"
	if body := harus("POST", paketDetail, 200); !strings.Contains(body, `"kunci":null`) {
		t.Errorf("kunci terkirim selama tryout berjalan: %s", body)
	}
	barisDaftar := func() string {
		t.Helper()
		var page struct {
			Data []json.RawMessage `json:"data"`
		}
		json.Unmarshal([]byte(harus("GET", "admin/hasil/ujian/tampil/1", 200)), &page)
		for _, r := range page.Data {
			if strings.Contains(string(r), "ZZ000001") {
				return string(r)
			}
		}
		t.Fatal("tryout uji tidak ada di daftar")
		return ""
	}
	jalankan(t, db, "INSERT INTO soal (kd_soal, kd_soal_statis, soal, kunci) VALUES ('ZZ9', 'ZZC1', 'x', 'A')")
	harus("DELETE", "admin/bank/soal/delete/ZZ9", 204)
	harus("DELETE", "admin/bank/soal/delete/ZZ1", 409) // ada di paket
	harus("DELETE", "admin/bank/soal/delete/ZZ4", 409) // hanya ada di ujian peserta
	if n := nilai(t, db, "SELECT COUNT(*) AS n FROM soal WHERE kd_soal LIKE 'ZZ%'"); n != "4" {
		t.Errorf("soal uji tersisa %s, harusnya 4", n)
	}

	if body := barisDaftar(); strings.Contains(body, `"kunci":"A"`) || !strings.Contains(body, `{"kunci":null}`) {
		t.Errorf("daftar tryout berjalan: %s", body)
	}

	for saring, ada := range map[string]bool{
		"q=ZZ000001&jenis_ujian=1&kelas=I": true, "q=TryOut+Uji": true,
		"urut=-noujian": true, "urut=noujian": false, "q=ZZ000001&urut=-nilai": true, "q=ZZ000001&urut=1;DROP": true,
		"q=ZZ000001&kelas=II": false, "q=ZZ000001&jenis_ujian=2": false, "q=ZZ%25": false, "q=ZZ_00001": false,
	} {
		if body := harus("GET", "admin/hasil/ujian/tampil/1?"+saring, 200); strings.Contains(body, "ZZ000001") != ada {
			t.Errorf("saringan %s: harusnya ada=%v", saring, ada)
		}
	}

	for soal, jawab := range map[string]string{"ZZ1": "A", "ZZ2": "B", "ZZ3": "A"} {
		harus("POST", latihan+"storejawaban?noujian=ZZ000001&kd_soal="+soal+"&jawab="+jawab, 204)
	}
	harus("POST", latihan+"storejawaban?noujian=ZZ000001&kd_soal=ZZ1&jawab=A", 204) // nilai yang sama tetap sukses
	harus("POST", latihan+"hitungHasil?noujian=ZZ000001&status=SELESAI", 204)
	harus("POST", latihan+"storejawaban?noujian=ZZ000001&kd_soal=ZZ3&jawab=C", 409)
	if body := harus("POST", latihan+"mobile/storejawaban?noujian=ZZ000001&kd_soal=ZZ3&jawab=C", 200); !strings.Contains(body, `"response":409`) {
		t.Errorf("mobile: %s", body)
	}
	jalankan(t, db, "UPDATE ujian_detail SET jawab = 'C' WHERE noujian = 'ZZ000001' AND kd_soal = 'ZZ3'") // seolah jawaban lolos
	harus("POST", latihan+"hitungHasil?noujian=ZZ000001&status=SELESAI", 204)
	harus("POST", latihan+"hitungHasil?noujian=ZZ000001&status=AKTIF", 409)
	if n := nilai(t, db, "SELECT CONCAT(status, nilai) AS n FROM ujian JOIN ujianhasil USING (noujian) WHERE noujian = 'ZZ000001'"); n != "SELESAI2" {
		t.Errorf("setelah diselesaikan dua kali: %s", n)
	}
	jalankan(t, db, "UPDATE ujian_detail SET jawab = 'A' WHERE noujian = 'ZZ000001' AND kd_soal = 'ZZ3'")

	if body := harus("POST", paketDetail, 200); !strings.Contains(body, `"kunci":"A"`) {
		t.Errorf("laporan tryout selesai kehilangan kunci: %s", body)
	}
	if body := barisDaftar(); !strings.Contains(body, `"kunci":"A"`) {
		t.Errorf("daftar tryout selesai: %s", body)
	}
	if body := harus("GET", "report/mobile/analis/ujian?uid=ZZ1&jenis=tryout&kd_pelajaran=ZZP", 200); !strings.Contains(body, `[[1,"ZZA",2,1,2],[2,"ZZB",2,0,0]]`) {
		t.Errorf("nilai per topik: %s", body)
	}

	// Kunci yang tidak ada (NULL) tidak boleh cocok dengan jawaban kosong.
	jalankan(t, db, "INSERT INTO ujian_detail (noujian, kd_soal, jawab, no) VALUES ('ZZ000001', 'ZZ9', NULL, 4)")
	if body := harus("GET", "report/AnalisaHasil/ZZ1", 200); !strings.Contains(body, `"totalbetul":2`) {
		t.Errorf("jawaban kosong dihitung benar: %s", body)
	}

	jalankan(t, db, "INSERT INTO ujian (noujian, uid, ujianke, tanggal, status, kd_pelajaran, kelas, jenis_ujian, jenis) VALUES ('ZZ000002', 'ZZ1', 7, DATE_ADD(CURDATE(), INTERVAL 1 DAY), 'SELESAI', 'ZZP', 'I', 1, 'latihan')")
	body := harus("GET", "home/InfoPeserta/ZZ1", 200)
	if !strings.Contains(body, `"status":{"ujianke":2}`) { // besok pukul 00:00 tidak ikut
		t.Errorf("ujian hari ini pukul 10 tidak ditemukan: %s", body)
	}
	for _, path := range []string{"home/InfoPeserta/ZZ1", "admin/peserta/ListPeserta?nama=Uji", "admin/peserta/DetailPeserta/ZZ1"} {
		if body := harus("GET", path, 200); strings.Contains(body, "verification") || strings.Contains(body, "rahasia") || !strings.Contains(body, "ZZ1") {
			t.Errorf("%s membocorkan data rahasia", path)
		}
	}
	if body := harus("POST", "home/mobile/Latihan?uid=ZZ1&jenis=latihan", 200); strings.Contains(body, "verification") || !strings.Contains(body, "ZZ1") {
		t.Error("mobile/Latihan membocorkan verification")
	}
}

// Menjawab dan menyelesaikan bersamaan: nilai yang tersimpan harus cocok dengan jawaban yang tersimpan.
func TestUjianBalapan(t *testing.T) {
	db, rt := buka(t)
	siapkanUjian(t, db)
	for putaran := range 15 {
		jalankan(t, db, "UPDATE ujian SET status = 'AKTIF' WHERE noujian = 'ZZ000001'")
		jalankan(t, db, "UPDATE ujian_detail SET jawab = NULL WHERE noujian = 'ZZ000001'")
		var wg sync.WaitGroup
		for _, path := range []string{
			"storejawaban?kd_soal=ZZ1&jawab=A", "storejawaban?kd_soal=ZZ2&jawab=B", "hitungHasil?status=SELESAI",
			"storejawaban?kd_soal=ZZ3&jawab=C", "storejawaban?kd_soal=ZZ4&jawab=D", "hitungHasil?status=SELESAI",
		} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if code, body := panggil(rt, "POST", "home/latihan/"+path+"&noujian=ZZ000001"); code != 204 && code != 409 {
					t.Errorf("%s: %d %s", path, code, body)
				}
			}()
		}
		wg.Wait()
		tersimpan := nilai(t, db, "SELECT nilai AS n FROM ujianhasil WHERE noujian = 'ZZ000001'")
		benar := nilai(t, db, "SELECT COUNT(*) AS n FROM ujian_detail d JOIN soal s USING (kd_soal) WHERE d.noujian = 'ZZ000001' AND d.jawab = s.kunci")
		if tersimpan != benar {
			t.Fatalf("putaran %d: nilai %s, jawaban benar %s", putaran, tersimpan, benar)
		}
	}
}

func TestPembayaranDanPaket(t *testing.T) {
	db, rt := buka(t)
	hitung := func(sql string) string { t.Helper(); return nilai(t, db, "SELECT COUNT(*) AS n FROM "+sql) }

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			path := fmt.Sprintf("langganan/storeorderberita?id_peserta=ZZ%d&id_berita_paket=2&id_price=1&total_harga=10000", i)
			if code, body := panggil(rt, "POST", path); code != 204 {
				t.Errorf("order tanpa invoice: %d %s", code, body)
			}
		}()
	}
	wg.Wait()
	if n := hitung("berita_order WHERE id_peserta LIKE 'ZZ%' AND invoice LIKE 'PB%BRTIL'"); n != "8" {
		t.Errorf("order tersimpan: %s", n)
	}

	jalankan(t, db, "INSERT INTO berita_order (invoice, id_langganan, id_berita_paket, id_price, tab_order, status_order, expired) VALUES ('ZZINV', 1, 2, 1, 'checkout', 'requested', '2020-01-02')")
	const utuh = "berita_order WHERE invoice = 'ZZINV' AND bukti_pembayaran IS NULL AND expired = '2020-01-02' AND status_order = 'requested'"
	for path, want := range map[string]int{
		"langganan/bukti_bayar?invoice=ZZINV": 400, "langganan/bukti_bayar?invoice=ZZINV&bukti_pembayaran=": 400,
		"langganan/bukti_bayar?invoice=ZZX&bukti_pembayaran=a.jpg":                                    404,
		"admin/berita/bukti_bayar?invoice=ZZINV&bukti_pembayaran=&submit=approved&expired=2030-01-01": 400,
		"admin/berita/bukti_bayar?invoice=ZZX&bukti_pembayaran=a.jpg":                                 404,
	} {
		if code, body := panggil(rt, "POST", path); code != want || hitung(utuh) != "1" {
			t.Errorf("%s: %d %s", path, code, body)
		}
	}
	if code, _ := panggil(rt, "GET", "admin/berita/Update_transaksi?invoice=ZZX"); code != 404 {
		t.Errorf("setujui invoice yang tidak ada: %d", code)
	}
	for range 2 { // yang kedua menulis nilai yang sama, bukan "tidak ditemukan"
		if code, body := panggil(rt, "GET", "admin/berita/Update_transaksi?invoice=ZZINV"); code != 200 {
			t.Errorf("setujui: %d %s", code, body)
		}
	}
	if n := hitung("berita_order WHERE invoice = 'ZZINV' AND status_order = 'approved' AND tab_order = 'selesai'"); n != "1" {
		t.Error("order tidak disetujui")
	}

	const paket = "admin/berita/store_paket?nama_paket=ZZpaket&kategori=berbayar&duration=1&type=bulan&price="
	if code, _ := panggil(rt, "GET", paket); code != 400 || hitung("berita_paket WHERE nama_paket LIKE 'ZZ%'") != "0" {
		t.Errorf("paket tanpa harga: %d", code)
	}
	if code, body := panggil(rt, "GET", paket+"500"); code != 200 {
		t.Fatalf("paket baru: %d %s", code, body)
	}
	id := nilai(t, db, "SELECT id_berita_paket AS n FROM berita_paket WHERE nama_paket = 'ZZpaket'")
	harga := nilai(t, db, "SELECT id_price AS n FROM berita_price WHERE id_berita_paket = ?", id)
	ubah := "admin/berita/update_paket?kategori=berbayar&id_berita_paket=" + id + "&nama_paket=ZZlain&price="
	for path, want := range map[string]int{ubah + "700&id_price=99999999": 404, ubah + "700&id_price=1": 404, ubah + "&id_price=" + harga: 400} {
		if code, _ := panggil(rt, "GET", path); code != want || hitung("berita_paket WHERE nama_paket LIKE 'ZZ%'") != "1" || hitung("berita_price WHERE id_price = 1 AND price = 10000 AND id_berita_paket = 2") != "1" {
			t.Errorf("%s: %d, paket baru tanpa harga atau harga paket lain berubah", path, code)
		}
	}
	if code, _ := panggil(rt, "GET", ubah+"700&id_price="+harga); code != 204 || hitung("berita_paket JOIN berita_price USING (id_berita_paket) WHERE nama_paket = 'ZZlain' AND price = 700") != "1" {
		t.Errorf("ubah paket: %d", code)
	}
}

func TestKomentarDanAlias(t *testing.T) {
	db, rt := buka(t)
	jalankan(t, db, "INSERT INTO berita (id_berita, judul) VALUES (900001, 'a'), (900002, 'b')")
	jalankan(t, db, "INSERT INTO berita_komentar (id_berita, status) VALUES (900001, 'true'), (900002, 'true')")
	const kirim = "home/komentar?id_user=ZZ&belongs_to=peserta&komentar=uji&id_berita="
	if code, body := panggil(rt, "POST", kirim+"900001"); code != 200 {
		t.Fatal(code, body)
	}
	induk := nilai(t, db, "SELECT id AS n FROM komentar WHERE id_user = 'ZZ'")
	for berita, want := range map[string]int{"900001": 200, "900002": 400} {
		if code, body := panggil(rt, "POST", kirim+berita+"&id_parent="+induk); code != want {
			t.Errorf("balasan di berita %s: %d %s", berita, code, body)
		}
	}
	if n := nilai(t, db, "SELECT COUNT(*) AS n FROM komentar WHERE id_user = 'ZZ'"); n != "2" {
		t.Errorf("komentar tersimpan: %s", n)
	}

	const suara = "editor/update_suara?id_berita=900001&judul=baru"
	for _, c := range []struct{ query, alias string }{{"&nama_alias=samaran", "samaran"}, {"", "samaran"}, {"&nama_alias=", ""}} {
		if code, _ := panggil(rt, "POST", suara+c.query); code != 200 {
			t.Errorf("%q: %d", c.query, code)
		}
		if got := nilai(t, db, "SELECT MAX(nama_alias) AS n FROM berita_alias WHERE id_berita = 900001"); got != c.alias {
			t.Errorf("setelah %q alias %q", c.query, got)
		}
	}
}

func TestVidcon(t *testing.T) {
	db, rt := buka(t)
	siapkanUjian(t, db)
	jalankan(t, db, "INSERT INTO guru (idg, namag, userg, passg, statusaktif) VALUES ('ZZG', 'Guru Uji', 'zzg', 'rahasiapw', 'YES')")
	harus := func(method, path string) map[string]any {
		t.Helper()
		code, body := panggil(rt, method, path)
		if code != 200 || strings.Contains(body, "passg") || strings.Contains(body, "rahasia") || strings.Contains(body, "verification") {
			t.Fatalf("%s: %d, atau data rahasia ikut terkirim", path, code)
		}
		out := map[string]any{}
		json.Unmarshal([]byte(body), &out)
		return out
	}
	baris := func(data any, kunci string, nilai any) (out []map[string]any) {
		for _, r := range data.([]any) {
			if m := r.(map[string]any); m[kunci] == nilai {
				out = append(out, m)
			}
		}
		return out
	}
	const v = "admin/vidcon/"
	id := harus("POST", v+"store_vidcon?idg=ZZG&kelas=1&jenis_ujian=1&title=Uji&code=abc&jadwal=2021-03-24T15:30")["data"].(float64)
	q := fmt.Sprintf("?id_vidcon=%.0f", id)
	if n := len(baris(harus("GET", v+"TampilJadwal")["data"], "id_vidcon", id)); n != 0 {
		t.Error("jadwal tanpa peserta ikut tampil")
	}
	harus("GET", v+"add_peserta"+q+"&uid=ZZ1")
	harus("GET", v+"add_peserta"+q+"&uid=ZZ2")
	jadwal := baris(harus("GET", v+"TampilJadwal")["data"], "id_vidcon", id)
	if len(jadwal) != 2 || jadwal[0]["total_peserta"] != 2.0 || jadwal[0]["namag"] != "Guru Uji" || jadwal[0]["status"] != "Belum" ||
		jadwal[0]["code"] != "abc" || jadwal[0]["jadwal"] != "Wednesday, March 24, 2021 3:30 PM" {
		t.Errorf("jadwal: %v", jadwal)
	}
	harus("GET", v+"remove_peserta"+q+"&uid=ZZ2")
	daftar := harus("GET", fmt.Sprintf("%slist_peserta?id=%.0f", v, id))
	if len(baris(daftar["data"], "uid", "ZZ1")) != 1 || len(baris(daftar["peserta"], "uid", "ZZ1")) != 0 || len(baris(daftar["peserta"], "uid", "ZZ2")) != 1 {
		t.Error("daftar peserta salah")
	}
	harus("POST", v+"update_vidcon"+q+"&title=Baru")
	if edit := harus("GET", v+"edit_vidcon"+q)["data"].(map[string]any); edit["title"] != "Baru" || edit["code"] != "abc" || edit["jadwal"] != "2021-03-24T03:30" {
		t.Errorf("edit: %v", edit)
	}
	harus("GET", v+"del_vidcon"+q)
	if n := nilai(t, db, "SELECT (SELECT COUNT(*) FROM vidcon WHERE id_vidcon = ?) + (SELECT COUNT(*) FROM vidcon_submit WHERE id_vidcon = ?) AS n", id, id); n != "0" {
		t.Errorf("sisa setelah dihapus: %s", n)
	}
	if len(baris(harus("GET", v+"Get_Guru")["data"], "idg", "ZZG")) != 1 || len(harus("GET", v+"Get_kelas")["data"].([]any)) == 0 || len(harus("GET", v+"Get_jenis_ujian")["data"].([]any)) == 0 {
		t.Error("pilihan form kosong")
	}

	jalankan(t, db, `INSERT INTO youtube (nama, link, status, start, finish) VALUES
		('ZZ lalu1', 'https://youtu.be/aaaaaaaaaaa', 'Aktif', '2001-02-03 04:05:06', '2001-02-03 05:06:07'),
		('ZZ lalu2', 'https://youtu.be/bbbbbbbbbbb', 'Aktif', '2002-02-03 04:05:06', '2002-02-03 05:06:07'),
		('ZZ kini', 'https://youtu.be/ccccccccccc', 'Aktif', NOW() - INTERVAL 1 HOUR, NOW() + INTERVAL 1 HOUR),
		('ZZ nanti', 'https://youtu.be/ddddddddddd', 'Aktif', NOW() + INTERVAL 1 DAY, NOW() + INTERVAL 2 DAY),
		('ZZ mati', 'https://youtu.be/eeeeeeeeeee', 'Tidak Aktif', '2003-02-03 04:05:06', '2003-02-03 05:06:07')`)
	nama := func(body map[string]any) (out string) {
		for _, r := range body["data"].([]any) {
			out += strings.TrimPrefix(r.(map[string]any)["nama"].(string), "ZZ ") + " "
		}
		return out
	}
	for path, want := range map[string]string{
		"live?search=ZZ": "nanti kini mati lalu2 lalu1 ", "live?search=ZZ&limit=2&page=2": "mati lalu2 ",
		"live?search=ZZ&status=Tidak%20Aktif": "mati ", "live/recent?search=ZZ": "lalu2 lalu1 ",
		"live/recent?search=ZZ&limit=1&page=2": "lalu1 ",
	} {
		if got := nama(harus("GET", path)); got != want {
			t.Errorf("%s: %q", path, got)
		}
	}
	recent := harus("GET", "live/recent?search=ZZ&limit=1&page=2")
	if recent["total"] != 2.0 || recent["lastPage"] != 2.0 || recent["data"].([]any)[0].(map[string]any)["finish"] != "2/3/2001 5:6:7" {
		t.Errorf("recent: %v", recent)
	}
	if !strings.Contains(nama(harus("GET", "live/scheduled")), "nanti ") {
		t.Error("jadwal mendatang tidak tampil")
	}
	if live := harus("GET", "live/now"); live["data"] == nil || len(live["data"].(map[string]any)["link"].(string)) != 11 {
		t.Errorf("live/now: %v", live)
	}
}
