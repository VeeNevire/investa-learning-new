package laporan

import (
	"log/slog"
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

// Register mendaftarkan route modul laporan.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle("GET /api/migrasi/report/HasilUjian/{id}", h.hasilUjian)
	r.Handle("GET /api/migrasi/report/HasilUjianMobile/{id}/{page}", h.hasilUjianMobile)
	r.Handle("GET /api/migrasi/report/AnalisaHasil/{id}", h.analisaHasil)
	r.Handle("GET /api/migrasi/report/AnalisaRata/{id}", h.analisaRata)
	r.Handle("GET /api/migrasi/report/HasilUjianKoor/{id}", h.hasilUjianKoor)
	r.Handle("GET /api/migrasi/report/SiswaAnalis/{id}", h.siswaAnalis)
	r.Handle("GET /api/migrasi/report/summary_all/{id}", h.summaryAll)
	r.Handle("GET /api/migrasi/report/peserta_summary_all/{id}", h.pesertaSummaryAll)
	r.Handle("GET /api/migrasi/report/SummaryPertryout", h.summaryPertryout)
	r.Handle("GET /api/migrasi/report/Pel_SummaryPertryout/{id}", h.pelSummaryPertryout)
	r.Handle("GET /api/migrasi/report/mobile/analis/jenis-ujian", h.mobileAnalisJenisUjian)
	r.Handle("GET /api/migrasi/report/mobile/analis/ujian", h.mobileAnalisUjian)

	r.Handle("GET /api/migrasi/admin/hasil/ujian/tampil/{page}", h.tampilHasilUjian)
	r.Handle("GET /api/migrasi/admin/hasil/ujian/detail/{id}", h.detailHasilUjian)
	r.Handle("GET /api/migrasi/admin/hasil/ujian/tryout/tampil/{id}", h.tampilHasilTryOut)
	r.Handle("POST /api/migrasi/admin/hasil/ujian/tryout/detail", h.detailHasilTryOut)

	r.Handle("GET /api/migrasi/admin/statistic/list", h.statistikAkses)
	r.Handle("GET /api/migrasi/admin/statistic/monthly/{year}/{month}", h.aksesBulan)
	r.Handle("GET /api/migrasi/admin/statistic/date/{date}", h.aksesTanggal)
	r.Handle("GET /api/migrasi/admin/statistic/viewer_list", h.pengunjungSemua)
	r.Handle("GET /api/migrasi/admin/statistic/viewer_monthly/{year}/{month}", h.pengunjungBulan)
	r.Handle("GET /api/migrasi/admin/statistic/viewer_date/{date}", h.pengunjungTanggal)
	r.Handle("GET /api/migrasi/admin/statistic/viewer_detail/{category}", h.pengunjungKategori)
}

func (h *Handler) hasilUjian(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.HasilUjian(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

// hasilUjianMobile menjawab kegagalan dengan HTTP 200 dan response 500 di dalam body, seperti API lama.
func (h *Handler) hasilUjianMobile(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.HasilUjianMobile(r.Context(), r.PathValue("id"), httpx.ParamInt(r, "page"))
	if err != nil {
		slog.Error("HasilUjianMobile", "err", err)
		return httpx.JSON(w, http.StatusOK, httpx.M{"response": 500, "data": []row.Row{}})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"response": 200, "data": rows})
}

func (h *Handler) analisaHasil(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.AnalisaHasil(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, data)
}

// analisaRata terdaftar di API lama, tetapi fungsinya tidak pernah dibuat.
func (h *Handler) analisaRata(http.ResponseWriter, *http.Request) error {
	return httpx.Fail(http.StatusNotImplemented, "Laporan AnalisaRata belum tersedia")
}

func (h *Handler) hasilUjianKoor(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.HasilUjianKoor(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	guru, err := h.svc.NamaGuru(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows, "guru": guru})
}

func (h *Handler) siswaAnalis(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.SiswaAnalis(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows})
}

func (h *Handler) summaryAll(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.SummaryAll(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return ringkasan(w, rows)
}

func (h *Handler) pesertaSummaryAll(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.PesertaSummaryAll(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return ringkasan(w, rows)
}

func ringkasan(w http.ResponseWriter, rows []row.Row) error {
	if rows == nil {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 500, "responses": false, "summary": false, "data": []row.Row{}})
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "responses": true, "summary": true, "data": rows})
}

func (h *Handler) summaryPertryout(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if err := in.Require("idg"); err != nil {
		return err
	}
	rows, pelajaran, err := h.svc.SummaryPertryout(r.Context(), in.Str("idg"), in.Str("kd_pelajaran"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows, "pelajaran": pelajaran})
}

func (h *Handler) pelSummaryPertryout(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.PelSummaryPertryout(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "responses": 200, "data": rows})
}

func (h *Handler) mobileAnalisJenisUjian(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if in.Str("uid") == "" || in.Str("jenis") == "" {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 500, "responses": false, "data": []row.Row{}})
	}
	rows, err := h.svc.MobileAnalisJenisUjian(r.Context(), in.Str("uid"), in.Str("jenis"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "responses": true, "data": rows})
}

func (h *Handler) mobileAnalisUjian(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	if in.Str("uid") == "" || in.Str("jenis") == "" {
		return httpx.JSON(w, http.StatusOK, httpx.M{"status": 500, "responses": false, "data": []row.Row{}})
	}
	rows, summary, err := h.svc.MobileAnalisUjian(r.Context(), in.Str("uid"), in.Str("jenis"), in.Str("kd_pelajaran"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": 200, "responses": true, "summary": summary, "data": rows})
}

// tampilHasilUjian menerima q, jenis_ujian, kelas, dan urut. Tanpa itu hasilnya sama dengan API lama.
func (h *Handler) tampilHasilUjian(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	page, err := h.svc.DaftarTryout(r.Context(), httpx.ParamInt(r, "page"), Saring{
		Kata: in.Str("q"), JenisUjian: in.Str("jenis_ujian"), Kelas: in.Str("kelas"), Urut: in.Str("urut"),
	})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, page)
}

// detailHasilUjian mengirim soal sebagai [baris, []]. Di API lama elemen kedua berisi keterangan
// kolom dari driver MySQL, termasuk nama database.
func (h *Handler) detailHasilUjian(w http.ResponseWriter, r *http.Request) error {
	data, err := h.svc.Tryout(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	rows, err := h.svc.SoalTerjawab(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	soal := []any{}
	if len(rows) > 0 {
		soal = []any{rows, []any{}}
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"data": data, "soal": soal})
}

func (h *Handler) tampilHasilTryOut(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.PelajaranKoor(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	if rows == nil {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) detailHasilTryOut(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.ReadInput(r)
	if err != nil {
		return err
	}
	rows, err := h.svc.SoalTryout(r.Context(), Paket{
		KdPelajaran: in.Str("kd_pelajaran"), JenisUjian: in.Str("jenis_ujian"), Kelas: in.Str("kelas"), Ke: in.Str("ke"),
	})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, rows)
}

func (h *Handler) statistikAkses(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.StatistikAkses(r.Context())
	return statistik(w, rows, err)
}

func (h *Handler) aksesBulan(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.AksesBulan(r.Context(), r.PathValue("year"), r.PathValue("month"))
	return statistik(w, rows, err)
}

func (h *Handler) aksesTanggal(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.AksesTanggal(r.Context(), r.PathValue("date"))
	return statistik(w, rows, err)
}

func (h *Handler) pengunjungSemua(w http.ResponseWriter, r *http.Request) error {
	mulai := time.Now()
	rows, err := h.svc.PengunjungSemua(r.Context())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{
		"status": true, "response": 200, "responsetime": time.Since(mulai).Seconds() * 1000, "data": rows,
	})
}

func (h *Handler) pengunjungBulan(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.PengunjungBulan(r.Context(), r.PathValue("year"), r.PathValue("month"))
	return statistik(w, rows, err)
}

func (h *Handler) pengunjungTanggal(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.PengunjungTanggal(r.Context(), r.PathValue("date"))
	return statistik(w, rows, err)
}

func (h *Handler) pengunjungKategori(w http.ResponseWriter, r *http.Request) error {
	rows, err := h.svc.Pengunjung(r.Context(), r.PathValue("category"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "count": len(rows), "data": rows})
}

func statistik(w http.ResponseWriter, rows []row.Row, err error) error {
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, httpx.M{"status": true, "response": 200, "data": rows})
}
