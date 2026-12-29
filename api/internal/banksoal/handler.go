package banksoal

import (
	"fmt"
	"net/http"
	"time"

	"api-investalearning-go/internal/httpx"
	"api-investalearning-go/internal/row"
)

// Handler membaca request, memanggil Service, dan menulis JSON.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Register mendaftarkan route modul banksoal.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/admin/pelajaran/ListPelajaran/{page}", h.pagePelajaran)
	r.Handle("POST /api/migrasi/admin/pelajaran/UpdateStatus", h.updateStatus)
	r.Handle("GET /api/migrasi/admin/pelajaran/EditPelajaran/{id}", h.findPelajaran)
	r.Handle("GET /api/migrasi/admin/pelajaran/lastCode", h.lastCode)
	r.Handle("POST /api/migrasi/admin/pelajaran/StorePelajaran", h.storePelajaran)
	r.Handle("POST /api/migrasi/admin/pelajaran/UpdatePelajaran", h.updatePelajaran)

	r.Handle("GET /api/migrasi/admin/pelajaran/detail/ListDetail/{table}", h.rekapPaket)
	r.Handle("GET /api/migrasi/admin/pelajaran/detail/MateriPelajaran", h.listPelajaran)
	r.Handle("GET /api/migrasi/admin/pelajaran/detail/JenisUjian", h.listJenisUjian)
	r.Handle("GET /api/migrasi/admin/pelajaran/detail/Kelas", h.listKelas)
	r.Handle("POST /api/migrasi/admin/pelajaran/detail/SoalLatihan/{page}", h.halamanPaket)
	r.Handle("POST /api/migrasi/admin/pelajaran/detail/SoalLatihanExport", h.eksporPaket)
	r.Handle("POST /api/migrasi/admin/pelajaran/detail/DeleteSoalLatihan", h.deleteIsiPaket)
	r.Handle("POST /api/migrasi/admin/pelajaran/detail/DetailTambahSoal", h.detailTambahSoal)

	r.Handle("GET /api/migrasi/admin/bank/soal/MataPelajaran", h.listMataPelajaran)
	r.Handle("POST /api/migrasi/admin/bank/soal/ListSoal/{page}", h.pageSoal)
	r.Handle("POST /api/migrasi/admin/bank/soal/StoreSoal", h.storeSoal)
	r.Handle("GET /api/migrasi/admin/bank/soal/EditSoal/{id}", h.findSoal)
	r.Handle("GET /api/migrasi/admin/bank/soal/delete/{id}", h.deleteSoal)
	r.Handle("DELETE /api/migrasi/admin/bank/soal/delete/{id}", h.deleteSoalAman) // tidak ada di API lama
	r.Handle("POST /api/migrasi/admin/bank/soal/UpdateSoal", h.updateSoal)

	r.Handle("GET /api/migrasi/admin/data/soal/MateriPelajaran", h.listPelajaran)
	r.Handle("GET /api/migrasi/admin/data/soal/MateriPelajaranId/{id}", h.findPelajaran)
	r.Handle("GET /api/migrasi/admin/data/soal/JenisUjian", h.listJenisUjian)
	r.Handle("GET /api/migrasi/admin/data/soal/JenisUjianId/{id}", h.findJenisUjian)
	r.Handle("GET /api/migrasi/admin/data/soal/Kelas", h.listKelas)
	r.Handle("GET /api/migrasi/admin/data/soal/kelasId/{id}", h.findKelas)
	r.Handle("POST /api/migrasi/admin/data/soal/DataSoal", h.dataSoal)
	r.Handle("GET /api/migrasi/admin/data/soal/HapusSoal/{table}/{kd}", h.hapusSoal)
	r.Handle("POST /api/migrasi/admin/data/soal/allSoal", h.allSoal)
	r.Handle("POST /api/migrasi/admin/data/soal/DeleteSoal", h.deletePaket)
	r.Handle("POST /api/migrasi/admin/data/soal/tambahSoal", h.tambahSoal)
}

// baca membaca input dan menolak jika salah satu wajib kosong.
func baca(r *http.Request, wajib ...string) (httpx.Input, error) {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return nil, err
	}
	for _, k := range wajib {
		if in.Str(k) == "" {
			return nil, httpx.Fail(http.StatusBadRequest, "Input "+k+" wajib diisi")
		}
	}
	return in, nil
}

func tulis(w http.ResponseWriter, v any, err error) error {
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, v)
}

// tulisSatu menjawab 200 tanpa body jika barisnya tidak ada, seperti API lama.
func tulisSatu(w http.ResponseWriter, v row.Row, err error) error {
	if err == nil && v == nil {
		w.WriteHeader(http.StatusOK)
		return nil
	}
	return tulis(w, v, err)
}

func selesai(w http.ResponseWriter, err error) error {
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) pagePelajaran(w http.ResponseWriter, r *http.Request) error {
	page, err := h.svc.PagePelajaran(r.Context(), httpx.ParamInt(r, "page"))
	return tulis(w, page, err)
}

func (h *Handler) listPelajaran(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListPelajaran(r.Context())
	return tulis(w, rows, err)
}

func (h *Handler) findPelajaran(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.FindPelajaran(r.Context(), r.PathValue("id"))
	return tulisSatu(w, data, err)
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "kd_pelajaran", "status")
	if err != nil {
		return err
	}
	return selesai(w, h.svc.UpdatePelajaran(r.Context(), in.Str("kd_pelajaran"), in.Pick(map[string]string{"status_pelajaran": "status"})))
}

func (h *Handler) lastCode(w http.ResponseWriter, r *http.Request) error {
	kode, err := h.svc.KodePelajaranBaru(r.Context())
	return tulis(w, httpx.M{"number": kode}, err)
}

func (h *Handler) storePelajaran(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "kd_pelajaran")
	if err != nil {
		return err
	}
	pelajaran := in.Pick(map[string]string{"kd_pelajaran": "kd_pelajaran", "nm_pelajaran": "nm_pelajaran"})
	return tulis(w, pelajaran, h.svc.InsertPelajaran(r.Context(), pelajaran))
}

func (h *Handler) updatePelajaran(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "kd_pelajaran")
	if err != nil {
		return err
	}
	return selesai(w, h.svc.UpdatePelajaran(r.Context(), in.Str("kd_pelajaran"), in.Pick(map[string]string{"nm_pelajaran": "nm_pelajaran"})))
}

func (h *Handler) listJenisUjian(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListJenisUjian(r.Context())
	return tulis(w, rows, err)
}

func (h *Handler) findJenisUjian(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.FindJenisUjian(r.Context(), r.PathValue("id"))
	return tulisSatu(w, data, err)
}

func (h *Handler) listKelas(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListKelas(r.Context())
	return tulis(w, rows, err)
}

func (h *Handler) findKelas(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.FindKelas(r.Context(), r.PathValue("id"))
	return tulisSatu(w, data, err)
}

// tabelSah menolak nama tabel dari klien selain soal_latihan dan soal_ujian.
func tabelSah(nama string) (Tabel, error) {
	t, ok := TabelSah(nama)
	if !ok {
		return "", httpx.Fail(http.StatusBadRequest, "Tabel harus soal_latihan atau soal_ujian")
	}
	return t, nil
}

func (h *Handler) rekapPaket(w http.ResponseWriter, r *http.Request) error {
	t, err := tabelSah(r.PathValue("table"))
	if err != nil {
		return err
	}
	rows, err := h.svc.RekapPaket(r.Context(), t)
	return tulis(w, rows, err)
}

// bacaPaket membaca nama tabel dan paket untuk route di bawah pelajaran/detail.
func bacaPaket(r *http.Request) (Tabel, Paket, error) {
	in, err := baca(r, "table", "kd_pelajaran", "jenis_ujian", "kelas")
	if err != nil {
		return "", Paket{}, err
	}
	t, err := tabelSah(in.Str("table"))
	return t, Paket{Pelajaran: in["kd_pelajaran"], JenisUjian: in["jenis_ujian"], Kelas: in["kelas"]}, err
}

func (h *Handler) halamanPaket(w http.ResponseWriter, r *http.Request) error {
	t, p, err := bacaPaket(r)
	if err != nil {
		return err
	}
	page, err := h.svc.HalamanPaket(r.Context(), t, p, httpx.ParamInt(r, "page"))
	return tulis(w, page, err)
}

func (h *Handler) eksporPaket(w http.ResponseWriter, r *http.Request) error {
	t, p, err := bacaPaket(r)
	if err != nil {
		return err
	}
	rows, err := h.svc.EksporPaket(r.Context(), t, p)
	return tulis(w, rows, err)
}

func (h *Handler) deleteIsiPaket(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "table", "kd_soal", "kd_soal_latu")
	if err != nil {
		return err
	}
	t, err := tabelSah(in.Str("table"))
	if err != nil {
		return err
	}
	return selesai(w, h.svc.DeleteIsiPaket(r.Context(), t, in.Str("kd_soal_latu"), in.Str("kd_soal")))
}

// detailTambahSoal mengembalikan nama pilihan paket. Di API lama route ini selalu gagal karena SQL-nya tidak sah.
func (h *Handler) detailTambahSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "kelas", "rbPelajaran", "rbJenis")
	if err != nil {
		return err
	}
	pelajaran, err := h.svc.FindPelajaran(r.Context(), in.Str("rbPelajaran"))
	if err != nil {
		return err
	}
	jenis, err := h.svc.FindJenisUjian(r.Context(), in.Str("rbJenis"))
	if err != nil {
		return err
	}
	kelas, err := h.svc.FindKelas(r.Context(), in.Str("kelas"))
	return tulis(w, httpx.M{
		"pelajaran":  sebagian(pelajaran, "nm_pelajaran", "kd_pelajaran"),
		"jenisUjian": sebagian(jenis, "jenis_ujian_desc"),
		"kelas":      sebagian(kelas, "kelas_desc"),
	}, err)
}

func sebagian(r row.Row, kolom ...string) row.Row {
	if r == nil {
		return nil
	}
	out := row.Row{}
	for _, k := range kolom {
		out[k] = r[k]
	}
	return out
}

func (h *Handler) listMataPelajaran(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.ListMataPelajaran(r.Context())
	return tulis(w, rows, err)
}

func (h *Handler) pageSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r)
	if err != nil {
		return err
	}
	if err := in.Require("soal_statis"); err != nil {
		return err
	}
	n := httpx.ParamInt(r, "page")
	if in.Str("soal_statis") == "0" { // semua soal
		page, err := h.svc.PageSoal(r.Context(), n)
		return tulis(w, page, err)
	}
	page, err := h.svc.PageSoalStatis(r.Context(), in["soal_statis"], n)
	return tulis(w, page, err)
}

func kolomSoal(in httpx.Input) Kolom {
	return in.Pick(map[string]string{
		"kd_soal_statis": "kd_soal_statis", "soal": "soal", "pil_a": "pil_a", "pil_b": "pil_b", "pil_c": "pil_c",
		"pil_d": "pil_d", "pil_e": "pil_e", "kunci": "kunci", "solusi": "solusi", "status_soal": "status_soal",
		"keterangan": "keterangan",
	})
}

func (h *Handler) storeSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r)
	if err != nil {
		return err
	}
	return selesai(w, h.svc.TambahSoal(r.Context(), kolomSoal(in)))
}

func (h *Handler) findSoal(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.FindSoal(r.Context(), r.PathValue("id"))
	return tulisSatu(w, data, err)
}

func (h *Handler) deleteSoal(w http.ResponseWriter, r *http.Request) error {
	return selesai(w, h.svc.DeleteSoal(r.Context(), r.PathValue("id")))
}

// deleteSoalAman menolak soal yang ada di paket atau pernah keluar di ujian: menghapusnya menurunkan
// nilai lama peserta. Method-nya DELETE supaya API versi lama menolak, bukan menghapus tanpa syarat.
func (h *Handler) deleteSoalAman(w http.ResponseWriter, r *http.Request) error {
	dipakai, err := h.svc.SoalDipakai(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	if dipakai {
		return httpx.Fail(http.StatusConflict, "Soal masih dipakai di paket atau ujian")
	}
	return selesai(w, h.svc.DeleteSoal(r.Context(), r.PathValue("id")))
}

func (h *Handler) updateSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "kd_soal")
	if err != nil {
		return err
	}
	return selesai(w, h.svc.UpdateSoal(r.Context(), in.Str("kd_soal"), kolomSoal(in)))
}

// paketData membaca paket untuk route di bawah data/soal, yang nama inputnya berbeda.
func paketData(in httpx.Input) (Tabel, Paket) {
	return TabelJenis(in.Str("table")), Paket{Pelajaran: in["pelajaran"], JenisUjian: in["jenis"], Kelas: in["kelas"]}
}

// paketUbah seperti paketData, tetapi menolak table yang kosong atau tidak dikenal.
func paketUbah(in httpx.Input) (Tabel, Paket, error) {
	_, p := paketData(in)
	t, err := tabelUbah(in.Str("table"))
	return t, p, err
}

func tabelUbah(jenis string) (Tabel, error) {
	t, ok := TabelUbah(jenis)
	if !ok {
		return "", httpx.Fail(http.StatusBadRequest, "Input table harus latihan atau tryout")
	}
	return t, nil
}

func (h *Handler) dataSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r)
	if err != nil {
		return err
	}
	t, p := paketData(in)
	rows, err := h.svc.ListSoalPaket(r.Context(), t, p)
	var waktu any = 0
	if len(rows) > 0 {
		waktu = rows[0]["waktu"]
	}
	return tulis(w, httpx.M{"data": rows, "waktu": waktu}, err)
}

// hapusSoal menjawab jumlah baris yang dihapus sebagai teks polos.
func (h *Handler) hapusSoal(w http.ResponseWriter, r *http.Request) error {
	t, err := tabelUbah(r.PathValue("table"))
	if err != nil {
		return err
	}
	n, err := h.svc.DeleteDariPaket(r.Context(), t, r.PathValue("kd"))
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = fmt.Fprint(w, n)
	return err
}

func (h *Handler) allSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r)
	if err != nil {
		return err
	}
	t, p := paketData(in)
	belum, sudah, err := h.svc.PilihanSoal(r.Context(), t, p)
	return tulis(w, httpx.M{"data": belum, "jumlah": len(belum), "soal": sudah, "Jumlahsoal": len(sudah)}, err)
}

func (h *Handler) deletePaket(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "pelajaran", "jenis", "kelas")
	if err != nil {
		return err
	}
	t, p, err := paketUbah(in)
	if err != nil {
		return err
	}
	return selesai(w, h.svc.DeletePaket(r.Context(), t, p))
}

func (h *Handler) tambahSoal(w http.ResponseWriter, r *http.Request) error {
	in, err := baca(r, "pelajaran", "jenis", "kelas", "kd_soal")
	if err != nil {
		return err
	}
	t, p, err := paketUbah(in)
	if err != nil {
		return err
	}
	isi := in.Pick(map[string]string{"waktu": "waktu", "no_urut": "urutan", "update_by": "update_by"})
	return selesai(w, h.svc.TambahKePaket(r.Context(), t, p, in.Str("kd_soal"), isi, time.Now()))
}
