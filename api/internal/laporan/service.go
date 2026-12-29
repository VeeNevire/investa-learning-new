// Package laporan: Hasil ujian, analisa, statistik.
package laporan

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	// Hasil dan analisa ujian
	HasilUjian(ctx context.Context, uid string) ([]row.Row, error)
	HasilUjianMobile(ctx context.Context, uid string, page int) ([]row.Row, error)
	HasilUjianKoor(ctx context.Context, idg string) ([]row.Row, error)
	NamaGuru(ctx context.Context, idg string) ([]row.Row, error)
	Peserta(ctx context.Context, uid string) (row.Row, error)
	TryoutPeserta(ctx context.Context, uid string, jenisUjian, kelas any) ([]row.Row, error)
	NilaiTopik(ctx context.Context, uid string) ([]row.Row, error)
	SiswaAnalis(ctx context.Context, idg string) ([]row.Row, error)
	KoorPeserta(ctx context.Context, uid string) (row.Row, error)
	PesertaKoor(ctx context.Context, idg string) (row.Row, error)
	RingkasanKoor(ctx context.Context, idg string) ([]row.Row, error)
	PelajaranTersedia(ctx context.Context, jenisUjian, kelas any) ([]row.Row, error)
	TryoutKoor(ctx context.Context, idg, kdPelajaran string) ([]row.Row, error)
	Pelajaran(ctx context.Context, kdPelajaran string) (row.Row, error)
	PelajaranSelesai(ctx context.Context, uid, jenis string) ([]row.Row, error)
	SoalPerTopik(ctx context.Context, uid, jenis, kdPelajaran string) ([]row.Row, error)
	NilaiUjian(ctx context.Context, uid, jenis string) ([]row.Row, error)

	// Hasil tryout untuk admin
	DaftarTryout(ctx context.Context, page int, f Saring) (row.Page, error)
	Tryout(ctx context.Context, noujian string) (row.Row, error)
	Jawaban(ctx context.Context, noujian []string) ([]row.Row, error)
	SoalTerjawab(ctx context.Context, noujian string) ([]row.Row, error)
	PelajaranKoor(ctx context.Context, idg string) ([]row.Row, error)
	SoalTryout(ctx context.Context, p Paket) ([]row.Row, error)
	JumlahTryout(ctx context.Context, p Paket) (int64, error)
	JumlahBerjalan(ctx context.Context, p Paket) (int64, error)
	JawabanPerSoal(ctx context.Context, p Paket) ([]row.Row, error)

	// Statistik berita
	Kategori(ctx context.Context) ([]row.Row, error)
	TotalAkses(ctx context.Context) ([]row.Row, error)
	JumlahAkses(ctx context.Context, m Masa) ([]row.Row, error)
	JumlahPengunjung(ctx context.Context, m Masa) ([]row.Row, error)
	Pengunjung(ctx context.Context, kategori string) ([]row.Row, error)
}

// Saring membatasi daftar tryout untuk admin. Kolom kosong tidak membatasi apa pun.
type Saring struct {
	Kata       string // bagian dari nomor ujian, uid, nama peserta, atau nama pelajaran
	JenisUjian string
	Kelas      string
	Urut       string // kunci urutTryout; awalan "-" berarti dari yang terbesar
}

// Paket menentukan satu paket tryout. Ke adalah percobaan keberapa.
type Paket struct {
	KdPelajaran, JenisUjian, Kelas, Ke string
}

// Masa adalah rentang waktu akses berita: dari Mulai sampai sebelum Sebelum. Nilai kosong berarti semua.
type Masa struct {
	Mulai, Sebelum time.Time
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo}
}

func (s *Service) HasilUjian(ctx context.Context, uid string) ([]row.Row, error) {
	rows, err := s.Repository.HasilUjian(ctx, uid)
	for _, r := range bungkusWaktu(rows) {
		r["tgl_ambil"] = moment.Format(r["tgl_ambil"], "Mon Jan 02 2006 15:04:05 GMT-0700")
	}
	return rows, err
}

func (s *Service) HasilUjianMobile(ctx context.Context, uid string, page int) ([]row.Row, error) {
	rows, err := s.Repository.HasilUjianMobile(ctx, uid, page)
	return bungkusWaktu(rows), err
}

func (s *Service) HasilUjianKoor(ctx context.Context, idg string) ([]row.Row, error) {
	rows, err := s.Repository.HasilUjianKoor(ctx, idg)
	for _, r := range bungkusWaktu(rows) {
		r["tanggal"] = moment.Format(r["tanggal"], "02 January 2006")
		r["tgl_ambil"] = r["tanggal"]
	}
	return rows, err
}

// bungkusWaktu menulis lama ujian dengan bentuk API lama: {"waktu": {"waktu": 120}}.
func bungkusWaktu(rows []row.Row) []row.Row {
	for _, r := range rows {
		if r["waktu"] != nil {
			r["waktu"] = row.Row{"waktu": r["waktu"]}
		}
	}
	return rows
}

// AnalisaHasil merinci tiap tryout peserta per topik. rata2 satu topik adalah jumlah jawaban betulnya
// sejak tryout pertama pelajaran itu, dibagi urutan tryout-nya.
func (s *Service) AnalisaHasil(ctx context.Context, uid string) (map[string]any, error) {
	peserta, err := s.Peserta(ctx, uid)
	if err != nil {
		return nil, err
	}
	if peserta == nil {
		return nil, errors.New("AnalisaHasil: peserta tidak ditemukan")
	}
	ujian, err := s.TryoutPeserta(ctx, uid, peserta["jenis_ujian"], peserta["kelas"])
	if err != nil {
		return nil, err
	}
	nilai, err := s.NilaiTopik(ctx, uid)
	if err != nil {
		return nil, err
	}

	perUjian, sejauhIni := map[string][]row.Row{}, map[[2]string]float64{}
	for _, t := range nilai {
		k := [2]string{t.Str("kd_pelajaran"), t.Str("kd_soal_statis")}
		sejauhIni[k] += t.Num("betul")
		no := t.Str("noujian")
		perUjian[no] = append(perUjian[no], row.Row{
			"kd_soal_statis": t["kd_soal_statis"], "betul": t["betul"], "jumlahSoal": t["jumlahSoal"], "rata2": sejauhIni[k],
		})
	}

	var semuaTopik []string
	ke, totalRata := 0, 0.0
	for i, u := range ujian {
		if i > 0 && u["kd_pelajaran"] == ujian[i-1]["kd_pelajaran"] {
			ke++
		} else {
			ke = 1
		}
		topik := append([]row.Row{}, perUjian[u.Str("noujian")]...)
		var soal, betul, rata float64
		var daftarBetul, daftarRata []string
		for _, t := range topik {
			rata2 := t.Num("rata2") / float64(ke)
			t["rata2"] = rata2
			soal, betul, rata = soal+t.Num("jumlahSoal"), betul+t.Num("betul"), rata+rata2
			daftarBetul, daftarRata = append(daftarBetul, angka(t.Num("betul"))), append(daftarRata, angka(rata2))
			semuaTopik = append(semuaTopik, "'"+t.Str("kd_soal_statis")+"'")
		}
		totalRata += rata

		u["tanggal"] = moment.Format(u["tanggal"], "2-01-2006")
		u["ujianke"], u["kodeStatis"] = ke, topik
		u["totalsoal"], u["totalbetul"], u["totalRata2"] = soal, betul, rata
		u["nilaibetul"] = "{ name:'Nilai Akhir',data : [" + strings.Join(daftarBetul, ",") + "," + angka(betul) + "]}"
		u["nilairata2"] = "{ name :'Nilai Rata2',data : [" + strings.Join(daftarRata, ",") + "," + angka(rata) + "]}"
	}
	peserta["rata_rata"] = toFixed2(totalRata / float64(len(ujian)))
	return map[string]any{
		"jenis_ujian": peserta,
		"hasilPel":    ujian,
		"pelajaran":   "[" + strings.Join(semuaTopik, ",") + ",'Total']",
	}, nil
}

func (s *Service) SiswaAnalis(ctx context.Context, idg string) ([]row.Row, error) {
	rows, err := s.Repository.SiswaAnalis(ctx, idg)
	for _, r := range rows {
		r["hasil"] = r.Int("hasil") == 1
	}
	return rows, err
}

// SummaryAll merangkum peserta seorang koordinator, atau nil jika ia tidak punya peserta.
func (s *Service) SummaryAll(ctx context.Context, idg string) ([]row.Row, error) {
	koor, err := s.PesertaKoor(ctx, idg)
	if err != nil || koor == nil {
		return nil, err
	}
	return s.ringkasan(ctx, idg, func(r row.Row) (jumlahTo string, vidcon any) {
		if r.Int("tryout") > 0 {
			jumlahTo = r.Str("pelajaran_selesai")
		}
		return jumlahTo, r["vidcon"]
	})
}

// PesertaSummaryAll seperti SummaryAll, untuk peserta: yang dirangkum semua peserta di bawah koordinatornya.
func (s *Service) PesertaSummaryAll(ctx context.Context, uid string) ([]row.Row, error) {
	koor, err := s.KoorPeserta(ctx, uid)
	if err != nil || koor == nil {
		return nil, err
	}
	return s.ringkasan(ctx, koor.Str("idg"), func(r row.Row) (string, any) {
		// Sama dengan API lama: total_vidcon di sini berisi jumlah sesi akses, bukan vidcon.
		return r.Str("pelajaran_tersedia"), r["sesi"]
	})
}

func (s *Service) ringkasan(ctx context.Context, idg string, beda func(row.Row) (jumlahTo string, vidcon any)) ([]row.Row, error) {
	rows, err := s.RingkasanKoor(ctx, idg)
	out := make([]row.Row, len(rows))
	for i, r := range rows {
		jumlahTo, vidcon := beda(r)
		out[i] = row.Row{
			"uid": r["uid"], "userid": r["userid"], "nama": r["nama"],
			"total_tryout": r["tryout"], "total_latihan": r["latihan"],
			"jumlah_to":         jumlahTo,
			"total_rata":        limaHuruf(r.Num("nilai_tryout") / r.Num("tryout")),
			"total_akses_menit": limaHuruf(r.Num("jam")*60 + r.Num("menit") + r.Num("detik")/60),
			"total_vidcon":      vidcon,
		}
	}
	return out, err
}

func (s *Service) PelSummaryPertryout(ctx context.Context, idg string) ([]row.Row, error) {
	peserta, err := s.PesertaKoor(ctx, idg)
	if err != nil {
		return nil, err
	}
	if peserta == nil {
		return nil, errors.New("Pel_SummaryPertryout: koordinator tidak punya peserta")
	}
	return s.PelajaranTersedia(ctx, peserta["jenis_ujian"], peserta["kelas"])
}

// SummaryPertryout berisi tiga tryout pertama tiap peserta untuk satu pelajaran dan rata-ratanya.
func (s *Service) SummaryPertryout(ctx context.Context, idg, kdPelajaran string) (data []row.Row, pelajaran any, err error) {
	data, pelajaran = []row.Row{}, 0
	if kdPelajaran == "" {
		return data, pelajaran, nil
	}
	rows, err := s.TryoutKoor(ctx, idg, kdPelajaran)
	if err != nil {
		return nil, nil, err
	}
	hasil := map[string][]row.Row{}
	for _, r := range rows {
		uid := r.Str("uid")
		sebelumnya := hasil[uid]
		n := len(sebelumnya)
		if n == 0 {
			data = append(data, row.Row{"idg": r["idg"], "uid": r["uid"], "nama": r["nama"]})
		}
		if n == 3 {
			continue
		}
		r["total"] = r.Num("nilai")
		if n > 0 && sebelumnya[n-1]["noujian"] == r["noujian"] { // hasilnya tersimpan dua kali: yang dipakai yang pertama
			r["total"] = sebelumnya[n-1]["total"]
		}
		hasil[uid] = append(sebelumnya, r.Drop("idg", "nama"))
	}
	for _, p := range data {
		ujian, total := hasil[p.Str("uid")], 0.0
		for _, u := range ujian {
			total += u.Num("total")
		}
		p["hasil"], p["totalrata"] = ujian, limaHuruf(total/float64(len(ujian)))
	}
	nama, err := s.Pelajaran(ctx, kdPelajaran)
	if nama != nil {
		pelajaran = nama["nm_pelajaran"]
	}
	return data, pelajaran, err
}

func (s *Service) MobileAnalisJenisUjian(ctx context.Context, uid, jenis string) ([]row.Row, error) {
	rows, err := s.PelajaranSelesai(ctx, uid, jenis)
	return append(rows, row.Row{"kd_pelajaran": "ALL", "nm_pelajaran": "SUMMARY"}), err
}

// MobileAnalisUjian merinci ujian satu pelajaran. Pelajaran kosong berarti pelajaran pertama yang sudah
// selesai, dan "ALL" berarti ringkasan semua ujian (summary).
func (s *Service) MobileAnalisUjian(ctx context.Context, uid, jenis, kdPelajaran string) (data []row.Row, summary bool, err error) {
	if kdPelajaran == "" {
		selesai, err := s.PelajaranSelesai(ctx, uid, jenis)
		if err != nil {
			return nil, false, err
		}
		kdPelajaran = "ALL"
		if len(selesai) > 0 {
			kdPelajaran = selesai[0].Str("kd_pelajaran")
		}
	}
	if kdPelajaran == "ALL" {
		rows, err := s.NilaiUjian(ctx, uid, jenis)
		return []row.Row{ringkasanUjian(rows)}, true, err
	}
	rows, err := s.SoalPerTopik(ctx, uid, jenis, kdPelajaran)
	return analisaTopik(rows), false, err
}

// analisaTopik menyusun tabel dan grafik per ujian. rows urut per ujian. Nilai terakhir satu topik
// adalah jumlah jawaban betulnya, dan rata-ratanya jumlah itu dibagi ujianke.
//
// Di API lama nilainya selalu 0: jawaban benar disimpan di kunci "userid" tetapi dihitung dari
// kunci "benar" yang tidak pernah ada.
func analisaTopik(rows []row.Row) []row.Row {
	out := []row.Row{}
	for i := 0; i < len(rows); {
		ujian := rows[i]
		topik, tabel, nilaiRata, nilaiAkhir := []any{}, []any{}, []any{}, []any{}
		for ; i < len(rows) && rows[i]["noujian"] == ujian["noujian"]; i++ {
			t := rows[i]
			betul := t.Num("betul")
			var rata any // pembagian dengan nol di JavaScript menjadi null di JSON
			if ke := ujian.Num("ujianke"); ke != 0 {
				rata = betul / ke
			}
			topik = append(topik, t["topik"])
			tabel = append(tabel, []any{len(topik), t["topik"], t["jumlah"], rata, betul})
			nilaiRata = append(nilaiRata, row.Row{"y": rata})
			nilaiAkhir = append(nilaiAkhir, row.Row{"y": betul})
		}
		ujian.Drop("topik", "jumlah", "betul")
		ujian["table"] = row.Row{"header": []string{"No", "Topik", "JML SOAL", "Nilai Rata2", "Nilai Terakhir"}, "data": tabel}
		ujian["chart"] = row.Row{"header": topik, "data": []row.Row{
			grafik("Nilai Rata Rata", nilaiRata, []int{-8604180}),
			grafik("Nilai Akhir", nilaiAkhir, []int{-12369080}),
		}}
		out = append(out, ujian)
	}
	return out
}

func ringkasanUjian(ujian []row.Row) row.Row {
	warna := [][]int{{-8604180}, {-12369080}, {-7279235}, {-548004}, {-8354327}}
	tabel, tryout, ke := []any{}, []string{}, []int{}
	nilai, sudah := map[int][]any{}, map[string]bool{}
	for _, u := range ujian {
		status := "NO PASS"
		if u.Num("nilai") >= u.Num("nilai_lulus") {
			status = "PASS"
		}
		tabel = append(tabel, []any{u.Str("nm_pelajaran"), u["ujianke"], u["nilai"], status})
		if nama, ok := strings.CutPrefix(u.Str("nm_pelajaran"), "TryOut"); ok && !sudah[nama] {
			sudah[nama] = true
			tryout = append(tryout, nama)
		}
		n := u.Int("ujianke")
		if nilai[n] == nil {
			ke = append(ke, n)
		}
		nilai[n] = append(nilai[n], u["nilai"])
	}
	batang := []row.Row{}
	for i, n := range ke {
		var w any = "#F00"
		if i < len(warna) {
			w = warna[i]
		}
		batang = append(batang, grafik(fmt.Sprint("Ke ", n), nilai[n], w))
	}
	return row.Row{
		"summary": true,
		"chart":   row.Row{"header": tryout, "data": batang},
		"table":   row.Row{"header": []string{"Tryout", "Ke", "Total", "Status"}, "data": tabel},
	}
}

func grafik(label string, nilai []any, warna any) row.Row {
	return row.Row{"label": label, "values": nilai, "config": row.Row{"drawValues": false, "colors": warna}}
}

// DaftarTryout berisi satu halaman tryout beserta semua jawabannya. Kunci tryout yang belum selesai
// dikosongkan; key-nya tetap ada supaya bentuknya sama.
func (s *Service) DaftarTryout(ctx context.Context, page int, f Saring) (row.Page, error) {
	p, err := s.Repository.DaftarTryout(ctx, page, f)
	if err != nil || len(p.Data) == 0 {
		return p, err
	}
	nomor, perUjian, selesai := []string{}, map[string][]row.Row{}, map[string]bool{}
	for _, u := range p.Data {
		nomor = append(nomor, u.Str("noujian"))
		perUjian[u.Str("noujian")] = []row.Row{}
		selesai[u.Str("noujian")] = u.Str("status") == "SELESAI"
		u.Drop("status")
	}
	jawaban, err := s.Jawaban(ctx, nomor)
	for _, j := range jawaban {
		benar := 0
		if j.Str("jawab") != "" && j.Str("jawab") == j.Str("kunci") {
			benar = 1
		}
		no := j.Str("noujian")
		if !selesai[no] {
			j["kunci"] = nil
		}
		perUjian[no] = append(perUjian[no], row.Row{
			"kd_soal": j["kd_soal"], "jawab": j["jawab"], "kunci": row.Row{"kunci": j["kunci"]}, "jawaban": benar,
		})
	}
	for _, u := range p.Data {
		u["nilai"] = perUjian[u.Str("noujian")]
	}
	return p, err
}

func (s *Service) SoalTerjawab(ctx context.Context, noujian string) ([]row.Row, error) {
	rows, err := s.Repository.SoalTerjawab(ctx, noujian)
	for _, r := range rows {
		r["jawaban"] = row.Row{"jawab": r["jawaban"]}
	}
	return rows, err
}

// PelajaranKoor berisi pelajaran yang pernah diujikan ke peserta seorang koordinator,
// atau nil jika ia tidak punya peserta.
func (s *Service) PelajaranKoor(ctx context.Context, idg string) ([]row.Row, error) {
	koor, err := s.PesertaKoor(ctx, idg)
	if err != nil || koor == nil {
		return nil, err
	}
	return s.Repository.PelajaranKoor(ctx, idg)
}

// SoalTryout berisi soal satu paket tryout beserta jumlah peserta dan jawaban benarnya.
// Kuncinya dikosongkan selama masih ada peserta yang mengerjakan percobaan itu.
func (s *Service) SoalTryout(ctx context.Context, p Paket) ([]row.Row, error) {
	soal, err := s.Repository.SoalTryout(ctx, p)
	if err != nil || len(soal) == 0 {
		return soal, err
	}
	ujian, err := s.JumlahTryout(ctx, p)
	if err != nil {
		return nil, err
	}
	berjalan, err := s.JumlahBerjalan(ctx, p)
	if err != nil {
		return nil, err
	}
	jawaban, err := s.JawabanPerSoal(ctx, p)
	if err != nil {
		return nil, err
	}
	perSoal := map[string]row.Row{}
	for _, j := range jawaban {
		perSoal[j.Str("kd_soal")] = j
	}
	for _, r := range soal {
		j := perSoal[r.Str("kd_soal")]
		hasil := row.Row{"total_peserta": 0, "jawab_benar": nil}
		if ujian > 0 {
			// Ujian yang tidak memuat soal ini tetap dihitung satu, yang memuatnya dua kali dihitung dua.
			hasil = row.Row{"total_peserta": float64(ujian) - j.Num("ujian") + j.Num("baris"), "jawab_benar": j.Num("benar")}
		}
		r["hasil"] = hasil
		if berjalan > 0 {
			r["kunci"] = nil
		}
	}
	return soal, nil
}

const semuaKategori = 10000 // category_id untuk baris jumlah di statistik

func (s *Service) StatistikAkses(ctx context.Context) ([]row.Row, error) {
	data, total, err := s.perKategori(ctx, "total_akses", s.TotalAkses)
	return append(data, row.Row{"category_id": semuaKategori, "category_desc": "All News", "total_akses": total}), err
}

func (s *Service) AksesBulan(ctx context.Context, tahun, bulan string) ([]row.Row, error) {
	return s.akses(ctx, masaBulan(tahun, bulan))
}

func (s *Service) AksesTanggal(ctx context.Context, tanggal string) ([]row.Row, error) {
	return s.akses(ctx, masaTanggal(tanggal))
}

func (s *Service) akses(ctx context.Context, m *Masa) ([]row.Row, error) {
	data, total, err := s.perKategori(ctx, "akses", func(ctx context.Context) ([]row.Row, error) {
		if m == nil {
			return nil, nil
		}
		return s.JumlahAkses(ctx, *m)
	})
	data = append(row.DropAll(data, "category_desc"), row.Row{"category_id": semuaKategori, "akses": total})
	if m == nil { // API lama tetap menjawab, tanpa angka
		row.DropAll(data, "akses")
	}
	return data, err
}

func (s *Service) PengunjungSemua(ctx context.Context) ([]row.Row, error) {
	return s.pengunjung(ctx, &Masa{})
}

func (s *Service) PengunjungBulan(ctx context.Context, tahun, bulan string) ([]row.Row, error) {
	return s.pengunjung(ctx, masaBulan(tahun, bulan))
}

func (s *Service) PengunjungTanggal(ctx context.Context, tanggal string) ([]row.Row, error) {
	return s.pengunjung(ctx, masaTanggal(tanggal))
}

func (s *Service) pengunjung(ctx context.Context, m *Masa) ([]row.Row, error) {
	if m == nil {
		return nil, errors.New("statistik pengunjung: tanggal tidak valid")
	}
	data, _, err := s.perKategori(ctx, "count", func(ctx context.Context) ([]row.Row, error) {
		return s.JumlahPengunjung(ctx, *m)
	})
	return data, err
}

// perKategori mengisi kolom tiap kategori dengan jumlah dari hitung, dan mengembalikan jumlah semuanya.
func (s *Service) perKategori(ctx context.Context, kolom string, hitung func(context.Context) ([]row.Row, error)) (kategori []row.Row, total float64, err error) {
	if kategori, err = s.Kategori(ctx); err != nil {
		return nil, 0, err
	}
	rows, err := hitung(ctx)
	if err != nil {
		return nil, 0, err
	}
	jumlah := map[int]float64{}
	for _, r := range rows {
		jumlah[r.Int("category_id")] = r.Num("jumlah")
	}
	for _, k := range kategori {
		n := jumlah[k.Int("category_id")]
		k[kolom] = n
		total += n
	}
	return kategori, total, nil
}

// masaBulan adalah satu bulan penuh, atau nil jika bukan bulan yang valid. Desember sampai akhir Januari
// tahun berikutnya: kekeliruan API lama yang dipertahankan supaya angkanya sama.
func masaBulan(tahun, bulan string) *Masa {
	m := masaTanggal(tahun + "-" + bulan + "-1")
	if m == nil {
		return nil
	}
	n := 1
	if m.Mulai.Month() == time.December {
		n = 2
	}
	m.Sebelum = m.Mulai.AddDate(0, n, 0)
	return m
}

func masaTanggal(tanggal string) *Masa {
	mulai, err := time.ParseInLocation("2006-1-2", tanggal, time.Local)
	if err != nil {
		return nil
	}
	return &Masa{Mulai: mulai, Sebelum: mulai.AddDate(0, 0, 1)}
}

// angka menulis bilangan seperti String(n) di JavaScript; 0/0 menjadi "NaN".
func angka(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// limaHuruf sama dengan n.toString().substr(0, 5).
func limaHuruf(n float64) string {
	s := angka(n)
	return s[:min(5, len(s))]
}

// toFixed2 sama dengan n.toFixed(2). Nilai yang tepat di tengah, misalnya 0.125, dibulatkan ke atas;
// strconv membulatkannya ke angka genap.
func toFixed2(n float64) string {
	if n*8 == math.Trunc(n*8) {
		n = math.Nextafter(n, math.Inf(1))
	}
	return strconv.FormatFloat(n, 'f', 2, 64)
}
