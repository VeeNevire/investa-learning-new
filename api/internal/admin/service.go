// Package admin: Akun admin dan koordinator.
package admin

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"

	"api-investalearning-go/internal/moment"
	"api-investalearning-go/internal/row"
)

// ErrUsernameTerisi berarti username sudah dipakai akun lain.
var ErrUsernameTerisi = errors.New("Username sudah dipakai")

// Kolom memetakan nama kolom ke nilainya. Nilai nil berarti NULL.
type Kolom = map[string]any

// Filter menyaring peserta; teks kosong berarti semua.
type Filter struct{ Kelas, JenisUjian, Institusi, Nama string }

// Repository adalah akses data yang dibutuhkan modul ini.
type Repository interface {
	// ListGuru mengembalikan akun dengan username itu, beserta passg.
	ListGuru(ctx context.Context, username string) ([]row.Row, error)
	FindGuru(ctx context.Context, idg string) (row.Row, error)
	PageGuru(ctx context.Context, page int) (row.Page, error)
	// MaxKode mengembalikan angka terbesar di antara kode PDGxxx.
	MaxKode(ctx context.Context) (int, error)
	InsertGuru(ctx context.Context, guru Kolom) error
	UpdateGuru(ctx context.Context, idg string, guru Kolom) error
	DeleteGuru(ctx context.Context, idg string) error

	// ListPesertaBebas mengembalikan peserta aktif yang belum dipegang koordinator idg.
	ListPesertaBebas(ctx context.Context, idg string, f Filter) ([]row.Row, error)
	ListPesertaKoor(ctx context.Context, idg string) ([]row.Row, error)
	KoordinasiAda(ctx context.Context, idg, uid string) (bool, error)
	InsertKoordinasi(ctx context.Context, idg, uid string) error
	DeleteKoordinasi(ctx context.Context, idg, uid string) error
	ListPilihanJenis(ctx context.Context) ([]row.Row, error)
	ListPilihanKelas(ctx context.Context) ([]row.Row, error)
	ListPilihanInstitusi(ctx context.Context) ([]row.Row, error)

	// ListAnggota mengembalikan idg, uid, dan nama peserta seorang koordinator.
	ListAnggota(ctx context.Context, idg string, urutNama bool) ([]row.Row, error)
	// ListNamaAnggota sama, tetapi peserta yang sudah dihapus tetap muncul dengan nama NULL.
	ListNamaAnggota(ctx context.Context, idg string) ([]row.Row, error)
	// ListTopik mengembalikan 3 huruf awal kd_soal_statis yang tidak kosong, berurutan.
	ListTopik(ctx context.Context) ([]string, error)
	// ListBenar menghitung jawaban benar per ujian dan topik (uid, noujian, topik, jumlah).
	ListBenar(ctx context.Context, uid []string) ([]row.Row, error)
	ListUjianSelesai(ctx context.Context, uid []string) ([]row.Row, error)
	ListHasilTryout(ctx context.Context, uid []string) ([]row.Row, error)
	ListVidcon(ctx context.Context, idg string) ([]row.Row, error)
}

// Service berisi aturan bisnis, tanpa HTTP dan tanpa SQL. Repository ditanam
// supaya operasi yang tidak punya aturan langsung diteruskan ke sana.
type Service struct {
	Repository
}

func NewService(repo Repository) *Service {
	return &Service{Repository: repo}
}

// Login mengembalikan akun pertama yang cocok dan jumlahnya. Password dikirim klien sebagai MD5
// dan dibandingkan apa adanya. Akun nonaktif tetap bisa masuk, seperti API lama.
func (s *Service) Login(ctx context.Context, username, password string) (row.Row, int, error) {
	if username == "" || password == "" {
		return nil, 0, nil
	}
	daftar, err := s.ListGuru(ctx, username)
	if err != nil {
		return nil, 0, err
	}
	var akun row.Row
	jumlah := 0
	for _, g := range daftar {
		if subtle.ConstantTimeCompare([]byte(g.Str("passg")), []byte(password)) != 1 {
			continue
		}
		if akun == nil {
			akun = g.Drop("passg")
		}
		jumlah++
	}
	return akun, jumlah, nil
}

func (s *Service) KodeBaru(ctx context.Context) (string, error) {
	n, err := s.MaxKode(ctx)
	return fmt.Sprintf("PDG%03d", n+1), err
}

// Simpan membuat akun baru atau mengubah akun idg. Password kosong saat mengubah berarti tidak diganti.
// API lama tetap menulis walaupun membalas username sudah dipakai; di sini tidak ada yang ditulis.
func (s *Service) Simpan(ctx context.Context, baru bool, guru Kolom) (usernameTetap bool, err error) {
	idg, _ := guru["idg"].(string)
	username, _ := guru["userg"].(string)
	lama, err := s.ListGuru(ctx, username)
	if err != nil {
		return false, err
	}
	for _, g := range lama {
		if baru || g.Str("idg") != idg {
			return false, ErrUsernameTerisi
		}
		usernameTetap = true
	}
	guru["kd_pelajaran"] = ""
	if baru {
		guru["kelamin"] = "P"
		return false, s.InsertGuru(ctx, guru)
	}
	delete(guru, "idg")
	if p := guru["passg"]; p == nil || p == "" {
		delete(guru, "passg")
	}
	return usernameTetap, s.UpdateGuru(ctx, idg, guru)
}

// TambahKoordinasi mengembalikan false jika peserta sudah dipegang koordinator itu.
func (s *Service) TambahKoordinasi(ctx context.Context, idg, uid string) (bool, error) {
	ada, err := s.KoordinasiAda(ctx, idg, uid)
	if err != nil || ada {
		return false, err
	}
	return true, s.InsertKoordinasi(ctx, idg, uid)
}

// Nilai adalah jumlah jawaban benar per topik.
type Nilai map[string]int

// kelompokkan menjumlahkan jawaban benar per nilai kolom kunci (uid atau noujian).
func kelompokkan(benar []row.Row, kunci string) map[string]Nilai {
	out := map[string]Nilai{}
	for _, b := range benar {
		k := b.Str(kunci)
		if out[k] == nil {
			out[k] = Nilai{}
		}
		out[k][b.Str("topik")] += b.Int("jumlah")
	}
	return out
}

// isi menulis nilai per topik, seurut topik, dan jumlahnya ke satu baris respons.
func (n Nilai) isi(r row.Row, topik []string) {
	per, total := make([]int, len(topik)), 0
	for i, t := range topik {
		per[i] = n[t]
		total += n[t]
	}
	r["kd_soal_statis"], r["total_nilai"] = per, total
}

func daftarUID(peserta []row.Row) []string {
	uid := make([]string, len(peserta))
	for i, p := range peserta {
		uid[i] = p.Str("uid")
	}
	return uid
}

// MateriTopik merekap jawaban benar tiap peserta di semua ujiannya yang selesai, termasuk latihan.
func (s *Service) MateriTopik(ctx context.Context, idg string) (topik []string, peserta []row.Row, err error) {
	if peserta, err = s.ListAnggota(ctx, idg, false); err != nil {
		return nil, nil, err
	}
	if topik, err = s.ListTopik(ctx); err != nil {
		return nil, nil, err
	}
	benar, err := s.ListBenar(ctx, daftarUID(peserta))
	if err != nil {
		return nil, nil, err
	}
	nilai := kelompokkan(benar, "uid")
	for _, p := range peserta {
		nilai[p.Str("uid")].isi(p, topik)
	}
	return topik, peserta, nil
}

// MateriTopikDetail sama dengan MateriTopik, tetapi dirinci per ujian.
func (s *Service) MateriTopikDetail(ctx context.Context, idg string) ([]row.Row, error) {
	peserta, err := s.ListAnggota(ctx, idg, true)
	if err != nil {
		return nil, err
	}
	topik, err := s.ListTopik(ctx)
	if err != nil {
		return nil, err
	}
	uid := daftarUID(peserta)
	ujian, err := s.ListUjianSelesai(ctx, uid)
	if err != nil {
		return nil, err
	}
	benar, err := s.ListBenar(ctx, uid)
	if err != nil {
		return nil, err
	}
	nilai := kelompokkan(benar, "noujian")
	for _, u := range ujian {
		nilai[u.Str("noujian")].isi(u, topik)
	}
	pasang(peserta, ujian, "data")
	for _, p := range peserta {
		p["kd_soal_statis"] = topik
	}
	return peserta, nil
}

// pasang menaruh baris milik tiap peserta ke kolom nama.
func pasang(peserta, baris []row.Row, nama string) {
	milik := map[string][]row.Row{}
	for _, b := range baris {
		milik[b.Str("uid")] = append(milik[b.Str("uid")], b)
	}
	for _, p := range peserta {
		p[nama] = []row.Row{}
		if m := milik[p.Str("uid")]; m != nil {
			p[nama] = m
		}
	}
}

// SumHasil mengembalikan nilai semua tryout selesai tiap peserta.
func (s *Service) SumHasil(ctx context.Context, idg string) ([]row.Row, error) {
	peserta, err := s.ListNamaAnggota(ctx, idg)
	if err != nil {
		return nil, err
	}
	hasil, err := s.ListHasilTryout(ctx, daftarUID(peserta))
	if err != nil {
		return nil, err
	}
	pasang(peserta, hasil, "hasil")
	return peserta, nil
}

func (s *Service) Vidcon(ctx context.Context, idg string) ([]row.Row, error) {
	rows, err := s.ListVidcon(ctx, idg)
	for _, r := range rows {
		r["jadwal"] = moment.Format(r["jadwal"], moment.LLLL)
	}
	return rows, err
}
