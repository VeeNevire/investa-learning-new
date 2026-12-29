// Package konten: Materi, peraturan, video, slider, halaman depan.
package konten

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

// Tabel adalah tabel yang dibaca dan diubah per baris lewat kolom Kunci.
// Nilainya hanya dari daftar di bawah, tidak pernah dari klien.
type Tabel struct{ Nama, Kunci string }

var (
	TabelAgreement       = Tabel{"agreement", "id"}
	TabelBerita          = Tabel{"berita", "id_berita"}
	TabelDokumentasi     = Tabel{"t_unduh_dokumentasi", "no_materi"}
	TabelFloatingSetting = Tabel{"floating_video_setting", "id"}
	TabelFloatingVideo   = Tabel{"floating_video", "id"}
	TabelInfo            = Tabel{"info", "id"}
	TabelJenisUjian      = Tabel{"m_jenis_ujian", "jenis_ujian_id"}
	TabelMateri          = Tabel{"t_unduh_materi", "no_materi"}
	TabelMateriSubmit    = Tabel{"materi_submit", "id_materi_submit"}
	TabelNewsTicker      = Tabel{"news_ticker_setting", "id"}
	TabelPeraturan       = Tabel{"t_unduh_peraturan", "no_materi"}
	TabelQuestion        = Tabel{"question", "id"}
	TabelRunningText     = Tabel{"running_text", "id"}
	TabelSlider          = Tabel{"t_image_slide", "no_image"}
	TabelSubscriber      = Tabel{"subscriber", "email"}
	TabelVideo           = Tabel{"video", "id"}
	TabelYoutube         = Tabel{"youtube", "id_youtube"}
)

// idTunggal adalah id baris di tabel yang isinya hanya satu: agreement, news ticker, setting floating video.
const idTunggal = "1"

// Kategori berita (t_category) yang diperlakukan khusus.
const (
	kategoriLokal  = 1
	kategoriGlobal = 2
	kategoriBursa  = 25
	kategoriEmiten = 26
	kategoriSuara  = 27 // ditulis investor, bukan editor
	kategoriKolom  = 28
)

var (
	ErrBukanYoutube = errors.New("link bukan alamat YouTube yang dikenal")
	errKosong       = errors.New("data tidak ditemukan")
)

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	// Operasi satu baris, sama untuk semua Tabel. Update dan Delete mengembalikan jumlah baris yang cocok.
	Find(ctx context.Context, t Tabel, id any) (row.Row, error)
	Insert(ctx context.Context, t Tabel, values map[string]any) (int64, error)
	Update(ctx context.Context, t Tabel, id any, values map[string]any) (int64, error)
	Delete(ctx context.Context, t Tabel, id any) (int64, error)

	// Peserta
	FindPeserta(ctx context.Context, uid string) (row.Row, error) // tanpa password dan verification
	ListPelajaranBersoal(ctx context.Context, tabelSoal string, jenisUjian int, kelas string) ([]row.Row, error)
	ListUjianSelesai(ctx context.Context, uid, tanggal string) ([]row.Row, error) // ujianke tertinggi per pelajaran
	IsUsernameTaken(ctx context.Context, username string) (bool, error)

	// Berita di halaman depan
	ListBerita(ctx context.Context, kategori int, kecuali []int64, offset, limit int) ([]row.Row, error)
	SearchBerita(ctx context.Context, f FilterInfo, offset, limit int) ([]row.Row, error)
	ListBeritaUtama(ctx context.Context, limit int) ([]row.Row, error)
	ListIDBeritaUtama(ctx context.Context, limit int) ([]int64, error)
	ListTanggalBerita(ctx context.Context) ([]row.Row, error)
	ListSuaraInvestor(ctx context.Context, limit int) ([]row.Row, error)
	ListKolomEditor(ctx context.Context, limit int) ([]row.Row, error)
	ListNewsTicker(ctx context.Context, tanggal string) ([]row.Row, error)
	ListGlossary(ctx context.Context) ([]row.Row, error)
	ListRingkasanDagang(ctx context.Context) ([]row.Row, error)
	FindBeritaLengkap(ctx context.Context, id string) (row.Row, error)
	RecordAkses(ctx context.Context, akses map[string]any) error

	// Halaman depan admin
	ListHalamanDepan(ctx context.Context) ([]row.Row, error)
	InsertHalamanDepan(ctx context.Context, berita map[string]any, komentar string) error
	UpdateHalamanDepan(ctx context.Context, id any, berita map[string]any, komentar string) error
	DeleteBerita(ctx context.Context, id, idInvestor any) error
	ListYoutube(ctx context.Context) ([]row.Row, error)
	FindYoutubeTayang(ctx context.Context, jam int) (row.Row, error)
	FindYoutubeTerakhir(ctx context.Context) (row.Row, error)

	// Materi, peraturan, dokumentasi
	ListUnduhan(ctx context.Context, t Tabel, page int) (row.Page, error)
	ListUnduhanAktif(ctx context.Context, t Tabel, jenisUjian string) ([]row.Row, error)
	ListMateriSelesai(ctx context.Context, uid string) ([]row.Row, error) // pembacaan terakhir per materi

	// Video, slider, running text, informasi, buku tamu
	ListVideo(ctx context.Context, page int) (row.Page, error)
	ListVideoAktif(ctx context.Context, tipe, jenis string) ([]row.Row, error)
	ListFloatingVideo(ctx context.Context) ([]row.Row, error)
	ListLinkFloatingAktif(ctx context.Context) ([]string, error)
	ListSlider(ctx context.Context, page int) (row.Page, error)
	ListSliderAktif(ctx context.Context) ([]row.Row, error)
	ListRunningText(ctx context.Context) ([]row.Row, error)
	ListRunningTextAktif(ctx context.Context) ([]string, error)
	ListInformasi(ctx context.Context, idg string) ([]row.Row, error)
	ListBukuTamu(ctx context.Context) ([]row.Row, error)
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo}
}

// wajibAda mengubah hasil kosong menjadi error, untuk alur yang memang tidak bisa lanjut tanpa barisnya.
func wajibAda(r row.Row, err error) (row.Row, error) {
	if err == nil && r == nil {
		err = errKosong
	}
	return r, err
}

type InfoPeserta struct {
	Peserta, JenisUjian row.Row
	Latihan, Tryout     []row.Row
}

// InfoPeserta mengumpulkan isi beranda peserta. Status tiap pelajaran latihan adalah nomor
// ujian terakhir yang selesai hari ini, atau array kosong.
func (s *Service) InfoPeserta(ctx context.Context, uid string, now time.Time) (InfoPeserta, error) {
	var out InfoPeserta
	var err error
	if out.Peserta, err = wajibAda(s.FindPeserta(ctx, uid)); err != nil {
		return out, err
	}
	if out.JenisUjian, err = s.Find(ctx, TabelJenisUjian, out.Peserta["jenis_ujian"]); err != nil {
		return out, err
	}
	if out.Latihan, err = s.pelajaranPeserta(ctx, "latihan", out.Peserta); err != nil {
		return out, err
	}
	if out.Tryout, err = s.pelajaranPeserta(ctx, "tryout", out.Peserta); err != nil {
		return out, err
	}
	selesai, err := s.ListUjianSelesai(ctx, uid, now.Format("2006-01-02"))
	if err != nil {
		return out, err
	}
	for _, p := range out.Latihan {
		p["status"] = []row.Row{}
		for _, u := range selesai {
			if u.Str("kd_pelajaran") == p.Str("kd_pelajaran") {
				p["status"] = row.Row{"ujianke": u["ujianke"]}
			}
		}
	}
	return out, nil
}

// LatihanMobile mengembalikan peserta dan pelajaran yang bisa ia kerjakan. Jenis selain "latihan" berarti tryout.
func (s *Service) LatihanMobile(ctx context.Context, uid, jenis string) (peserta row.Row, pelajaran []row.Row, err error) {
	if peserta, err = wajibAda(s.FindPeserta(ctx, uid)); err != nil {
		return nil, nil, err
	}
	pelajaran, err = s.pelajaranPeserta(ctx, jenis, peserta)
	return peserta, pelajaran, err
}

func (s *Service) pelajaranPeserta(ctx context.Context, jenis string, peserta row.Row) ([]row.Row, error) {
	tabel := "soal_ujian"
	if jenis == "latihan" {
		tabel = "soal_latihan"
	}
	return s.ListPelajaranBersoal(ctx, tabel, peserta.Int("jenis_ujian"), peserta.Str("kelas"))
}

// Subscribe mendaftarkan email. Hasilnya false jika email itu sudah terdaftar.
func (s *Service) Subscribe(ctx context.Context, email string, now time.Time) (bool, error) {
	lama, err := s.Find(ctx, TabelSubscriber, email)
	if err != nil || lama != nil {
		return false, err
	}
	_, err = s.Insert(ctx, TabelSubscriber, map[string]any{"email": email, "created_at": now, "updated_at": now})
	return err == nil, err
}

// FilterInfo adalah pilihan klien untuk daftar berita.
type FilterInfo struct {
	Jenis       string // bursa, emiten, category, sub_category, atau sektor
	ID          string // id category, sub_category, atau sektor
	Cari        string
	Tanggal     string // kosong atau "0" berarti semua tanggal
	Page, Limit int
}

type InfoBerita struct {
	Lokal, Global, Tanggal []row.Row
}

// InfoBerita memilih berita untuk halaman info. Tanpa jenis dan id, halaman dibagi dua:
// separuh berita lokal dan separuh global. Klien hanya bisa membuka sampai halaman 5.
func (s *Service) InfoBerita(ctx context.Context, f FilterInfo) (InfoBerita, error) {
	out := InfoBerita{Lokal: []row.Row{}, Global: []row.Row{}}
	limit := f.Limit
	if limit < 1 {
		limit = 20
	}
	if f.Jenis == "" && f.ID == "" {
		limit /= 2
	}
	offset := (min(max(f.Page, 1), 5) - 1) * limit

	var err error
	switch {
	case f.Jenis == "bursa":
		out.Lokal, err = s.ListBerita(ctx, kategoriBursa, nil, offset, limit)
	case f.Jenis == "emiten":
		out.Lokal, err = s.ListBerita(ctx, kategoriEmiten, nil, offset, limit)
	case f.Jenis != "" || f.Cari != "" || f.Tanggal != "":
		out.Lokal, err = s.SearchBerita(ctx, f, offset, limit)
	default:
		// Berita dengan id terbaru sudah tampil di slider, jadi tidak diulang di sini.
		var utama []int64
		if utama, err = s.ListIDBeritaUtama(ctx, limit); err != nil {
			return out, err
		}
		if out.Lokal, err = s.ListBerita(ctx, kategoriLokal, utama, offset, limit); err != nil {
			return out, err
		}
		out.Global, err = s.ListBerita(ctx, kategoriGlobal, utama, offset, limit)
	}
	if err != nil {
		return out, err
	}
	for _, daftar := range [][]row.Row{out.Lokal, out.Global} {
		for _, b := range daftar {
			b["tanggal_manusia"] = moment.Format(b["tanggal_manual"], moment.LL)
		}
	}

	if out.Tanggal, err = s.ListTanggalBerita(ctx); err != nil {
		return out, err
	}
	for _, t := range out.Tanggal {
		var besok any // klien lama mengandalkan pergeseran satu hari ini
		if v, ok := t["tanggal_manual"].(row.Time); ok {
			besok = row.Time(time.Time(v).AddDate(0, 0, 1))
		}
		t["cari_tgl"], t["tanggal_manusia"] = besok, moment.Format(besok, moment.LL)
	}
	return out, nil
}

// BacaBerita mengembalikan satu berita dan mencatat kunjungannya. akses berisi kolom berita_akses dari klien.
func (s *Service) BacaBerita(ctx context.Context, id string, akses map[string]any) (row.Row, error) {
	b, err := wajibAda(s.FindBeritaLengkap(ctx, id))
	if err != nil {
		return nil, err
	}
	if gambar := b.Str("image_no"); gambar != "" {
		b["image_no_temp"] = strings.Split(gambar, ",")
	}
	b["gambar"] = []any{} // selalu kosong di API lama
	akses["id_berita"] = b["id_berita"]
	return b, s.RecordAkses(ctx, akses)
}

// SuaraInvestor dan KolomEditor mengembalikan tulisan terbaru dengan tanggal siap baca.
func (s *Service) SuaraInvestor(ctx context.Context, limit int) ([]row.Row, error) {
	return tanggalTulisan(s.ListSuaraInvestor(ctx, limit))
}

func (s *Service) KolomEditor(ctx context.Context, limit int) ([]row.Row, error) {
	return tanggalTulisan(s.ListKolomEditor(ctx, limit))
}

func tanggalTulisan(tulisan []row.Row, err error) ([]row.Row, error) {
	for _, t := range tulisan {
		t["tanggal_manusia"] = tanggalIndonesia(t["tanggal_manual"])
		t["tanggal"] = moment.Format(t["tanggal"], moment.LL)
		t["tanggal_manual"] = moment.Format(t["tanggal_manual"], moment.LL)
	}
	return tulisan, err
}

var (
	namaHari  = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	namaBulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
)

// tanggalIndonesia menulis tanggal seperti "Kamis, 24 Juni 2021".
func tanggalIndonesia(v any) string {
	r, ok := v.(row.Time)
	if !ok {
		return "Invalid date"
	}
	t := time.Time(r).In(time.Local)
	return fmt.Sprintf("%s, %d %s %d", namaHari[t.Weekday()], t.Day(), namaBulan[t.Month()-1], t.Year())
}

// NewsTicker mengembalikan judul berita bertanggal kemarin.
func (s *Service) NewsTicker(ctx context.Context, now time.Time) ([]row.Row, error) {
	kemarin := now.AddDate(0, 0, -1).Format("2006-01-02")
	berita, err := s.ListNewsTicker(ctx, kemarin)
	for _, b := range berita {
		b["tanggal"] = kemarin
	}
	return berita, err
}

// Glossary menggabungkan isi halaman glossary A sampai Z.
func (s *Service) Glossary(ctx context.Context) (string, error) {
	halaman, err := s.ListGlossary(ctx)
	isi := make([]string, len(halaman))
	for i, h := range halaman {
		isi[i] = h.Str("lengkap")
	}
	return strings.Join(isi, ","), err
}

// RingkasanDagang mengelompokkan ringkasan perdagangan per kategori ("saham"), beserta
// periodenya ("datasaham") yang diambil dari baris pertama kategori itu.
func (s *Service) RingkasanDagang(ctx context.Context) (map[string][]row.Row, error) {
	semua, err := s.ListRingkasanDagang(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]row.Row{}
	for _, k := range []string{"saham", "komoditas", "currency"} {
		out[k], out["data"+k] = []row.Row{}, []row.Row{}
	}
	for _, d := range semua {
		k := d.Str("kategori")
		if len(out[k]) == 0 {
			out["data"+k] = []row.Row{{
				"mulai":   moment.Format(d["mulai"], moment.LL),
				"selesai": moment.Format(d["selesai"], moment.LL),
			}}
		}
		if p := []rune(d.Str("persentase")); len(p) > 5 {
			d["persentase"] = string(p[:5])
		}
		out[k] = append(out[k], d)
	}
	return out, nil
}

// UnduhanAktif mengembalikan materi, peraturan, atau dokumentasi yang tampil untuk satu jenis ujian.
func (s *Service) UnduhanAktif(ctx context.Context, t Tabel, jenisUjian string) ([]row.Row, error) {
	daftar, err := s.ListUnduhanAktif(ctx, t, jenisUjian)
	for _, d := range daftar {
		d["link_mobile"] = "https://investalearning.com/public/assets/materi/" + strings.ReplaceAll(d.Str("link_url"), " ", "%20")
	}
	return daftar, err
}

// MateriPeserta adalah UnduhanAktif untuk materi, ditambah kapan dan berapa lama peserta terakhir membacanya.
// Klien lama menerima teks "null", bukan null, untuk materi yang belum dibaca.
func (s *Service) MateriPeserta(ctx context.Context, jenisUjian, uid string) ([]row.Row, error) {
	materi, err := s.UnduhanAktif(ctx, TabelMateri, jenisUjian)
	if err != nil {
		return nil, err
	}
	selesai, err := s.ListMateriSelesai(ctx, uid)
	if err != nil {
		return nil, err
	}
	perMateri := map[any]row.Row{}
	for _, b := range selesai {
		perMateri[b["no_materi"]] = b
	}
	for _, m := range materi {
		m["read"], m["waktu"] = "null", "null"
		if b := perMateri[m["no_materi"]]; b != nil {
			m["read"], m["waktu"] = b, lamaBaca(b)
		}
	}
	return materi, nil
}

// lamaBaca menulis selisih masuk dan keluar sebagai jam:menit:detik. Lebih dari sehari kembali ke 00:00:00.
func lamaBaca(b row.Row) string {
	masuk, ok1 := b["masuk"].(row.Time)
	keluar, ok2 := b["keluar"].(row.Time)
	if !ok1 || !ok2 || time.Time(masuk).Equal(time.Time(keluar)) {
		return "null"
	}
	return time.UnixMilli(0).UTC().Add(time.Time(keluar).Sub(time.Time(masuk))).Format("15:04:05")
}

// VideoAktif mengembalikan video yang tampil untuk satu jenis ujian. Tipe: internal atau eksternal.
func (s *Service) VideoAktif(ctx context.Context, tipe, jenis string) ([]row.Row, error) {
	daftar, err := s.ListVideoAktif(ctx, tipe, jenis)
	for _, v := range daftar {
		// Hanya kurung pertama yang diganti, seperti API lama.
		nama := strings.Replace(strings.Replace(v.Str("nama_video"), "(", "%28", 1), ")", "%29", 1)
		v["link_mobile"] = "https://investalearning.com/public/assets/video/" + nama
	}
	return daftar, err
}

type YoutubeTayang struct {
	Tayang, Terakhir row.Row // Tayang nil jika tidak ada yang tayang pada jam itu
	Jam              string
}

// YoutubeTayang mencari video yang jam tayangnya mencakup sekarang. Tanggalnya diabaikan: jadwal berulang tiap hari.
func (s *Service) YoutubeTayang(ctx context.Context, now time.Time) (out YoutubeTayang, err error) {
	out.Jam = now.Format("150405")
	jam, _ := strconv.Atoi(out.Jam)
	if out.Tayang, err = s.FindYoutubeTayang(ctx, jam); err != nil {
		return out, err
	}
	if out.Tayang != nil {
		link := out.Tayang.Str("link")
		out.Tayang["link"] = link[min(len("https://youtu.be/"), len(link)):]
	}
	out.Terakhir, err = s.FindYoutubeTerakhir(ctx)
	return out, err
}

// StoreYoutube dan UpdateYoutube mengembalikan ErrBukanYoutube jika link bukan alamat pendek youtu.be.
func (s *Service) StoreYoutube(ctx context.Context, values map[string]any) error {
	if !isYoutubePendek(values["link"]) {
		return ErrBukanYoutube
	}
	_, err := s.Insert(ctx, TabelYoutube, values)
	return err
}

func (s *Service) UpdateYoutube(ctx context.Context, id any, values map[string]any) error {
	if !isYoutubePendek(values["link"]) {
		return ErrBukanYoutube
	}
	_, err := s.Update(ctx, TabelYoutube, id, values)
	return err
}

func isYoutubePendek(link any) bool {
	s, _ := link.(string)
	return strings.HasPrefix(s, "https://youtu.be")
}

var polaYoutube = regexp.MustCompile(`^.*(youtu.be/|v/|/u/\w/|embed/|watch\?)\??v?=?([^#&?]*)`)

// idYoutube mengambil id video (11 huruf) dari alamat YouTube, atau "" jika alamatnya tidak dikenal.
func idYoutube(link any) string {
	s, _ := link.(string)
	if m := polaYoutube.FindStringSubmatch(s); m != nil && len(m[2]) == 11 {
		return m[2]
	}
	return ""
}

// StoreFloatingVideo menyimpan video baru. Hasilnya false jika videonya sudah ada atau link tidak dikenal.
func (s *Service) StoreFloatingVideo(ctx context.Context, values map[string]any) (bool, error) {
	id := idYoutube(values["link"])
	if id == "" {
		return false, nil
	}
	lama, err := s.Find(ctx, Tabel{TabelFloatingVideo.Nama, "link"}, id)
	if err != nil || lama != nil {
		return false, err
	}
	values["link"] = id
	_, err = s.Insert(ctx, TabelFloatingVideo, values)
	return err == nil, err
}

// UpdateFloatingVideo mengembalikan ErrBukanYoutube jika link dikirim tetapi tidak dikenal.
func (s *Service) UpdateFloatingVideo(ctx context.Context, id any, values map[string]any) error {
	if link := values["link"]; link != nil {
		if values["link"] = idYoutube(link); values["link"] == "" {
			return ErrBukanYoutube
		}
	}
	_, err := s.Update(ctx, TabelFloatingVideo, id, values)
	return err
}

// StoreHalamanDepan menyimpan berita baru. Komentar kosong berarti pengaturan komentar tidak dibuat.
func (s *Service) StoreHalamanDepan(ctx context.Context, berita map[string]any, komentar string) error {
	if komentar != "" && komentar != "true" {
		komentar = "false"
	}
	return s.InsertHalamanDepan(ctx, berita, komentar)
}

// DeleteHalamanDepan menghapus berita beserta pengaturan komentar, alias, dan akun investor penulisnya.
func (s *Service) DeleteHalamanDepan(ctx context.Context, id string) error {
	b, err := wajibAda(s.Find(ctx, TabelBerita, id))
	if err != nil {
		return err
	}
	return s.DeleteBerita(ctx, b["id_berita"], b["id_investor"])
}

// JadwalYoutube mengembalikan semua jadwal, waktunya ditulis dengan layout.
func (s *Service) JadwalYoutube(ctx context.Context) ([]row.Row, error) {
	daftar, err := s.ListYoutube(ctx)
	for _, y := range daftar {
		if y["start"] != nil && y["finish"] != nil {
			formatJadwal(y, "2006-01-02 15:04:05")
		}
	}
	return daftar, err
}

// EditYoutube mengembalikan satu jadwal, waktunya siap diisikan ke <input type="datetime-local">.
func (s *Service) EditYoutube(ctx context.Context, id string) (row.Row, error) {
	y, err := wajibAda(s.Find(ctx, TabelYoutube, id))
	if err != nil {
		return nil, err
	}
	formatJadwal(y, "2006-01-02T15:04:05")
	return y, nil
}

func formatJadwal(y row.Row, layout string) {
	y["start"], y["finish"] = moment.Format(y["start"], layout), moment.Format(y["finish"], layout)
}

// TanggalNewsTicker mengembalikan tanggal di pengaturan news ticker.
func (s *Service) TanggalNewsTicker(ctx context.Context) (string, error) {
	n, err := wajibAda(s.Find(ctx, TabelNewsTicker, idTunggal))
	return moment.Format(n["tanggal"], "2006-01-02"), err
}
